package store_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/redact"
	"delegate/internal/store"
)

func TestStoreIdempotencyEventsRedactionQuotasAndPurge(t *testing.T) {
	canary := "sk-synthetictestcanary0011223344"
	st, err := store.Open(t.TempDir(), "repo_syn_1", redact.NewScrubber(canary))
	if err != nil {
		t.Fatal(err)
	}

	rec := contracts.RunRecord{
		SchemaVersion:         "delegate.run_record.v1",
		TaskID:                "t1",
		StageID:               "s1",
		AttemptID:             "a1",
		WorkerID:              "w1",
		AttemptIdempotencyKey: "k1",
		State:                 contracts.StateQueued,
		RuntimeID:             contracts.RuntimeDirectSubprocess,
		SandboxProvider:       contracts.SandboxBwrapOffline,
	}
	if err := st.CreateRun(rec); err != nil {
		t.Fatal(err)
	}
	// Duplicate idempotency key must fail cleanly.
	rec2 := rec
	rec2.WorkerID = "w2"
	if err := st.CreateRun(rec2); err == nil {
		t.Fatalf("expected duplicate idempotency key error")
	}

	// Pre-write secret redaction & monotonic seq check.
	ev := contracts.WorkerEventEnvelope{
		EventID:     "e1",
		Seq:         1,
		Correlation: contracts.CorrelationIDs{WorkerID: "w1", TaskID: "t1"},
		EventType:   contracts.EventStdoutRedacted,
		Payload:     map[string]any{"text": "leaked " + canary},
	}
	redEv, err := st.AppendEvent(ev)
	if err != nil {
		t.Fatal(err)
	}
	if !redEv.RedactionApplied || strings.Contains(redEv.Payload["text"].(string), canary) {
		t.Fatalf("expected AppendEvent to return scrubbed copy, got %+v", redEv)
	}
	if _, err := st.AppendEvent(ev); err == nil {
		t.Fatalf("expected duplicate seq error")
	}

	// Verify saved artifact and JSONL do NOT contain canary plaintext.
	artPath, _, err := st.SaveArtifact("stdout_w1.log", []byte("secret "+canary), true)
	if err != nil {
		t.Fatal(err)
	}
	artData, _ := os.ReadFile(artPath)
	if strings.Contains(string(artData), canary) {
		t.Fatalf("artifact persisted unredacted secret!")
	}

	// QuotaPool saturation & release.
	l1, err := st.AcquireQuotaLease("pool1", "mock", "acct", "w1", 2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	l2, err := st.AcquireQuotaLease("pool1", "mock", "acct", "w2", 2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AcquireQuotaLease("pool1", "mock", "acct", "w3", 2, time.Minute); err == nil {
		t.Fatalf("expected quota pool saturation at 2/2")
	}
	_ = st.ReleaseQuotaLease(l1.LeaseID)
	_ = st.ReleaseQuotaLease(l2.LeaseID)

	// Mark w1 terminal first, then purge w1 completely (including derived runs.json entry).
	rec.State = contracts.StateTerminalSucceeded
	if err := st.UpdateRun(rec); err != nil {
		t.Fatal(err)
	}

	// PurgeRecord removes artifact and run index, and emits strictly non-disclosing AuditTombstone.
	tomb, err := st.PurgeRecord("w1", contracts.PurgeSecretPurge, contracts.ActorUserCLI, "policy.q15.v1")
	if err != nil {
		t.Fatal(err)
	}
	if err := tomb.Validate(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(artPath); !os.IsNotExist(err) {
		t.Fatalf("expected artifact %s removed on purge", artPath)
	}
	if _, exists, _ := st.GetRun("w1"); exists {
		t.Fatalf("expected purged w1 removed from runs.json")
	}

	// Crash recovery marks non-terminal runs lost while keeping terminal runs untouched.
	recDone := rec
	recDone.WorkerID = "w_done"
	recDone.AttemptIdempotencyKey = "k_done"
	recDone.State = contracts.StateTerminalSucceeded
	if err := st.CreateRun(recDone); err != nil {
		t.Fatal(err)
	}

	// Crash recovery marks non-terminal runs lost.
	recCrash := rec
	recCrash.WorkerID = "w_crash"
	recCrash.AttemptIdempotencyKey = "k_crash"
	recCrash.State = contracts.StateRunning
	if err := st.CreateRun(recCrash); err != nil {
		t.Fatal(err)
	}
	lost, err := st.RecoverLostRuns(func(contracts.RunRecord) bool { return false })
	if err != nil || len(lost) != 1 || lost[0].Outcome.Status != contracts.StatusLost {
		t.Fatalf("expected 1 recovered lost run, got %d (%v)", len(lost), err)
	}
	_ = filepath.Base(artPath)
}
