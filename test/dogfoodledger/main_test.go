package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestValidateQualifyingSanitizedLedger(t *testing.T) {
	root := t.TempDir()
	binary := privateFile(t, root, "permitmark", []byte("signed candidate"))
	binaryDigest, err := digestFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	scan := privateFile(t, root, "scan.log", []byte("managed_value_scan=PASS\nleaks=0\n"))
	scanDigest, err := digestFile(scan)
	if err != nil {
		t.Fatal(err)
	}
	commit := repeatHex("12", 20)
	verdict := privateFile(t, root, "verdict.txt", []byte("completed_utc=2023-06-30T00:00:00Z\nverdict=PASS\ncommit="+commit+"\ncandidate_binary_sha256="+binaryDigest+"\n"))
	verify := privateFile(t, root, "verify.json", []byte(`{"schema_version":1,"chain_id":"018f0000-0000-7000-8000-000000000001","records_checked":50,"final_sequence":50,"chain_head":"`+repeatHex("56", 32)+`","anchor_match":true}`))
	days := make([]day, 10)
	for index := range days {
		days[index] = day{Date: "2023-07-" + twoDigits(index+1), BinarySHA256: binaryDigest, StartVerify: true, EndVerify: true, Decisions: counts{Allow: 3, Ask: 1, Deny: 1}, HookContractChecks: 1}
	}
	days[0].BrokerRestarts = 1
	days[1].KeychainLockRecoveries = 1
	records := make([]evidenceRecordObservation, 0, 50)
	sequence := uint64(0)
	for dayIndex := 1; dayIndex <= 10; dayIndex++ {
		for decisionIndex, decision := range []string{"allow", "allow", "allow", "ask", "deny"} {
			sequence++
			records = append(records, evidenceRecordObservation{Sequence: sequence, Timestamp: fmt.Sprintf("2023-07-%02dT12:00:%02d.000000000Z", dayIndex, decisionIndex), Decision: decision})
		}
	}
	observationRaw, err := json.Marshal(evidenceObservation{SchemaVersion: 1, ChainID: "018f0000-0000-7000-8000-000000000001", RecordsChecked: 50, FinalSequence: 50, ChainHead: repeatHex("56", 32), AnchorMatch: true, Records: records})
	if err != nil {
		t.Fatal(err)
	}
	observation := privateFile(t, root, "evidence-observation.json", observationRaw)
	value := ledger{
		SchemaVersion: 1,
		Kind:          "permitmark-sanitized-dogfood-ledger-v1",
		Candidate:     candidate{Commit: commit, BinarySHA256: binaryDigest, TeamID: "ABCDE12345", IdentitySHA256: repeatHex("34", 32)},
		Interval:      interval{StartedUTC: "2023-07-01T00:00:00Z", EndedUTC: "2023-07-15T00:00:00Z", Status: "completed"},
		Days:          days,
		Final:         final{VerifyPass: true, AnchorMatch: true, FinalSequence: 50, ChainHead: repeatHex("56", 32), PermitMarkArtifactScan: true, SecretScanLogSHA256: scanDigest, WP11CandidateVerdictPass: true},
	}
	if err := os.Chmod(binary, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := validate(value, binary, scan, verdict, verify, observation, value.Candidate.TeamID, value.Candidate.IdentitySHA256); err != nil {
		t.Fatal(err)
	}
	value.Days[0].ResetTrigger = true
	if err := validate(value, binary, scan, verdict, verify, observation, value.Candidate.TeamID, value.Candidate.IdentitySHA256); err == nil {
		t.Fatal("reset-trigger ledger passed")
	}
	value.Days[0].ResetTrigger = false
	value.Days[0].Decisions.Allow++
	if err := validate(value, binary, scan, verdict, verify, observation, value.Candidate.TeamID, value.Candidate.IdentitySHA256); err == nil {
		t.Fatal("ledger aggregate differing from evidence passed")
	}
	value.Days[0].Decisions.Allow--
	if err := validate(value, binary, scan, verdict, verify, observation, "WRONG12345", value.Candidate.IdentitySHA256); err == nil {
		t.Fatal("mismatched observed signing identity passed")
	}
}

func privateFile(t *testing.T, root, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func repeatHex(pair string, count int) string {
	data := make([]byte, count)
	digest := sha256.Sum256([]byte(pair))
	for index := range data {
		data[index] = digest[index%len(digest)]
	}
	return hex.EncodeToString(data)
}

func twoDigits(value int) string {
	return string([]byte{'0' + byte(value/10), '0' + byte(value%10)})
}
