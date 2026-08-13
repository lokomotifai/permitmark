// Command releasearchive writes deterministic flat tar.gz or zip archives for
// the local snapshot gate. It is not included in the PermitMark binary.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var allowedFiles = map[string]bool{
	"permitmark": true, "permitmark.exe": true,
	"LICENSE": true, "NOTICE": true, "README.md": true, "CHECKSUMS.md": true,
}

func main() {
	var format, output, root string
	var epoch int64
	flag.StringVar(&format, "format", "", "tar.gz or zip")
	flag.StringVar(&output, "output", "", "archive output path")
	flag.StringVar(&root, "root", "", "flat input directory")
	flag.Int64Var(&epoch, "epoch", 0, "normalized Unix timestamp")
	flag.Parse()
	if flag.NArg() != 0 || output == "" || root == "" || epoch < 315532800 || format != "tar.gz" && format != "zip" {
		fatal(errors.New("invalid releasearchive arguments"))
	}
	entries, err := readEntries(root)
	if err != nil {
		fatal(err)
	}
	if format == "tar.gz" {
		err = writeTarGzip(output, entries, time.Unix(epoch, 0).UTC())
	} else {
		err = writeZip(output, entries, time.Unix(epoch, 0).UTC())
	}
	if err != nil {
		fatal(err)
	}
}

type entry struct {
	name string
	data []byte
	mode os.FileMode
}

func readEntries(root string) ([]entry, error) {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return nil, errors.New("releasearchive: input root unavailable")
	}
	directoryEntries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	entries := make([]entry, 0, len(directoryEntries))
	binaryCount := 0
	for _, directoryEntry := range directoryEntries {
		name := directoryEntry.Name()
		if directoryEntry.IsDir() || !allowedFiles[name] || strings.ContainsAny(name, `/\\`) {
			return nil, fmt.Errorf("releasearchive: unexpected entry %q", name)
		}
		entryInfo, err := directoryEntry.Info()
		if err != nil || !entryInfo.Mode().IsRegular() || entryInfo.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("releasearchive: unsafe entry %q", name)
		}
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return nil, err
		}
		mode := os.FileMode(0o644)
		if name == "permitmark" || name == "permitmark.exe" {
			mode = 0o755
			binaryCount++
		}
		entries = append(entries, entry{name: name, data: data, mode: mode})
	}
	if len(entries) != 5 || binaryCount != 1 {
		return nil, errors.New("releasearchive: exact five-file contract not met")
	}
	sort.Slice(entries, func(left, right int) bool { return entries[left].name < entries[right].name })
	return entries, nil
}

func writeTarGzip(output string, entries []entry, timestamp time.Time) (resultErr error) {
	file, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	compressed, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return err
	}
	compressed.ModTime = timestamp
	compressed.OS = 255
	archive := tar.NewWriter(compressed)
	for _, item := range entries {
		header := &tar.Header{Name: item.name, Mode: int64(item.mode), Size: int64(len(item.data)), ModTime: timestamp, Uid: 0, Gid: 0, Uname: "root", Gname: "root", Format: tar.FormatUSTAR}
		if err := archive.WriteHeader(header); err != nil {
			return err
		}
		if _, err := archive.Write(item.data); err != nil {
			return err
		}
	}
	if err := archive.Close(); err != nil {
		return err
	}
	return compressed.Close()
}

func writeZip(output string, entries []entry, timestamp time.Time) (resultErr error) {
	file, err := os.OpenFile(output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	archive := zip.NewWriter(file)
	for _, item := range entries {
		header := &zip.FileHeader{Name: item.name, Method: zip.Deflate}
		header.Modified = timestamp
		header.SetMode(item.mode)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := writer.Write(item.data); err != nil {
			return err
		}
	}
	return archive.Close()
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
