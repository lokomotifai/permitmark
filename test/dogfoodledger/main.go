// Command dogfoodledger validates the sanitized aggregate WP-12 ledger. It
// deliberately accepts no task, project, command, output, or managed-value
// fields.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const schemaVersion = 1

const evidenceTimestampLayout = "2006-01-02T15:04:05.000000000Z"

type ledger struct {
	SchemaVersion int       `json:"schema_version"`
	Kind          string    `json:"kind"`
	Candidate     candidate `json:"candidate"`
	Interval      interval  `json:"interval"`
	Days          []day     `json:"days"`
	Final         final     `json:"final"`
}

type candidate struct {
	Commit         string `json:"commit"`
	BinarySHA256   string `json:"binary_sha256"`
	TeamID         string `json:"team_id"`
	IdentitySHA256 string `json:"identity_sha256"`
}

type interval struct {
	StartedUTC string `json:"started_utc"`
	EndedUTC   string `json:"ended_utc"`
	Status     string `json:"status"`
}

type counts struct {
	Allow int `json:"allow"`
	Ask   int `json:"ask"`
	Deny  int `json:"deny"`
}

type day struct {
	Date                   string `json:"date"`
	BinarySHA256           string `json:"binary_sha256"`
	StartVerify            bool   `json:"start_verify"`
	EndVerify              bool   `json:"end_verify"`
	Decisions              counts `json:"decisions"`
	BrokerRestarts         int    `json:"broker_restarts"`
	KeychainLockRecoveries int    `json:"keychain_lock_recoveries"`
	HookContractChecks     int    `json:"hook_contract_checks"`
	ResetTrigger           bool   `json:"reset_trigger"`
	IncidentCount          int    `json:"incident_count"`
}

type final struct {
	VerifyPass               bool   `json:"verify_pass"`
	AnchorMatch              bool   `json:"anchor_match"`
	FinalSequence            uint64 `json:"final_sequence"`
	ChainHead                string `json:"chain_head"`
	PermitMarkArtifactScan   bool   `json:"permitmark_artifact_scan_zero"`
	SecretScanLogSHA256      string `json:"secret_scan_log_sha256"`
	WP11CandidateVerdictPass bool   `json:"wp11_candidate_verdict_pass"`
}

type verification struct {
	SchemaVersion  uint64 `json:"schema_version"`
	ChainID        string `json:"chain_id"`
	RecordsChecked uint64 `json:"records_checked"`
	FinalSequence  uint64 `json:"final_sequence"`
	ChainHead      string `json:"chain_head"`
	AnchorMatch    bool   `json:"anchor_match"`
}

type evidenceRecordObservation struct {
	Sequence  uint64 `json:"sequence"`
	Timestamp string `json:"timestamp"`
	Decision  string `json:"decision"`
}

type evidenceObservation struct {
	SchemaVersion  int                         `json:"schema_version"`
	ChainID        string                      `json:"chain_id"`
	RecordsChecked uint64                      `json:"records_checked"`
	FinalSequence  uint64                      `json:"final_sequence"`
	ChainHead      string                      `json:"chain_head"`
	AnchorMatch    bool                        `json:"anchor_match"`
	Records        []evidenceRecordObservation `json:"records"`
}

func main() {
	var ledgerPath, binaryPath, scanLogPath, wp11VerdictPath, finalVerifyPath, evidenceObservationPath, observedTeamID, observedIdentitySHA256 string
	flag.StringVar(&ledgerPath, "ledger", "", "private sanitized ledger JSON")
	flag.StringVar(&binaryPath, "candidate-binary", "", "unchanged signed dogfood binary")
	flag.StringVar(&scanLogPath, "secret-scan-log", "", "final native managed-value scan log")
	flag.StringVar(&wp11VerdictPath, "wp11-verdict", "", "independent verdict for this exact signed candidate")
	flag.StringVar(&finalVerifyPath, "final-verify-json", "", "fresh verify --json output from the signed candidate")
	flag.StringVar(&evidenceObservationPath, "evidence-observation-json", "", "fresh sanitized read-only evidence observation")
	flag.StringVar(&observedTeamID, "observed-team-id", "", "TeamIdentifier read from the candidate signature")
	flag.StringVar(&observedIdentitySHA256, "observed-identity-sha256", "", "SHA-256 of the embedded leaf signing certificate")
	flag.Parse()
	if flag.NArg() != 0 || ledgerPath == "" || binaryPath == "" || scanLogPath == "" || wp11VerdictPath == "" || finalVerifyPath == "" || evidenceObservationPath == "" || observedTeamID == "" || observedIdentitySHA256 == "" {
		fatal(errors.New("dogfoodledger: all file and signing-observation arguments are required"))
	}
	for _, path := range []string{ledgerPath, scanLogPath, wp11VerdictPath, finalVerifyPath, evidenceObservationPath} {
		if err := requirePrivateRegular(path); err != nil {
			fatal(err)
		}
	}
	if err := requireCandidateBinary(binaryPath); err != nil {
		fatal(err)
	}
	raw, err := readBounded(ledgerPath, 1<<20)
	if err != nil {
		fatal(err)
	}
	if containsForbiddenLedgerText(raw) {
		fatal(errors.New("dogfoodledger: private-content key or host path found in sanitized ledger"))
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	var value ledger
	if err := decoder.Decode(&value); err != nil {
		fatal(err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		fatal(errors.New("dogfoodledger: trailing JSON"))
	}
	if err := validate(value, binaryPath, scanLogPath, wp11VerdictPath, finalVerifyPath, evidenceObservationPath, observedTeamID, observedIdentitySHA256); err != nil {
		fatal(err)
	}
	started, _ := time.Parse(time.RFC3339, value.Interval.StartedUTC)
	ended, _ := time.Parse(time.RFC3339, value.Interval.EndedUTC)
	allow, ask, deny, restarts, recoveries, hookChecks := aggregate(value.Days)
	fmt.Printf("dogfood_ledger=PASS commit=%s binary_sha256=%s elapsed_hours=%d workdays=%d decisions=%d allow=%d ask=%d deny=%d broker_restarts=%d keychain_lock_recoveries=%d hook_contract_checks=%d final_sequence=%d chain_head=%s\n", value.Candidate.Commit, value.Candidate.BinarySHA256, int(ended.Sub(started).Hours()), len(value.Days), allow+ask+deny, allow, ask, deny, restarts, recoveries, hookChecks, value.Final.FinalSequence, value.Final.ChainHead)
}

func validate(value ledger, binaryPath, scanLogPath, wp11VerdictPath, finalVerifyPath, evidenceObservationPath, observedTeamID, observedIdentitySHA256 string) error {
	if value.SchemaVersion != schemaVersion || value.Kind != "permitmark-sanitized-dogfood-ledger-v1" {
		return errors.New("dogfoodledger: schema or kind mismatch")
	}
	if !validHex(value.Candidate.Commit, 40) || !validHex(value.Candidate.BinarySHA256, 64) || !validHex(value.Candidate.IdentitySHA256, 64) || !validTeamID(value.Candidate.TeamID) {
		return errors.New("dogfoodledger: candidate or stable signing identity invalid")
	}
	if observedTeamID != value.Candidate.TeamID || observedIdentitySHA256 != value.Candidate.IdentitySHA256 {
		return errors.New("dogfoodledger: observed signing identity does not match ledger")
	}
	binaryDigest, err := digestFile(binaryPath)
	if err != nil || binaryDigest != value.Candidate.BinarySHA256 {
		return errors.New("dogfoodledger: candidate binary digest mismatch")
	}
	started, startErr := time.Parse(time.RFC3339, value.Interval.StartedUTC)
	ended, endErr := time.Parse(time.RFC3339, value.Interval.EndedUTC)
	if startErr != nil || endErr != nil || !strings.HasSuffix(value.Interval.StartedUTC, "Z") || !strings.HasSuffix(value.Interval.EndedUTC, "Z") || value.Interval.Status != "completed" || !ended.After(started) || ended.Sub(started) < 336*time.Hour || ended.After(time.Now().UTC()) {
		return errors.New("dogfoodledger: uninterrupted interval shorter than 336 hours or incomplete")
	}
	if len(value.Days) < 10 {
		return errors.New("dogfoodledger: fewer than ten workdays")
	}
	dates := make([]string, 0, len(value.Days))
	for _, entry := range value.Days {
		dayTime, parseErr := time.Parse("2006-01-02", entry.Date)
		if parseErr != nil || dayTime.Before(midnight(started)) || dayTime.After(midnight(ended)) || entry.BinarySHA256 != value.Candidate.BinarySHA256 || !entry.StartVerify || !entry.EndVerify || entry.ResetTrigger || entry.IncidentCount < 0 || entry.Decisions.Allow < 0 || entry.Decisions.Ask < 0 || entry.Decisions.Deny < 0 || entry.BrokerRestarts < 0 || entry.KeychainLockRecoveries < 0 || entry.HookContractChecks < 0 {
			return errors.New("dogfoodledger: invalid daily observation")
		}
		dates = append(dates, entry.Date)
	}
	sort.Strings(dates)
	for index := 1; index < len(dates); index++ {
		if dates[index] == dates[index-1] {
			return errors.New("dogfoodledger: duplicate workday")
		}
	}
	allow, ask, deny, restarts, recoveries, hookChecks := aggregate(value.Days)
	if allow+ask+deny < 50 || allow == 0 || ask == 0 || deny == 0 || restarts == 0 || recoveries == 0 || hookChecks == 0 {
		return errors.New("dogfoodledger: usage/recovery minimum not met")
	}
	if !value.Final.VerifyPass || !value.Final.AnchorMatch || !value.Final.PermitMarkArtifactScan || !value.Final.WP11CandidateVerdictPass || value.Final.FinalSequence < uint64(allow+ask+deny) || !validHex(value.Final.ChainHead, 64) || !validHex(value.Final.SecretScanLogSHA256, 64) {
		return errors.New("dogfoodledger: final verification incomplete")
	}
	scanDigest, err := digestFile(scanLogPath)
	if err != nil || scanDigest != value.Final.SecretScanLogSHA256 {
		return errors.New("dogfoodledger: secret scan log digest mismatch")
	}
	scanLog, err := readBounded(scanLogPath, 1<<20)
	if err != nil || !bytesContainsLine(scanLog, "managed_value_scan=PASS") || !bytesContainsLine(scanLog, "leaks=0") {
		return errors.New("dogfoodledger: managed-value scan did not pass")
	}
	verdict, err := readBounded(wp11VerdictPath, 1<<20)
	if err != nil || !bytesContainsLine(verdict, "verdict=PASS") || !bytesContainsLine(verdict, "commit="+value.Candidate.Commit) || !bytesContainsLine(verdict, "candidate_binary_sha256="+value.Candidate.BinarySHA256) {
		return errors.New("dogfoodledger: independent verdict does not bind candidate")
	}
	verdictCompleted, err := time.Parse(time.RFC3339, lineValue(verdict, "completed_utc"))
	if err != nil || started.Before(verdictCompleted) {
		return errors.New("dogfoodledger: interval started before independent candidate verdict")
	}
	verifyRaw, err := readBounded(finalVerifyPath, 1<<20)
	if err != nil {
		return errors.New("dogfoodledger: final verification unavailable")
	}
	verifyDecoder := json.NewDecoder(strings.NewReader(string(verifyRaw)))
	verifyDecoder.DisallowUnknownFields()
	var observed verification
	if err := verifyDecoder.Decode(&observed); err != nil {
		return errors.New("dogfoodledger: final verification JSON invalid")
	}
	if err := verifyDecoder.Decode(&struct{}{}); err != io.EOF || observed.SchemaVersion != 1 || observed.ChainID == "" || observed.RecordsChecked != observed.FinalSequence || observed.FinalSequence != value.Final.FinalSequence || observed.ChainHead != value.Final.ChainHead || !observed.AnchorMatch {
		return errors.New("dogfoodledger: fresh final verification does not match ledger")
	}
	if err := validateEvidenceObservation(value, started, ended, evidenceObservationPath, observed); err != nil {
		return err
	}
	return nil
}

func validateEvidenceObservation(value ledger, started, ended time.Time, path string, verified verification) error {
	raw, err := readBounded(path, 8<<20)
	if err != nil {
		return errors.New("dogfoodledger: evidence observation unavailable")
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	var observed evidenceObservation
	if err := decoder.Decode(&observed); err != nil {
		return errors.New("dogfoodledger: evidence observation invalid")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF || observed.SchemaVersion != 1 || observed.ChainID != verified.ChainID || observed.RecordsChecked != verified.RecordsChecked || observed.FinalSequence != verified.FinalSequence || observed.ChainHead != verified.ChainHead || observed.AnchorMatch != verified.AnchorMatch || uint64(len(observed.Records)) != observed.FinalSequence {
		return errors.New("dogfoodledger: evidence observation does not match verification")
	}
	ledgerDays := make(map[string]counts, len(value.Days))
	for _, entry := range value.Days {
		if entry.Decisions.Allow+entry.Decisions.Ask+entry.Decisions.Deny == 0 {
			return errors.New("dogfoodledger: workday has no governed decision")
		}
		ledgerDays[entry.Date] = entry.Decisions
	}
	observedDays := make(map[string]counts, len(value.Days))
	for index, record := range observed.Records {
		if record.Sequence != uint64(index+1) {
			return errors.New("dogfoodledger: evidence observation sequence mismatch")
		}
		timestamp, err := time.Parse(evidenceTimestampLayout, record.Timestamp)
		if err != nil {
			return errors.New("dogfoodledger: evidence observation timestamp invalid")
		}
		if timestamp.After(ended) {
			return errors.New("dogfoodledger: evidence recorded after interval end")
		}
		if timestamp.Before(started) {
			continue
		}
		date := timestamp.Format("2006-01-02")
		current := observedDays[date]
		if _, recorded := ledgerDays[date]; !recorded {
			return errors.New("dogfoodledger: in-window evidence omitted from workday ledger")
		}
		switch record.Decision {
		case "allow":
			current.Allow++
		case "ask":
			current.Ask++
		case "deny":
			current.Deny++
		default:
			return errors.New("dogfoodledger: evidence observation decision invalid")
		}
		observedDays[date] = current
	}
	for date, expected := range ledgerDays {
		if observedDays[date] != expected {
			return errors.New("dogfoodledger: daily decision aggregate does not match evidence")
		}
	}
	return nil
}

func aggregate(days []day) (allow, ask, deny, restarts, recoveries, hookChecks int) {
	for _, entry := range days {
		allow += entry.Decisions.Allow
		ask += entry.Decisions.Ask
		deny += entry.Decisions.Deny
		restarts += entry.BrokerRestarts
		recoveries += entry.KeychainLockRecoveries
		hookChecks += entry.HookContractChecks
	}
	return
}

func containsForbiddenLedgerText(raw []byte) bool {
	text := strings.ToLower(string(raw))
	for _, forbidden := range []string{"\"project", "\"task", "\"command", "\"output", "\"prompt", "\"secret_name", "\"value", "\"policy_path", "/users/", "\\\\users\\"} {
		if strings.Contains(text, forbidden) {
			return true
		}
	}
	return false
}

func requirePrivateRegular(path string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("dogfoodledger: file must be private and regular: %s", path)
	}
	parent, err := os.Stat(filepath.Dir(path))
	if err != nil || !parent.IsDir() || parent.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("dogfoodledger: parent directory must be private: %s", filepath.Dir(path))
	}
	return nil
}

func requireCandidateBinary(path string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 || info.Mode().Perm()&0o100 == 0 {
		return fmt.Errorf("dogfoodledger: candidate must be a non-writable owner-executable regular file: %s", path)
	}
	return nil
}

func digestFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func validHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func validTeamID(value string) bool {
	if len(value) != 10 {
		return false
	}
	for _, character := range value {
		if (character < 'A' || character > 'Z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}

func midnight(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func bytesContainsLine(data []byte, wanted string) bool {
	for _, line := range strings.Split(string(data), "\n") {
		if line == wanted || strings.HasPrefix(line, wanted+" ") {
			return true
		}
	}
	return false
}

func lineValue(data []byte, key string) string {
	prefix := key + "="
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix)
		}
	}
	return ""
}

func readBounded(path string, maximum int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, maximum+1))
	if err != nil || int64(len(data)) > maximum {
		clear(data)
		return nil, errors.New("dogfoodledger: input exceeds size limit")
	}
	return data, nil
}

func fatal(err error) {
	_, _ = fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
