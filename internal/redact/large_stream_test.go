package redact

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"hash"
	"sync"
	"testing"
	"unsafe"

	"github.com/lokomotifai/permitmark/test/fixtures"
)

const (
	largeStreamTotalBytes = 50 * 1024 * 1024
	streamMemoryLimit     = 4 * 1024 * 1024
)

func TestStreaming50MiB(t *testing.T) {
	testStreaming50MiB(t)
}

func testStreaming50MiB(t *testing.T) {
	t.Helper()
	value := maximumSyntheticValue("wp06-50mib")
	defer zero(value)
	valueDigest := sha256.Sum256(value)
	forms := largeRepresentations(value)
	defer func() {
		for _, form := range forms {
			zero(form)
		}
	}()
	stdoutDestination := newDigestWriter()
	stderrDestination := newDigestWriter()
	coordinator, err := NewCoordinator(stdoutDestination, stderrDestination,
		ownedValues(t, namedValue(t, "LARGE_STREAM", value)), Options{})
	if err != nil {
		t.Fatal("construct large-stream coordinator")
	}

	patternStateBytes, streamStateBytes := retainedAlgorithmBytes(coordinator)
	if streamStateBytes > streamMemoryLimit {
		t.Fatal("streaming buffer memory exceeded the fixed four MiB limit")
	}

	results := make([]largeStreamResult, 2)
	streams := []*Writer{coordinator.Stdout(), coordinator.Stderr()}
	seeds := []uint64{0x6a09e667f3bcc909, 0xbb67ae8584caa73b}
	var wait sync.WaitGroup
	for index := range streams {
		wait.Add(1)
		go func(streamIndex int) {
			defer wait.Done()
			results[streamIndex] = generateLargeStream(
				streams[streamIndex], largeStreamTotalBytes/2, seeds[streamIndex], forms,
			)
		}(index)
	}
	wait.Wait()
	for _, result := range results {
		if result.err != nil {
			t.Fatal("large-stream write failed")
		}
	}
	if err := coordinator.Close(); err != nil {
		t.Fatal("close large-stream coordinator")
	}

	destinations := []*digestWriter{stdoutDestination, stderrDestination}
	for index := range results {
		result := &results[index]
		result.outputDigest = destinations[index].sum()
		result.outputBytes = destinations[index].count
		if result.outputDigest != result.expectedDigest || result.outputBytes != result.expectedBytes {
			t.Fatal("large-stream output differed from the deterministic streaming oracle")
		}
	}
	if results[0].inputBytes+results[1].inputBytes != largeStreamTotalBytes {
		t.Fatal("large-stream generator length mismatch")
	}

	t.Logf("50MiB PASS generator_seed=wp06-50mib value_sha256=%x total_input_bytes=%d total_output_bytes=%d stdout_output_bytes=%d stderr_output_bytes=%d stdout_input_sha256=%s stderr_input_sha256=%s stdout_output_sha256=%s stderr_output_sha256=%s replacements=%d pattern_state_bytes=%d stream_peak_retained_bytes=%d stream_limit_bytes=%d",
		valueDigest,
		largeStreamTotalBytes,
		results[0].outputBytes+results[1].outputBytes,
		results[0].outputBytes, results[1].outputBytes,
		results[0].inputDigest, results[1].inputDigest,
		results[0].outputDigest, results[1].outputDigest,
		results[0].replacements+results[1].replacements,
		patternStateBytes, streamStateBytes, streamMemoryLimit,
	)
}

type largeStreamResult struct {
	inputDigest    string
	outputDigest   string
	expectedDigest string
	inputBytes     int64
	outputBytes    int64
	expectedBytes  int64
	replacements   int
	err            error
}

func generateLargeStream(destination *Writer, total int, state uint64, forms [][]byte) largeStreamResult {
	input := newDigestWriter()
	expected := newDigestWriter()
	result := largeStreamResult{}
	token := []byte("[PERMITMARK_REDACTED:LARGE_STREAM]")
	buffer := make([]byte, 32749)
	produced := 0
	nextPattern := 1024 * 1024
	formIndex := 0

	write := func(content []byte) bool {
		if err := writeExactly(input, content); err != nil {
			result.err = err
			return false
		}
		n, err := destination.Write(content)
		if n != len(content) || err != nil {
			result.err = err
			return false
		}
		produced += len(content)
		return true
	}

	for produced < total {
		if produced >= nextPattern && total-produced >= len(forms[formIndex]) {
			pattern := forms[formIndex]
			first := len(pattern) / 3
			second := 2 * len(pattern) / 3
			if !write(pattern[:first]) || !write(pattern[first:second]) || !write(pattern[second:]) {
				break
			}
			if err := writeExactly(expected, token); err != nil {
				result.err = err
				break
			}
			result.replacements++
			formIndex = (formIndex + 1) % len(forms)
			nextPattern += 3 * 1024 * 1024
			continue
		}

		length := int(state%uint64(len(buffer)-1)) + 1
		if untilPattern := nextPattern - produced; untilPattern > 0 && length > untilPattern {
			length = untilPattern
		}
		if remaining := total - produced; length > remaining {
			length = remaining
		}
		for index := 0; index < length; index++ {
			state ^= state << 13
			state ^= state >> 7
			state ^= state << 17
			character := byte(state)
			// Every managed representation begins with P or U. Excluding both
			// makes the generated nonmatch regions mechanically match-free.
			if character == 'P' || character == 'U' {
				character ^= 0x80
			}
			buffer[index] = character
		}
		chunk := buffer[:length]
		if !write(chunk) {
			break
		}
		if err := writeExactly(expected, chunk); err != nil {
			result.err = err
			break
		}
	}
	zero(buffer)
	result.inputBytes = input.count
	result.inputDigest = input.sum()
	result.expectedBytes = expected.count
	result.expectedDigest = expected.sum()
	return result
}

func largeRepresentations(value []byte) [][]byte {
	forms := make([][]byte, 0, 5)
	forms = append(forms, append([]byte(nil), value...))
	for _, encoding := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		encoded := make([]byte, encoding.EncodedLen(len(value)))
		encoding.Encode(encoded, value)
		forms = append(forms, encoded)
	}
	return forms
}

func maximumSyntheticValue(seed string) []byte {
	value := fixtures.SyntheticValue(seed)
	for len(value) < maximumValueBytes {
		remaining := maximumValueBytes - len(value)
		addition := []byte("permitmark-synthetic-only-")
		if len(addition) > remaining {
			addition = addition[:remaining]
		}
		value = append(value, addition...)
	}
	return value
}

func retainedAlgorithmBytes(coordinator *Coordinator) (int64, int64) {
	set := coordinator.set
	patternBytes := int64(unsafe.Sizeof(*set)) +
		int64(cap(set.nodes))*int64(unsafe.Sizeof(automatonNode{})) +
		int64(cap(set.edges))*int64(unsafe.Sizeof(automatonEdge{})) +
		int64(cap(set.patterns))*int64(unsafe.Sizeof(patternMetadata{}))
	streamBytes := int64(unsafe.Sizeof(*coordinator)) +
		int64(cap(coordinator.streams))*int64(unsafe.Sizeof((*Writer)(nil))) +
		2*streamBufferBytes // Coordinator.Copy's fixed stdout/stderr buffers.
	for _, stream := range coordinator.streams {
		scanner := stream.scanner
		streamBytes += int64(unsafe.Sizeof(*stream)) + int64(unsafe.Sizeof(*scanner)) +
			int64(cap(scanner.pending)) +
			int64(cap(scanner.matches))*int64(unsafe.Sizeof(pendingMatch{})) +
			int64(cap(scanner.output))
		switch scanner.stage.(type) {
		case *entropyStage:
			streamBytes += int64(unsafe.Sizeof(entropyStage{}))
		case *destinationStage:
			streamBytes += int64(unsafe.Sizeof(destinationStage{}))
		}
	}
	return patternBytes, streamBytes
}

type digestWriter struct {
	hasher hash.Hash
	count  int64
}

func newDigestWriter() *digestWriter {
	return &digestWriter{hasher: sha256.New()}
}

func (writer *digestWriter) Write(content []byte) (int, error) {
	n, err := writer.hasher.Write(content)
	writer.count += int64(n)
	return n, err
}

func (writer *digestWriter) sum() string {
	return hex.EncodeToString(writer.hasher.Sum(nil))
}
