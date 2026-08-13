// Command releasesbom emits a deterministic SPDX 2.3 JSON document from the
// Go build information in one cross-platform PermitMark binary.
package main

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"runtime/debug"
	"sort"
)

type document struct {
	SPDXVersion       string         `json:"spdxVersion"`
	DataLicense       string         `json:"dataLicense"`
	SPDXID            string         `json:"SPDXID"`
	Name              string         `json:"name"`
	DocumentNamespace string         `json:"documentNamespace"`
	Comment           string         `json:"comment"`
	CreationInfo      creationInfo   `json:"creationInfo"`
	DocumentDescribes []string       `json:"documentDescribes"`
	Packages          []packageEntry `json:"packages"`
	Relationships     []relationship `json:"relationships"`
}

type creationInfo struct {
	Created  string   `json:"created"`
	Creators []string `json:"creators"`
}

type packageEntry struct {
	Name             string        `json:"name"`
	SPDXID           string        `json:"SPDXID"`
	VersionInfo      string        `json:"versionInfo"`
	DownloadLocation string        `json:"downloadLocation"`
	FilesAnalyzed    bool          `json:"filesAnalyzed"`
	LicenseConcluded string        `json:"licenseConcluded"`
	LicenseDeclared  string        `json:"licenseDeclared"`
	CopyrightText    string        `json:"copyrightText"`
	Checksums        []checksum    `json:"checksums,omitempty"`
	ExternalRefs     []externalRef `json:"externalRefs"`
}

type checksum struct {
	Algorithm     string `json:"algorithm"`
	ChecksumValue string `json:"checksumValue"`
}

type externalRef struct {
	ReferenceCategory string `json:"referenceCategory"`
	ReferenceType     string `json:"referenceType"`
	ReferenceLocator  string `json:"referenceLocator"`
}

type relationship struct {
	SPDXElementID      string `json:"spdxElementId"`
	RelationshipType   string `json:"relationshipType"`
	RelatedSPDXElement string `json:"relatedSpdxElement"`
}

func main() {
	var binary, output, artifact, version, commit, created string
	flag.StringVar(&binary, "binary", "", "binary to inspect")
	flag.StringVar(&output, "output", "", "SPDX JSON output")
	flag.StringVar(&artifact, "artifact", "", "archive name")
	flag.StringVar(&version, "version", "", "snapshot version")
	flag.StringVar(&commit, "commit", "", "source commit")
	flag.StringVar(&created, "created", "", "reproducible RFC3339 timestamp")
	flag.Parse()
	if flag.NArg() != 0 || binary == "" || output == "" || artifact == "" || version == "" || len(commit) != 40 || created == "" {
		fatal(errors.New("releasesbom: invalid arguments"))
	}
	info, err := buildinfo.ReadFile(binary)
	if err != nil || info.Path != "github.com/lokomotifai/permitmark/cmd/permitmark" {
		fatal(errors.New("releasesbom: unexpected Go build information"))
	}
	binaryBytes, err := os.ReadFile(binary)
	if err != nil {
		fatal(err)
	}
	binaryDigest := sha256.Sum256(binaryBytes)
	rootID := spdxID(info.Main.Path)
	documentValue := document{
		SPDXVersion: "SPDX-2.3", DataLicense: "CC0-1.0", SPDXID: "SPDXRef-DOCUMENT",
		Name: "permitmark-" + artifact, DocumentNamespace: "urn:permitmark:sbom:sha256:" + hex.EncodeToString(binaryDigest[:]),
		Comment:           "source_commit=" + commit + "; artifact=" + artifact,
		CreationInfo:      creationInfo{Created: created, Creators: []string{"Tool: permitmark-releasesbom-v1"}},
		DocumentDescribes: []string{rootID},
	}
	documentValue.Packages = append(documentValue.Packages, newPackage(info.Main.Path, version, rootID, "Apache-2.0", hex.EncodeToString(binaryDigest[:])))
	dependencies := append([]*debug.Module(nil), info.Deps...)
	sort.Slice(dependencies, func(left, right int) bool {
		return moduleIdentity(dependencies[left]) < moduleIdentity(dependencies[right])
	})
	for _, dependency := range dependencies {
		module := dependency
		if dependency.Replace != nil {
			module = dependency.Replace
		}
		id := spdxID(module.Path + "@" + module.Version)
		documentValue.Packages = append(documentValue.Packages, newPackage(module.Path, module.Version, id, "NOASSERTION", ""))
		documentValue.Relationships = append(documentValue.Relationships, relationship{SPDXElementID: rootID, RelationshipType: "DEPENDS_ON", RelatedSPDXElement: id})
	}
	encoded, err := json.MarshalIndent(documentValue, "", "  ")
	if err != nil {
		fatal(err)
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(output, encoded, 0o600); err != nil {
		fatal(err)
	}
}

func newPackage(name, version, id, license, digest string) packageEntry {
	entry := packageEntry{Name: name, SPDXID: id, VersionInfo: version, DownloadLocation: "NOASSERTION", FilesAnalyzed: false, LicenseConcluded: "NOASSERTION", LicenseDeclared: license, CopyrightText: "NOASSERTION", ExternalRefs: []externalRef{{ReferenceCategory: "PACKAGE-MANAGER", ReferenceType: "purl", ReferenceLocator: "pkg:golang/" + url.PathEscape(name) + "@" + url.QueryEscape(version)}}}
	if digest != "" {
		entry.Checksums = []checksum{{Algorithm: "SHA256", ChecksumValue: digest}}
	}
	return entry
}

func moduleIdentity(module *debug.Module) string {
	if module.Replace != nil {
		return module.Replace.Path + "@" + module.Replace.Version
	}
	return module.Path + "@" + module.Version
}

func spdxID(value string) string {
	digest := sha256.Sum256([]byte(value))
	return "SPDXRef-Package-" + hex.EncodeToString(digest[:12])
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
