// Package redact provides adapter-neutral, bounded streaming redaction.
package redact

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"math"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/lokomotifai/permitmark/internal/core"
)

const (
	minimumValueBytes       = 8
	maximumValueBytes       = 65536
	streamBufferBytes       = 32 * 1024
	maximumEntropyRun       = 512
	maximumReplacementBytes = len("[PERMITMARK_REDACTED:]") + 64
)

var (
	// ErrClosed means a stream has already reached EOF and flushed successfully.
	ErrClosed = errors.New("permitmark: redactor closed")
	// ErrAborted means another stream or the caller aborted coordinated redaction.
	ErrAborted = errors.New("permitmark: redaction aborted")
	// ErrOutput means the destination failed or violated the io.Writer contract.
	// The destination's error is deliberately not wrapped because it is untrusted.
	ErrOutput = errors.New("permitmark: redaction output unavailable")
	// ErrSource means a source read failed before EOF. The source error is not wrapped.
	ErrSource = errors.New("permitmark: redaction input unavailable")
	// ErrInvalidValue means a value did not satisfy the already-resolved secret contract.
	ErrInvalidValue = errors.New("permitmark: invalid redaction value")
)

// NamedValue transfers ownership of Value to a constructor in this package. The
// caller must not read or mutate Value after the call begins. Constructors zero
// every supplied Value on success and failure.
type NamedValue struct {
	Name  core.SecretName
	Value []byte
}

// Options controls explicitly optional redaction behavior.
type Options struct {
	// ScanHighEntropy enables the compatibility-scoped entropy candidate pass.
	// Its zero value is false, so exact matched redaction is the default.
	ScanHighEntropy bool
	// Cancel is called at most once after a source, destination, or explicit
	// abort failure. It must be safe to call from an arbitrary goroutine.
	Cancel func()
}

type patternMaterial struct {
	bytes []byte
	name  string
}

type patternMetadata struct {
	length int
	name   string
}

type automatonNode struct {
	firstEdge  int
	failure    int
	outputLink int
	patternID  int
}

type automatonEdge struct {
	symbol byte
	target int
	next   int
}

type patternSet struct {
	nodes       []automatonNode
	edges       []automatonEdge
	patterns    []patternMetadata
	maximumSize int
}

func newPatternSet(values []NamedValue) (*patternSet, error) {
	defer func() {
		for index := range values {
			zero(values[index].Value)
		}
	}()

	if len(values) == 0 || len(values) > 64 {
		return nil, ErrInvalidValue
	}

	materials := make([]patternMaterial, 0, len(values)*5)
	cleanupMaterials := true
	defer func() {
		if cleanupMaterials {
			zeroMaterials(materials)
		}
	}()

	for index := range values {
		value := values[index].Value
		name := values[index].Name.String()
		if name == "" || len(value) < minimumValueBytes || len(value) > maximumValueBytes ||
			!utf8.Valid(value) || bytes.IndexByte(value, 0) >= 0 {
			return nil, ErrInvalidValue
		}

		raw := append([]byte(nil), value...)
		materials = append(materials, patternMaterial{bytes: raw, name: name})
		for _, encoding := range []*base64.Encoding{
			base64.StdEncoding,
			base64.RawStdEncoding,
			base64.URLEncoding,
			base64.RawURLEncoding,
		} {
			encoded := make([]byte, encoding.EncodedLen(len(value)))
			encoding.Encode(encoded, value)
			materials = append(materials, patternMaterial{bytes: encoded, name: name})
		}
	}

	sort.Slice(materials, func(left, right int) bool {
		comparison := bytes.Compare(materials[left].bytes, materials[right].bytes)
		if comparison != 0 {
			return comparison < 0
		}
		return materials[left].name < materials[right].name
	})

	unique := materials[:0]
	for index := range materials {
		candidate := materials[index]
		if len(unique) != 0 && bytes.Equal(unique[len(unique)-1].bytes, candidate.bytes) {
			zero(candidate.bytes)
			continue
		}
		unique = append(unique, candidate)
	}
	materials = unique

	set := &patternSet{}
	if err := set.build(materials); err != nil {
		set.zero()
		return nil, err
	}
	zeroMaterials(materials)
	cleanupMaterials = false
	return set, nil
}

func (set *patternSet) build(materials []patternMaterial) error {
	if len(materials) == 0 {
		return ErrInvalidValue
	}
	totalPatternBytes := 0
	for index := range materials {
		totalPatternBytes += len(materials[index].bytes)
	}
	set.nodes = make([]automatonNode, 1, totalPatternBytes+1)
	set.nodes[0] = newAutomatonNode()
	set.edges = make([]automatonEdge, 0, totalPatternBytes)
	set.patterns = make([]patternMetadata, 0, len(materials))

	for index := range materials {
		material := &materials[index]
		if len(material.bytes) > set.maximumSize {
			set.maximumSize = len(material.bytes)
		}
		patternID := len(set.patterns)
		set.patterns = append(set.patterns, patternMetadata{length: len(material.bytes), name: material.name})
		state := 0
		for _, symbol := range material.bytes {
			next := set.transition(state, symbol)
			if next < 0 {
				next = len(set.nodes)
				set.nodes = append(set.nodes, newAutomatonNode())
				set.edges = append(set.edges, automatonEdge{
					symbol: symbol,
					target: next,
					next:   set.nodes[state].firstEdge,
				})
				set.nodes[state].firstEdge = len(set.edges) - 1
			}
			state = next
		}
		set.nodes[state].patternID = patternID
	}

	queue := make([]int, 0, len(set.nodes)-1)
	for edgeID := set.nodes[0].firstEdge; edgeID >= 0; edgeID = set.edges[edgeID].next {
		child := set.edges[edgeID].target
		set.nodes[child].failure = 0
		set.nodes[child].outputLink = -1
		queue = append(queue, child)
	}
	for cursor := 0; cursor < len(queue); cursor++ {
		state := queue[cursor]
		for edgeID := set.nodes[state].firstEdge; edgeID >= 0; edgeID = set.edges[edgeID].next {
			edge := set.edges[edgeID]
			failure := set.nodes[state].failure
			for failure != 0 && set.transition(failure, edge.symbol) < 0 {
				failure = set.nodes[failure].failure
			}
			if target := set.transition(failure, edge.symbol); target >= 0 && target != edge.target {
				failure = target
			} else {
				failure = 0
			}
			set.nodes[edge.target].failure = failure
			if set.nodes[failure].patternID >= 0 {
				set.nodes[edge.target].outputLink = failure
			} else {
				set.nodes[edge.target].outputLink = set.nodes[failure].outputLink
			}
			queue = append(queue, edge.target)
		}
	}
	for index := range queue {
		queue[index] = 0
	}
	return nil
}

func newAutomatonNode() automatonNode {
	return automatonNode{firstEdge: -1, outputLink: -1, patternID: -1}
}

func (set *patternSet) transition(state int, symbol byte) int {
	for edgeID := set.nodes[state].firstEdge; edgeID >= 0; edgeID = set.edges[edgeID].next {
		if set.edges[edgeID].symbol == symbol {
			return set.edges[edgeID].target
		}
	}
	return -1
}

func (set *patternSet) nextState(state int, symbol byte) int {
	for {
		if next := set.transition(state, symbol); next >= 0 {
			return next
		}
		if state == 0 {
			return 0
		}
		state = set.nodes[state].failure
	}
}

func (set *patternSet) zero() {
	if set == nil {
		return
	}
	for index := range set.edges {
		set.edges[index] = automatonEdge{}
	}
	for index := range set.nodes {
		set.nodes[index] = automatonNode{}
	}
	for index := range set.patterns {
		set.patterns[index] = patternMetadata{}
	}
	set.edges = nil
	set.nodes = nil
	set.patterns = nil
	set.maximumSize = 0
}

func zeroMaterials(materials []patternMaterial) {
	for index := range materials {
		zero(materials[index].bytes)
		materials[index] = patternMaterial{}
	}
}

func zero(value []byte) {
	for index := range value {
		value[index] = 0
	}
}

type outputStage interface {
	Write([]byte) (int, error)
	WriteReplacement([]byte) error
	Close() error
}

type destinationStage struct {
	destination io.Writer
}

func (stage *destinationStage) Write(content []byte) (int, error) {
	n, err := stage.destination.Write(content)
	if n != len(content) || err != nil {
		return n, ErrOutput
	}
	return n, nil
}

func (stage *destinationStage) WriteReplacement(content []byte) error {
	return writeExactly(stage.destination, content)
}

func (stage *destinationStage) Close() error { return nil }

type entropyStage struct {
	destination io.Writer
	candidate   [maximumEntropyRun + 1]byte
	length      int
	overlong    bool
	closed      bool
}

func (stage *entropyStage) Write(content []byte) (int, error) {
	if stage.closed {
		return 0, ErrClosed
	}
	consumed := 0
	for consumed < len(content) {
		if stage.overlong {
			end := consumed
			for end < len(content) && isEntropyCharacter(content[end]) {
				end++
			}
			if end > consumed {
				if err := writeExactly(stage.destination, content[consumed:end]); err != nil {
					return end, err
				}
				consumed = end
			}
			if consumed == len(content) {
				break
			}
			stage.overlong = false
			if err := writeExactly(stage.destination, content[consumed:consumed+1]); err != nil {
				return consumed + 1, err
			}
			consumed++
			continue
		}

		if isEntropyCharacter(content[consumed]) {
			stage.candidate[stage.length] = content[consumed]
			stage.length++
			consumed++
			if stage.length > maximumEntropyRun {
				if err := writeExactly(stage.destination, stage.candidate[:stage.length]); err != nil {
					stage.clearCandidate()
					return consumed, err
				}
				stage.clearCandidate()
				stage.overlong = true
			}
			continue
		}

		if err := stage.flushCandidate(); err != nil {
			return consumed, err
		}
		if err := writeExactly(stage.destination, content[consumed:consumed+1]); err != nil {
			return consumed + 1, err
		}
		consumed++
	}
	return len(content), nil
}

func (stage *entropyStage) Close() error {
	if stage.closed {
		return nil
	}
	stage.closed = true
	if stage.overlong {
		return nil
	}
	return stage.flushCandidate()
}

func (stage *entropyStage) WriteReplacement(content []byte) error {
	if stage.closed {
		return ErrClosed
	}
	if !stage.overlong {
		if err := stage.flushCandidate(); err != nil {
			return err
		}
	}
	stage.overlong = false
	return writeExactly(stage.destination, content)
}

func (stage *entropyStage) flushCandidate() error {
	if stage.length == 0 {
		return nil
	}
	candidate := stage.candidate[:stage.length]
	var output []byte
	if shouldRedactEntropy(candidate) {
		output = []byte("[PERMITMARK_REDACTED:HIGH_ENTROPY]")
	} else {
		output = candidate
	}
	err := writeExactly(stage.destination, output)
	stage.clearCandidate()
	return err
}

func (stage *entropyStage) clearCandidate() {
	zero(stage.candidate[:stage.length])
	stage.length = 0
}

func isEntropyCharacter(character byte) bool {
	return character >= 'A' && character <= 'Z' ||
		character >= 'a' && character <= 'z' ||
		character >= '0' && character <= '9' ||
		character == '_' || character == '.' || character == '/' ||
		character == '+' || character == '=' || character == '-'
}

func shouldRedactEntropy(candidate []byte) bool {
	if len(candidate) < 32 || len(candidate) > maximumEntropyRun {
		return false
	}
	var counts [256]int
	var upper, lower, digit, punctuation bool
	for _, character := range candidate {
		counts[character]++
		switch {
		case character >= 'A' && character <= 'Z':
			upper = true
		case character >= 'a' && character <= 'z':
			lower = true
		case character >= '0' && character <= '9':
			digit = true
		default:
			punctuation = true
		}
	}
	classes := 0
	for _, present := range []bool{upper, lower, digit, punctuation} {
		if present {
			classes++
		}
	}
	if classes < 3 {
		return false
	}

	length := float64(len(candidate))
	entropy := math.Log2(length)
	for _, count := range counts {
		if count != 0 {
			frequency := float64(count) / length
			entropy -= frequency * math.Log2(float64(count))
		}
	}
	return entropy >= 4.0
}

func writeExactly(destination io.Writer, content []byte) error {
	if len(content) == 0 {
		return nil
	}
	n, err := destination.Write(content)
	if n != len(content) || err != nil {
		return ErrOutput
	}
	return nil
}

type pendingMatch struct {
	length    int
	patternID int
}

type streamScanner struct {
	set         *patternSet
	stage       outputStage
	pending     []byte
	matches     []pendingMatch
	head        int
	count       int
	base        int64
	next        int64
	state       int
	output      []byte
	replacement [maximumReplacementBytes]byte
	closed      bool
}

func newStreamScanner(set *patternSet, destination io.Writer, entropy bool) *streamScanner {
	var stage outputStage = &destinationStage{destination: destination}
	if entropy {
		stage = &entropyStage{destination: destination}
	}
	return &streamScanner{
		set:     set,
		stage:   stage,
		pending: make([]byte, set.maximumSize),
		matches: make([]pendingMatch, set.maximumSize),
		output:  make([]byte, 0, streamBufferBytes),
	}
}

func (scanner *streamScanner) Write(content []byte) (int, error) {
	if scanner.closed {
		return 0, ErrClosed
	}
	for index, character := range content {
		if err := scanner.consume(character); err != nil {
			scanner.poison()
			return index + 1, err
		}
	}
	return len(content), nil
}

func (scanner *streamScanner) consume(character byte) error {
	if scanner.count == len(scanner.pending) {
		return ErrAborted
	}
	slot := (scanner.head + scanner.count) % len(scanner.pending)
	scanner.pending[slot] = character
	scanner.matches[slot] = pendingMatch{}
	scanner.count++
	end := scanner.next
	scanner.next++

	scanner.state = scanner.set.nextState(scanner.state, character)
	for outputState := scanner.state; outputState >= 0; outputState = scanner.set.nodes[outputState].outputLink {
		patternID := scanner.set.nodes[outputState].patternID
		if patternID < 0 {
			continue
		}
		metadata := scanner.set.patterns[patternID]
		start := end - int64(metadata.length) + 1
		if start < scanner.base || start >= scanner.base+int64(scanner.count) {
			continue
		}
		offset := int(start - scanner.base)
		matchSlot := (scanner.head + offset) % len(scanner.pending)
		current := scanner.matches[matchSlot]
		if current.length == 0 || metadata.length > current.length ||
			metadata.length == current.length && metadata.name < scanner.set.patterns[current.patternID].name {
			scanner.matches[matchSlot] = pendingMatch{length: metadata.length, patternID: patternID}
		}
	}

	if scanner.count == len(scanner.pending) {
		return scanner.emitFront()
	}
	return nil
}

func (scanner *streamScanner) emitFront() error {
	match := scanner.matches[scanner.head]
	if match.length != 0 {
		name := scanner.set.patterns[match.patternID].name
		if err := scanner.flushOutput(); err != nil {
			return err
		}
		replacement := scanner.replacement[:0]
		replacement = append(replacement, []byte("[PERMITMARK_REDACTED:")...)
		replacement = append(replacement, []byte(name)...)
		replacement = append(replacement, ']')
		if err := scanner.stage.WriteReplacement(replacement); err != nil {
			zero(replacement)
			return err
		}
		zero(replacement)
		scanner.drop(match.length)
		return nil
	}
	if err := scanner.emit(scanner.pending[scanner.head : scanner.head+1]); err != nil {
		return err
	}
	scanner.drop(1)
	return nil
}

func (scanner *streamScanner) emit(content []byte) error {
	for len(content) != 0 {
		available := cap(scanner.output) - len(scanner.output)
		if available == 0 {
			if err := scanner.flushOutput(); err != nil {
				return err
			}
			available = cap(scanner.output)
		}
		if available > len(content) {
			available = len(content)
		}
		scanner.output = append(scanner.output, content[:available]...)
		content = content[available:]
	}
	return nil
}

func (scanner *streamScanner) flushOutput() error {
	if len(scanner.output) == 0 {
		return nil
	}
	n, err := scanner.stage.Write(scanner.output)
	if n != len(scanner.output) || err != nil {
		zero(scanner.output)
		scanner.output = scanner.output[:0]
		return ErrOutput
	}
	zero(scanner.output)
	zero(scanner.replacement[:])
	scanner.output = scanner.output[:0]
	return nil
}

func (scanner *streamScanner) drop(length int) {
	for count := 0; count < length; count++ {
		scanner.pending[scanner.head] = 0
		scanner.matches[scanner.head] = pendingMatch{}
		scanner.head = (scanner.head + 1) % len(scanner.pending)
	}
	scanner.count -= length
	scanner.base += int64(length)
}

func (scanner *streamScanner) Close() error {
	if scanner.closed {
		return nil
	}
	scanner.closed = true
	for scanner.count != 0 {
		if err := scanner.emitFront(); err != nil {
			scanner.poison()
			return err
		}
	}
	if err := scanner.flushOutput(); err != nil {
		scanner.poison()
		return err
	}
	if err := scanner.stage.Close(); err != nil {
		scanner.poison()
		return ErrOutput
	}
	scanner.clearState()
	return nil
}

func (scanner *streamScanner) poison() {
	scanner.closed = true
	scanner.clearState()
}

func (scanner *streamScanner) clearState() {
	zero(scanner.pending)
	for index := range scanner.matches {
		scanner.matches[index] = pendingMatch{}
	}
	zero(scanner.output)
	scanner.pending = nil
	scanner.matches = nil
	scanner.output = nil
	scanner.head = 0
	scanner.count = 0
	scanner.base = 0
	scanner.next = 0
	scanner.state = 0
	if entropy, ok := scanner.stage.(*entropyStage); ok {
		entropy.clearCandidate()
	}
}

// Writer redacts one byte stream. It is safe for sequential use; concurrent
// calls on the same Writer are serialized. Close is the EOF signal.
type Writer struct {
	mu       sync.Mutex
	owner    *Coordinator
	scanner  *streamScanner
	closed   bool
	closeErr error
}

// NewWriter constructs a single-stream redactor and takes ownership of values.
func NewWriter(destination io.Writer, values []NamedValue, options Options) (*Writer, error) {
	coordinator, err := newCoordinator([]io.Writer{destination}, values, options)
	if err != nil {
		return nil, err
	}
	return coordinator.streams[0], nil
}

func (writer *Writer) Write(content []byte) (int, error) {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.closed {
		if writer.closeErr != nil {
			return 0, writer.closeErr
		}
		return 0, ErrClosed
	}
	if err := writer.owner.begin(); err != nil {
		writer.closed = true
		writer.closeErr = err
		return 0, err
	}
	n, err := writer.scanner.Write(content)
	writer.owner.end(err, false)
	if err != nil {
		writer.closed = true
		writer.closeErr = err
	}
	return n, err
}

func (writer *Writer) Close() error {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.closed {
		return writer.closeErr
	}
	writer.closed = true
	if err := writer.owner.begin(); err != nil {
		writer.closeErr = err
		writer.owner.closeWithoutActivity()
		return err
	}
	err := writer.scanner.Close()
	writer.owner.end(err, true)
	writer.closeErr = err
	return err
}

func (writer *Writer) abort() {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.closed {
		return
	}
	writer.closed = true
	writer.closeErr = ErrAborted
	writer.scanner.poison()
	writer.owner.closeWithoutActivity()
}

// Coordinator owns one pattern set and independent stdout and stderr scanners.
// A failure in either stream aborts both streams and invokes Options.Cancel.
type Coordinator struct {
	mu         sync.Mutex
	condition  *sync.Cond
	set        *patternSet
	streams    []*Writer
	active     int
	open       int
	aborted    bool
	zeroed     bool
	cancel     func()
	cancelOnce sync.Once
}

// NewCoordinator constructs independent stdout and stderr wrappers and takes
// ownership of every supplied value buffer.
func NewCoordinator(stdout, stderr io.Writer, values []NamedValue, options Options) (*Coordinator, error) {
	return newCoordinator([]io.Writer{stdout, stderr}, values, options)
}

func newCoordinator(destinations []io.Writer, values []NamedValue, options Options) (*Coordinator, error) {
	set, err := newPatternSet(values)
	if err != nil {
		if options.Cancel != nil {
			options.Cancel()
		}
		return nil, err
	}
	coordinator := &Coordinator{set: set, open: len(destinations), cancel: options.Cancel}
	coordinator.condition = sync.NewCond(&coordinator.mu)
	for _, destination := range destinations {
		writer := &Writer{owner: coordinator}
		writer.scanner = newStreamScanner(set, destination, options.ScanHighEntropy)
		coordinator.streams = append(coordinator.streams, writer)
	}
	return coordinator, nil
}

// Stdout returns the stdout redaction wrapper.
func (coordinator *Coordinator) Stdout() *Writer { return coordinator.streams[0] }

// Stderr returns the stderr redaction wrapper.
func (coordinator *Coordinator) Stderr() *Writer { return coordinator.streams[1] }

func (coordinator *Coordinator) begin() error {
	coordinator.mu.Lock()
	defer coordinator.mu.Unlock()
	if coordinator.aborted {
		return ErrAborted
	}
	if coordinator.zeroed {
		return ErrClosed
	}
	coordinator.active++
	return nil
}

func (coordinator *Coordinator) end(streamErr error, closed bool) {
	shouldCancel := false
	coordinator.mu.Lock()
	coordinator.active--
	if closed {
		coordinator.open--
	}
	if streamErr != nil && !coordinator.aborted {
		coordinator.aborted = true
		shouldCancel = true
	}
	coordinator.maybeZeroLocked()
	coordinator.condition.Broadcast()
	coordinator.mu.Unlock()
	if shouldCancel {
		coordinator.invokeCancel()
	}
}

func (coordinator *Coordinator) closeWithoutActivity() {
	coordinator.mu.Lock()
	coordinator.open--
	coordinator.maybeZeroLocked()
	coordinator.condition.Broadcast()
	coordinator.mu.Unlock()
}

func (coordinator *Coordinator) maybeZeroLocked() {
	if !coordinator.zeroed && coordinator.active == 0 && (coordinator.aborted || coordinator.open == 0) {
		if coordinator.aborted {
			for _, stream := range coordinator.streams {
				stream.scanner.poison()
			}
		}
		coordinator.set.zero()
		coordinator.zeroed = true
	}
}

func (coordinator *Coordinator) invokeCancel() {
	coordinator.cancelOnce.Do(func() {
		if coordinator.cancel != nil {
			coordinator.cancel()
		}
	})
}

// Abort stops both streams without emitting their unproven pending suffixes.
func (coordinator *Coordinator) Abort() {
	coordinator.mu.Lock()
	first := !coordinator.aborted
	coordinator.aborted = true
	coordinator.maybeZeroLocked()
	coordinator.condition.Broadcast()
	coordinator.mu.Unlock()
	if first {
		coordinator.invokeCancel()
	}
}

// Close supplies EOF to both streams and waits for active operations. It does
// not close the caller-owned stdout or stderr destinations.
func (coordinator *Coordinator) Close() error {
	var first error
	for _, stream := range coordinator.streams {
		if err := stream.Close(); err != nil && first == nil {
			first = err
		}
	}
	coordinator.mu.Lock()
	for coordinator.active != 0 {
		coordinator.condition.Wait()
	}
	coordinator.maybeZeroLocked()
	coordinator.mu.Unlock()
	return first
}

type copyResult struct {
	err error
}

// Copy concurrently drains stdout and stderr through their separate scanners.
// EOF flushes exact pending bytes; a non-EOF read error aborts without emitting
// the unproven suffix. Returned errors are stable and contain no source text.
func (coordinator *Coordinator) Copy(stdout, stderr io.Reader) error {
	readers := []io.Reader{stdout, stderr}
	results := make(chan copyResult, 2)
	for index, stream := range coordinator.streams {
		reader := readers[index]
		writer := stream
		go func() {
			buffer := make([]byte, streamBufferBytes)
			_, err := io.CopyBuffer(writer, reader, buffer)
			zero(buffer)
			if err != nil {
				if !errors.Is(err, ErrOutput) && !errors.Is(err, ErrAborted) && !errors.Is(err, ErrClosed) {
					coordinator.Abort()
					err = ErrSource
				}
				writer.abort()
				results <- copyResult{err: err}
				return
			}
			results <- copyResult{err: writer.Close()}
		}()
	}
	first := <-results
	second := <-results
	return deterministicCopyError(first.err, second.err)
}

func deterministicCopyError(errorsToChoose ...error) error {
	for _, target := range []error{ErrOutput, ErrSource, ErrAborted, ErrClosed} {
		for _, candidate := range errorsToChoose {
			if errors.Is(candidate, target) {
				return target
			}
		}
	}
	return nil
}
