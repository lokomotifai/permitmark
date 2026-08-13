package secret

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/lokomotifai/permitmark/internal/core"
)

const catalogVersion = 1

type CatalogEntry struct {
	Name    string `json:"name"`
	LastSet string `json:"last_set_utc"`
}

type catalogDocument struct {
	Version int            `json:"version"`
	Entries []CatalogEntry `json:"entries"`
}

type catalogFiles interface {
	Read(string) ([]byte, error)
	Replace(string, []byte) error
}

type Catalog struct {
	path  string
	files catalogFiles
}

func NewCatalog(path string) *Catalog {
	return &Catalog{path: path, files: osCatalogFiles{}}
}

func newCatalog(path string, files catalogFiles) *Catalog {
	return &Catalog{path: path, files: files}
}

func (catalog *Catalog) List() ([]CatalogEntry, error) {
	document, err := catalog.load()
	if err != nil {
		return nil, err
	}
	entries := make([]CatalogEntry, len(document.Entries))
	copy(entries, document.Entries)
	return entries, nil
}

func (catalog *Catalog) Upsert(name string, timestamp time.Time) error {
	if _, err := core.ParseSecretName(name); err != nil {
		return newError(CodeInvalidInput, "catalog-name", "")
	}
	if timestamp.Location() != time.UTC {
		return newError(CodeInvalidInput, "catalog-time", name)
	}
	document, err := catalog.load()
	if err != nil {
		return err
	}
	formatted := timestamp.Format(time.RFC3339Nano)
	found := false
	for index := range document.Entries {
		if document.Entries[index].Name == name {
			document.Entries[index].LastSet = formatted
			found = true
			break
		}
	}
	if !found {
		document.Entries = append(document.Entries, CatalogEntry{Name: name, LastSet: formatted})
	}
	return catalog.write(document)
}

func (catalog *Catalog) Remove(name string) error {
	if _, err := core.ParseSecretName(name); err != nil {
		return newError(CodeInvalidInput, "catalog-name", "")
	}
	document, err := catalog.load()
	if err != nil {
		return err
	}
	entries := document.Entries[:0]
	for _, entry := range document.Entries {
		if entry.Name != name {
			entries = append(entries, entry)
		}
	}
	document.Entries = entries
	return catalog.write(document)
}

func (catalog *Catalog) load() (catalogDocument, error) {
	data, err := catalog.files.Read(catalog.path)
	if errors.Is(err, os.ErrNotExist) {
		return catalogDocument{Version: catalogVersion, Entries: []CatalogEntry{}}, nil
	}
	if err != nil {
		return catalogDocument{}, newError(CodeCatalog, "read", "")
	}
	if err := rejectDuplicateJSONNames(data); err != nil {
		return catalogDocument{}, newError(CodeCorrupt, "catalog", "")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var document catalogDocument
	if err := decoder.Decode(&document); err != nil {
		return catalogDocument{}, newError(CodeCorrupt, "catalog", "")
	}
	if err := requireJSONEOF(decoder); err != nil || document.Version != catalogVersion {
		return catalogDocument{}, newError(CodeCorrupt, "catalog", "")
	}
	last := ""
	for _, entry := range document.Entries {
		if _, err := core.ParseSecretName(entry.Name); err != nil || entry.Name <= last {
			return catalogDocument{}, newError(CodeCorrupt, "catalog", "")
		}
		parsed, err := time.Parse(time.RFC3339Nano, entry.LastSet)
		if err != nil || parsed.Location() != time.UTC || parsed.Format(time.RFC3339Nano) != entry.LastSet {
			return catalogDocument{}, newError(CodeCorrupt, "catalog", "")
		}
		last = entry.Name
	}
	return document, nil
}

func (catalog *Catalog) write(document catalogDocument) error {
	sort.Slice(document.Entries, func(left, right int) bool {
		return document.Entries[left].Name < document.Entries[right].Name
	})
	data, err := json.Marshal(document)
	if err != nil {
		return newError(CodeCatalog, "encode", "")
	}
	data = append(data, '\n')
	if err := catalog.files.Replace(catalog.path, data); err != nil {
		return newError(CodeCatalog, "replace", "")
	}
	return nil
}

func requireJSONEOF(decoder *json.Decoder) error {
	var trailing any
	err := decoder.Decode(&trailing)
	if err == io.EOF {
		return nil
	}
	return errors.New("trailing JSON")
}

// rejectDuplicateJSONNames applies to all object levels before typed decode.
func rejectDuplicateJSONNames(data []byte) error {
	type frame struct {
		object    bool
		expectKey bool
		keys      map[string]struct{}
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var stack []frame
	consumeValue := func() {
		if len(stack) > 0 && stack[len(stack)-1].object && !stack[len(stack)-1].expectKey {
			stack[len(stack)-1].expectKey = true
		}
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if delimiter, ok := token.(json.Delim); ok {
			switch delimiter {
			case '{':
				consumeValue()
				stack = append(stack, frame{object: true, expectKey: true, keys: make(map[string]struct{})})
			case '[':
				consumeValue()
				stack = append(stack, frame{})
			case '}', ']':
				if len(stack) == 0 {
					return errors.New("invalid JSON nesting")
				}
				stack = stack[:len(stack)-1]
			}
			continue
		}
		if len(stack) > 0 && stack[len(stack)-1].object && stack[len(stack)-1].expectKey {
			key, ok := token.(string)
			if !ok {
				return errors.New("invalid JSON object key")
			}
			if _, duplicate := stack[len(stack)-1].keys[key]; duplicate {
				return errors.New("duplicate JSON object key")
			}
			stack[len(stack)-1].keys[key] = struct{}{}
			stack[len(stack)-1].expectKey = false
			continue
		}
		consumeValue()
	}
}

type osCatalogFiles struct{}

func (osCatalogFiles) Read(path string) ([]byte, error) {
	if err := verifyCatalogFile(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (osCatalogFiles) Replace(path string, data []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	if err := secureCatalogDirectory(directory); err != nil {
		return err
	}
	temporary, createErr := os.CreateTemp(directory, ".permitmark-catalog-")
	if createErr != nil {
		return createErr
	}
	temporaryPath := temporary.Name()
	complete := false
	defer func() {
		_ = temporary.Close()
		if !complete {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return err
	}
	if err := secureCatalogFile(temporaryPath); err != nil {
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		return err
	}
	if err := temporary.Sync(); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := replaceFile(temporaryPath, path); err != nil {
		return err
	}
	complete = true
	if err := secureCatalogFile(path); err != nil {
		return err
	}
	if err := syncCatalogDirectory(directory); err != nil {
		return err
	}
	return verifyCatalogFile(path)
}
