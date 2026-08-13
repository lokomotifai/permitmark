package redact

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/lokomotifai/permitmark/internal/core"
	"github.com/lokomotifai/permitmark/test/fixtures"
)

func TestINV003StreamingRawBase64Redaction(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-inv003")
	digest := sha256.Sum256(value)
	forms := namedRepresentations(value)
	streams := []string{"stdout", "stderr"}
	covered := 0
	for _, form := range forms {
		for split := 0; split <= len(form.content); split++ {
			for _, streamName := range streams {
				var stdout, stderr bytes.Buffer
				coordinator, err := NewCoordinator(&stdout, &stderr, ownedValues(t,
					namedValue(t, "EXAMPLE_API_KEY", value)), Options{})
				if err != nil {
					t.Fatal("construct redactor")
				}
				stream := coordinator.Stdout()
				if streamName == "stderr" {
					stream = coordinator.Stderr()
				}
				if _, err := stream.Write(form.content[:split]); err != nil {
					t.Fatal("write first split")
				}
				if _, err := stream.Write(form.content[split:]); err != nil {
					t.Fatal("write second split")
				}
				if err := coordinator.Close(); err != nil {
					t.Fatal("close redactor")
				}
				want := []byte("[PERMITMARK_REDACTED:EXAMPLE_API_KEY]")
				selected := stdout.Bytes()
				other := stderr.Bytes()
				if streamName == "stderr" {
					selected, other = stderr.Bytes(), stdout.Bytes()
				}
				if !bytes.Equal(selected, want) || len(other) != 0 {
					t.Fatalf("redaction mismatch for %s split %d on %s", form.name, split, streamName)
				}
				for _, prohibited := range forms {
					if bytes.Contains(selected, prohibited.content) {
						t.Fatalf("representation remained for %s split %d on %s", form.name, split, streamName)
					}
				}
				covered++
			}
		}
	}

	var combined bytes.Buffer
	combinedWriter, err := NewWriter(&combined, ownedValues(t,
		namedValue(t, "SHORT_FORM", []byte("abcdefgh")),
		namedValue(t, "LONG_FORM", []byte("abcdefghijk")),
		namedValue(t, "Z_SAME", []byte("same-value-for-two-names")),
		namedValue(t, "A_SAME", []byte("same-value-for-two-names")),
	), Options{})
	if err != nil {
		t.Fatal("construct combined invariant redactor")
	}
	combinedInput := []byte("abcdefghijkabcdefghabcdefghsame-value-for-two-names")
	if _, writeErr := combinedWriter.Write(combinedInput); writeErr != nil {
		t.Fatal("write combined invariant input")
	}
	if closeErr := combinedWriter.Close(); closeErr != nil {
		t.Fatal("close combined invariant redactor")
	}
	combinedWant := []byte("[PERMITMARK_REDACTED:LONG_FORM][PERMITMARK_REDACTED:SHORT_FORM][PERMITMARK_REDACTED:SHORT_FORM][PERMITMARK_REDACTED:A_SAME]")
	if !bytes.Equal(combined.Bytes(), combinedWant) {
		t.Fatal("INV-003 overlap, same-value tie, repetition, or adjacency mismatch")
	}

	var failedOutput bytes.Buffer
	failedCoordinator, err := NewCoordinator(&failedOutput, io.Discard,
		ownedValues(t, namedValue(t, "FAILED_CHILD", value)), Options{})
	if err != nil {
		t.Fatal("construct child-failure coordinator")
	}
	childFailure := errors.New("synthetic child pipe failure")
	partial := value[:len(value)-1]
	if err := failedCoordinator.Copy(&errorReader{content: partial, err: childFailure}, bytes.NewReader(nil)); !errors.Is(err, ErrSource) || failedOutput.Len() != 0 {
		t.Fatal("INV-003 child failure emitted an unproven suffix")
	}

	testStreaming50MiB(t)
	safeOutputDigest := sha256.Sum256([]byte("[PERMITMARK_REDACTED:EXAMPLE_API_KEY]"))
	t.Logf("INV-003 PASS fixture_sha256=%x safe_output_sha256=%x patterns=raw,standard-padded,standard-unpadded,url-padded,url-unpadded representations=%d stream_split_cases=%d",
		digest, safeOutputDigest, len(forms), covered)
}

func TestDeterministicOverlapSameValueRepetitionAdjacencyAndBinary(t *testing.T) {
	short := []byte("abcdefgh")
	long := []byte("abcdefghijk")
	shared := []byte("same-value-for-two-names")
	values := ownedValues(t,
		namedValue(t, "SHORT", short),
		namedValue(t, "LONG", long),
		namedValue(t, "Z_NAME", shared),
		namedValue(t, "A_NAME", shared),
	)
	input := append([]byte{0xff, 0x00, 0x80, ':'}, long...)
	input = append(input, short...)
	input = append(input, short...)
	input = append(input, shared...)
	input = append(input, 0xfe)

	var output bytes.Buffer
	writer, err := NewWriter(&output, values, Options{})
	if err != nil {
		t.Fatal("construct redactor")
	}
	for _, character := range input {
		if _, err := writer.Write([]byte{character}); err != nil {
			t.Fatal("write byte")
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal("close redactor")
	}
	want := append([]byte{0xff, 0x00, 0x80, ':'}, []byte("[PERMITMARK_REDACTED:LONG]")...)
	want = append(want, []byte("[PERMITMARK_REDACTED:SHORT][PERMITMARK_REDACTED:SHORT]")...)
	want = append(want, []byte("[PERMITMARK_REDACTED:A_NAME]")...)
	want = append(want, 0xfe)
	if !bytes.Equal(output.Bytes(), want) {
		t.Fatal("overlap, repetition, adjacency, or binary preservation mismatch")
	}
}

func TestPrefixSuffixOverlapUsesLeftmostMatch(t *testing.T) {
	first := []byte("abcdefghXYZ")
	second := []byte("XYZmnopqr")
	input := []byte("abcdefghXYZmnopqr")
	var output bytes.Buffer
	writer, err := NewWriter(&output, ownedValues(t,
		namedValue(t, "FIRST", first), namedValue(t, "SECOND", second)), Options{})
	if err != nil {
		t.Fatal("construct redactor")
	}
	if _, err := writer.Write(input); err != nil {
		t.Fatal("write input")
	}
	if err := writer.Close(); err != nil {
		t.Fatal("close input")
	}
	if got, want := output.String(), "[PERMITMARK_REDACTED:FIRST]mnopqr"; got != want {
		t.Fatal("leftmost overlap priority mismatch")
	}
}

func TestExactEOFAndNonmatchPreservation(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-eof")
	for prefix := 0; prefix < len(value); prefix++ {
		input := append([]byte("before\x00"), value[:prefix]...)
		var output bytes.Buffer
		writer, err := NewWriter(&output, ownedValues(t, namedValue(t, "EOF_VALUE", value)), Options{})
		if err != nil {
			t.Fatal("construct redactor")
		}
		if _, err := writer.Write(input); err != nil {
			t.Fatal("write input")
		}
		if err := writer.Close(); err != nil {
			t.Fatal("close redactor")
		}
		if !bytes.Equal(output.Bytes(), input) {
			t.Fatalf("EOF partial prefix mismatch at length %d", prefix)
		}
	}

	var output bytes.Buffer
	writer, err := NewWriter(&output, ownedValues(t, namedValue(t, "EMPTY", value)), Options{})
	if err != nil {
		t.Fatal("construct empty redactor")
	}
	if err := writer.Close(); err != nil || output.Len() != 0 {
		t.Fatal("empty stream mismatch")
	}
}

func TestCoordinatorCopyConcurrentStreams(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-copy")
	raw := append([]byte(nil), value...)
	encoded := make([]byte, base64.RawURLEncoding.EncodedLen(len(value)))
	base64.RawURLEncoding.Encode(encoded, value)
	stdoutInput := append(bytes.Repeat([]byte("safe-out:"), 2000), raw...)
	stderrInput := append(encoded, bytes.Repeat([]byte{0xff, 0x01, '\n'}, 2000)...)
	var stdout, stderr lockedBuffer
	coordinator, err := NewCoordinator(&stdout, &stderr,
		ownedValues(t, namedValue(t, "COPY_VALUE", value)), Options{})
	if err != nil {
		t.Fatal("construct coordinator")
	}
	if err := coordinator.Copy(&chunkReader{content: stdoutInput, maximum: 7},
		&chunkReader{content: stderrInput, maximum: 11}); err != nil {
		t.Fatal("copy streams")
	}
	if bytes.Contains(stdout.Bytes(), raw) || bytes.Contains(stderr.Bytes(), encoded) {
		t.Fatal("coordinated copy retained a representation")
	}
	if !bytes.HasSuffix(stdout.Bytes(), []byte("[PERMITMARK_REDACTED:COPY_VALUE]")) ||
		!bytes.HasPrefix(stderr.Bytes(), []byte("[PERMITMARK_REDACTED:COPY_VALUE]")) {
		t.Fatal("coordinated copy replacement mismatch")
	}
}

func TestCoordinatorConcurrentWriters(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-concurrent")
	var stdout, stderr lockedBuffer
	coordinator, err := NewCoordinator(&stdout, &stderr,
		ownedValues(t, namedValue(t, "CONCURRENT", value)), Options{})
	if err != nil {
		t.Fatal("construct coordinator")
	}
	var wait sync.WaitGroup
	for _, stream := range []*Writer{coordinator.Stdout(), coordinator.Stderr()} {
		wait.Add(1)
		go func(destination *Writer) {
			defer wait.Done()
			for count := 0; count < 100; count++ {
				if _, writeErr := destination.Write(value); writeErr != nil {
					t.Errorf("concurrent write failed")
					return
				}
			}
		}(stream)
	}
	wait.Wait()
	if err := coordinator.Close(); err != nil {
		t.Fatal("close coordinator")
	}
	want := bytes.Repeat([]byte("[PERMITMARK_REDACTED:CONCURRENT]"), 100)
	if !bytes.Equal(stdout.Bytes(), want) || !bytes.Equal(stderr.Bytes(), want) {
		t.Fatal("concurrent stream mismatch")
	}
}

func TestDestinationShortWriteFailsClosedAndZeroes(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-short-write")
	var cancellations atomic.Int32
	destination := &shortWriter{}
	writer, err := NewWriter(destination,
		ownedValues(t, namedValue(t, "SHORT_WRITE", value)),
		Options{Cancel: func() { cancellations.Add(1) }})
	if err != nil {
		t.Fatal("construct redactor")
	}
	edges := writer.owner.set.edges
	pending := writer.scanner.pending
	input := bytes.Repeat([]byte("safe binary payload\x00"), 3000)
	n, err := writer.Write(input)
	if !errors.Is(err, ErrOutput) || n <= 0 || n >= len(input) {
		t.Fatal("short write did not return a consumed prefix and stable output error")
	}
	if cancellations.Load() != 1 {
		t.Fatal("short write did not cancel exactly once")
	}
	if retry, retryErr := writer.Write(input[n:]); retry != 0 || !errors.Is(retryErr, ErrOutput) {
		t.Fatal("failed writer accepted a retry")
	}
	assertZeroBytes(t, pending)
	for _, edge := range edges {
		if edge != (automatonEdge{}) {
			t.Fatal("automaton edge was not zeroed after output failure")
		}
	}
}

func TestDestinationErrorIsSanitizedAndCancelsBothStreams(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-destination-error")
	unsafeDestinationError := errors.New("destination included untrusted output")
	var cancellations atomic.Int32
	coordinator, err := NewCoordinator(errorWriter{err: unsafeDestinationError}, io.Discard,
		ownedValues(t, namedValue(t, "OUTPUT_ERROR", value)),
		Options{Cancel: func() { cancellations.Add(1) }})
	if err != nil {
		t.Fatal("construct coordinator")
	}
	input := bytes.Repeat([]byte("safe-data"), 5000)
	if _, err := coordinator.Stdout().Write(input); !errors.Is(err, ErrOutput) || errors.Is(err, unsafeDestinationError) {
		t.Fatal("destination error was not mapped to the stable safe error")
	}
	if n, err := coordinator.Stderr().Write([]byte("later")); n != 0 || !errors.Is(err, ErrAborted) {
		t.Fatal("sibling stream was not aborted")
	}
	if cancellations.Load() != 1 {
		t.Fatal("destination error did not cancel once")
	}
}

func TestSourceErrorAbortsWithoutFlushingPendingSuffix(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-source-error")
	partial := value[:len(value)-1]
	var stdout, stderr bytes.Buffer
	var cancellations atomic.Int32
	coordinator, err := NewCoordinator(&stdout, &stderr,
		ownedValues(t, namedValue(t, "SOURCE_ERROR", value)),
		Options{Cancel: func() { cancellations.Add(1) }})
	if err != nil {
		t.Fatal("construct coordinator")
	}
	readFailure := errors.New("untrusted source error")
	err = coordinator.Copy(&errorReader{content: partial, err: readFailure}, bytes.NewReader(nil))
	if !errors.Is(err, ErrSource) || errors.Is(err, readFailure) {
		t.Fatal("source error was not sanitized")
	}
	if stdout.Len() != 0 {
		t.Fatal("unproven suffix was emitted after source failure")
	}
	if cancellations.Load() != 1 {
		t.Fatal("source failure did not cancel once")
	}
}

func TestEntropyOptionOffByDefaultAndExactBoundaries(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-entropy-secret")
	candidate := []byte("Ab3+Cd4/Ef5_Gh6-Ij7.Kl8=Mn9+Op0/Qr1_St2-uvWXyz")
	if !shouldRedactEntropy(candidate) {
		t.Fatal("test candidate does not satisfy entropy contract")
	}

	for _, enabled := range []bool{false, true} {
		for split := 0; split <= len(candidate); split++ {
			var output bytes.Buffer
			writer, err := NewWriter(&output,
				ownedValues(t, namedValue(t, "ENTROPY_SECRET", value)),
				Options{ScanHighEntropy: enabled})
			if err != nil {
				t.Fatal("construct entropy redactor")
			}
			input := append([]byte("!"), candidate...)
			input = append(input, '!')
			boundary := split + 1
			if _, err := writer.Write(input[:boundary]); err != nil {
				t.Fatal("write entropy prefix")
			}
			if _, err := writer.Write(input[boundary:]); err != nil {
				t.Fatal("write entropy suffix")
			}
			if err := writer.Close(); err != nil {
				t.Fatal("close entropy redactor")
			}
			want := input
			if enabled {
				want = []byte("![PERMITMARK_REDACTED:HIGH_ENTROPY]!")
			}
			if !bytes.Equal(output.Bytes(), want) {
				t.Fatalf("entropy boundary mismatch enabled=%t split=%d", enabled, split)
			}
		}
	}
}

func TestEntropyVocabularyLengthAndClassThresholds(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-entropy-limits")
	alphabet := []byte("Aa0+Bb1/Cc2_Dd3-Ee4.Ff5=Gg6+Hh7/Ii8_Jj9-Kk0.Ll1=Mm2+Nn3/Oo4_Pp5-Qq6.Rr7=Ss8+Tt9/")
	candidate := func(length int) []byte {
		result := make([]byte, length)
		for index := range result {
			result[index] = alphabet[index%len(alphabet)]
		}
		return result
	}
	lowClasses := bytes.Repeat([]byte("ABCDEF0123456789"), 3)
	for _, testCase := range []struct {
		name     string
		content  []byte
		redacted bool
	}{
		{name: "length-31", content: candidate(31)},
		{name: "length-32", content: candidate(32), redacted: true},
		{name: "length-512", content: candidate(512), redacted: true},
		{name: "length-513", content: candidate(513)},
		{name: "two-classes", content: lowClasses},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var output bytes.Buffer
			writer, err := NewWriter(&output, ownedValues(t, namedValue(t, "ENTROPY_LIMIT", value)),
				Options{ScanHighEntropy: true})
			if err != nil {
				t.Fatal("construct entropy redactor")
			}
			input := append([]byte{'!'}, testCase.content...)
			input = append(input, '!')
			for _, character := range input {
				if _, err := writer.Write([]byte{character}); err != nil {
					t.Fatal("write entropy limit input")
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal("close entropy redactor")
			}
			want := input
			if testCase.redacted {
				want = []byte("![PERMITMARK_REDACTED:HIGH_ENTROPY]!")
			}
			if !bytes.Equal(output.Bytes(), want) {
				t.Fatal("entropy length or class threshold mismatch")
			}
		})
	}
}

func TestEntropyDoesNotRewriteMatchedReplacementToken(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-entropy-token")
	name := "ABCD_EFGH_IJKL_MNOP_QRST_UVWX_0123456789"
	var output bytes.Buffer
	writer, err := NewWriter(&output, ownedValues(t, namedValue(t, name, value)),
		Options{ScanHighEntropy: true})
	if err != nil {
		t.Fatal("construct entropy redactor")
	}
	if _, err := writer.Write(value); err != nil {
		t.Fatal("write matched value")
	}
	if err := writer.Close(); err != nil {
		t.Fatal("close entropy redactor")
	}
	want := []byte("[PERMITMARK_REDACTED:" + name + "]")
	if !bytes.Equal(output.Bytes(), want) {
		t.Fatal("entropy stage changed the exact matched replacement")
	}
}

func TestEntropyDestinationFailureCancels(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-entropy-output-error")
	candidate := []byte("Ab3+Cd4/Ef5_Gh6-Ij7.Kl8=Mn9+Op0/Qr1_St2-uvWXyz")
	var cancellations atomic.Int32
	writer, err := NewWriter(errorWriter{err: errors.New("untrusted entropy destination failure")},
		ownedValues(t, namedValue(t, "ENTROPY_ERROR", value)),
		Options{ScanHighEntropy: true, Cancel: func() { cancellations.Add(1) }})
	if err != nil {
		t.Fatal("construct entropy redactor")
	}
	if _, err := writer.Write(candidate); err != nil {
		t.Fatal("entropy input failed before destination emission")
	}
	if err := writer.Close(); !errors.Is(err, ErrOutput) {
		t.Fatal("entropy destination failure was not mapped safely")
	}
	if cancellations.Load() != 1 {
		t.Fatal("entropy destination failure did not cancel once")
	}
}

func TestOwnedInputsAndDerivedStateAreZeroed(t *testing.T) {
	value := fixtures.SyntheticValue("wp06-zeroing")
	owned := append([]byte(nil), value...)
	writer, err := NewWriter(io.Discard, []NamedValue{namedValue(t, "ZEROING", owned)}, Options{})
	if err != nil {
		t.Fatal("construct redactor")
	}
	assertZeroBytes(t, owned)
	edges := writer.owner.set.edges[:cap(writer.owner.set.edges)]
	nodes := writer.owner.set.nodes[:cap(writer.owner.set.nodes)]
	if err := writer.Close(); err != nil {
		t.Fatal("close redactor")
	}
	for _, edge := range edges {
		if edge != (automatonEdge{}) {
			t.Fatal("derived automaton was not zeroed")
		}
	}
	for _, node := range nodes {
		if node != (automatonNode{}) {
			t.Fatal("derived automaton topology was not zeroed")
		}
	}

	valid := fixtures.SyntheticValue("wp06-zeroing-valid")
	invalid := []byte("short")
	if _, err := NewWriter(io.Discard, []NamedValue{
		namedValue(t, "VALID", valid), namedValue(t, "INVALID", invalid),
	}, Options{}); !errors.Is(err, ErrInvalidValue) {
		t.Fatal("invalid constructor input was accepted")
	}
	assertZeroBytes(t, valid)
	assertZeroBytes(t, invalid)
}

func FuzzStreamingRedactor(fuzz *testing.F) {
	first := fixtures.SyntheticValue("wp06-fuzz-first")
	second := append([]byte(nil), first[:24]...)
	second = append(second, []byte("-overlap-tail")...)
	firstForms := namedRepresentations(first)
	secondForms := namedRepresentations(second)
	fuzz.Add([]byte("safe-prefix-and-suffix"), []byte{1, 2, 3}, uint8(0), uint8(0))
	fuzz.Add([]byte("adjacent-case"), []byte{0, 255, 7}, uint8(6), uint8(3))
	fuzz.Add([]byte{0xff, 0x00, 0x80, 'x'}, []byte{1}, uint8(9), uint8(1))

	fuzz.Fuzz(func(t *testing.T, noise, chunkPlan []byte, selector, layout uint8) {
		if len(noise) > 2048 {
			return
		}
		// Corpus entries contain only noise and selectors. Managed raw/base64
		// representations are derived and inserted after the fuzz engine loads an
		// entry, so Go's on-disk fuzz cache never persists contracted forms.
		safeNoise := append([]byte(nil), noise...)
		for index := range safeNoise {
			// Every representation for these two synthetic values starts with P
			// (raw) or U (base64). Removing those start bytes makes the noise
			// mechanically representation-free without reducing binary coverage.
			if safeNoise[index] == 'P' || safeNoise[index] == 'U' {
				safeNoise[index] ^= 0x80
			}
		}
		selectedFirst := firstForms[int(selector)%len(firstForms)].content
		selectedSecond := secondForms[int(selector/5)%len(secondForms)].content
		position := 0
		if len(safeNoise) != 0 {
			position = int(layout) % (len(safeNoise) + 1)
		}
		input := make([]byte, 0, len(safeNoise)+len(selectedFirst)+len(selectedSecond))
		input = append(input, safeNoise[:position]...)
		input = append(input, selectedFirst...)
		if layout&1 != 0 {
			input = append(input, selectedSecond...)
		}
		input = append(input, safeNoise[position:]...)
		oraclePatterns := append(oracleRepresentations("FUZZ_FIRST", first),
			oracleRepresentations("FUZZ_SECOND", second)...)
		want := oracleRedact(input, oraclePatterns)
		var output bytes.Buffer
		writer, err := NewWriter(&output, ownedValues(t,
			namedValue(t, "FUZZ_FIRST", first), namedValue(t, "FUZZ_SECOND", second)), Options{})
		if err != nil {
			t.Fatal("construct fuzz redactor")
		}
		for offset, planIndex := 0, 0; offset < len(input); planIndex++ {
			size := 1
			if len(chunkPlan) != 0 {
				size += int(chunkPlan[planIndex%len(chunkPlan)])
			}
			end := offset + size
			if end > len(input) {
				end = len(input)
			}
			if _, err := writer.Write(input[offset:end]); err != nil {
				t.Fatal("fuzz write failed")
			}
			offset = end
		}
		if err := writer.Close(); err != nil {
			t.Fatal("fuzz close failed")
		}
		if !bytes.Equal(output.Bytes(), want) {
			t.Fatal("streaming output differed from reference oracle")
		}
		zero(safeNoise)
		zero(input)
	})
}

type namedRepresentation struct {
	name    string
	content []byte
}

func namedRepresentations(value []byte) []namedRepresentation {
	forms := []namedRepresentation{{name: "raw", content: append([]byte(nil), value...)}}
	for _, item := range []struct {
		name     string
		encoding *base64.Encoding
	}{
		{name: "standard-padded", encoding: base64.StdEncoding},
		{name: "standard-unpadded", encoding: base64.RawStdEncoding},
		{name: "url-padded", encoding: base64.URLEncoding},
		{name: "url-unpadded", encoding: base64.RawURLEncoding},
	} {
		encoded := make([]byte, item.encoding.EncodedLen(len(value)))
		item.encoding.Encode(encoded, value)
		forms = append(forms, namedRepresentation{name: item.name, content: encoded})
	}
	return forms
}

type oraclePattern struct {
	content []byte
	name    string
}

func oracleRepresentations(name string, value []byte) []oraclePattern {
	forms := namedRepresentations(value)
	patterns := make([]oraclePattern, 0, len(forms))
	for _, form := range forms {
		patterns = append(patterns, oraclePattern{content: form.content, name: name})
	}
	return patterns
}

func oracleRedact(input []byte, patterns []oraclePattern) []byte {
	output := make([]byte, 0, len(input))
	for offset := 0; offset < len(input); {
		best := -1
		for index := range patterns {
			pattern := patterns[index]
			if len(pattern.content) > len(input)-offset || !bytes.Equal(input[offset:offset+len(pattern.content)], pattern.content) {
				continue
			}
			if best < 0 || len(pattern.content) > len(patterns[best].content) ||
				len(pattern.content) == len(patterns[best].content) && pattern.name < patterns[best].name {
				best = index
			}
		}
		if best < 0 {
			output = append(output, input[offset])
			offset++
			continue
		}
		output = append(output, []byte("[PERMITMARK_REDACTED:")...)
		output = append(output, []byte(patterns[best].name)...)
		output = append(output, ']')
		offset += len(patterns[best].content)
	}
	return output
}

func namedValue(t *testing.T, name string, value []byte) NamedValue {
	t.Helper()
	parsed, err := core.ParseSecretName(name)
	if err != nil {
		t.Fatal("parse test secret name")
	}
	return NamedValue{Name: parsed, Value: value}
}

func ownedValues(t *testing.T, values ...NamedValue) []NamedValue {
	t.Helper()
	owned := make([]NamedValue, len(values))
	for index := range values {
		owned[index] = NamedValue{Name: values[index].Name, Value: append([]byte(nil), values[index].Value...)}
	}
	return owned
}

func assertZeroBytes(t *testing.T, value []byte) {
	t.Helper()
	for _, character := range value {
		if character != 0 {
			t.Fatal("owned buffer was not zeroed")
		}
	}
}

type shortWriter struct{}

func (*shortWriter) Write(content []byte) (int, error) {
	if len(content) == 0 {
		return 0, nil
	}
	return len(content) - 1, nil
}

type errorWriter struct{ err error }

func (writer errorWriter) Write([]byte) (int, error) { return 0, writer.err }

type errorReader struct {
	content []byte
	err     error
	done    bool
}

func (reader *errorReader) Read(destination []byte) (int, error) {
	if !reader.done {
		reader.done = true
		return copy(destination, reader.content), nil
	}
	return 0, reader.err
}

type chunkReader struct {
	content []byte
	offset  int
	maximum int
}

func (reader *chunkReader) Read(destination []byte) (int, error) {
	if reader.offset == len(reader.content) {
		return 0, io.EOF
	}
	limit := reader.maximum
	if limit > len(destination) {
		limit = len(destination)
	}
	if remaining := len(reader.content) - reader.offset; limit > remaining {
		limit = remaining
	}
	n := copy(destination[:limit], reader.content[reader.offset:reader.offset+limit])
	reader.offset += n
	return n, nil
}

type lockedBuffer struct {
	mu      sync.Mutex
	content bytes.Buffer
}

func (buffer *lockedBuffer) Write(content []byte) (int, error) {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.content.Write(content)
}

func (buffer *lockedBuffer) Bytes() []byte {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return append([]byte(nil), buffer.content.Bytes()...)
}
