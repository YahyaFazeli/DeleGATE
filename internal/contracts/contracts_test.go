package contracts_test

import (
	"strings"
	"testing"

	"delegate/internal/contracts"
)

func validTaskJSON() string {
	return `{
  "schema_version": "delegate.task_spec.v1",
  "task_id": "tsk_001",
  "client_request_id": "req-syn-valid-001",
  "repo_root_id": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "base_rev": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
  "objective": "Fix edge case cleanly",
  "strategy": "single",
  "requested_tier": "T1_WORKSPACE_WRITE",
  "stages": [
    {
      "stage_id": "stg_impl",
      "stage_kind": "implement",
      "depends_on": [],
      "instructions": "Edit pkg/x.go",
      "acceptance_checks": [{"id":"test","command":"go test ./...","timeout_sec":60}]
    }
  ]
}`
}

func TestStrictTaskSpecDecodingAndSecurityGuards(t *testing.T) {
	spec, err := contracts.DecodeStrictTaskSpec(strings.NewReader(validTaskJSON()))
	if err != nil {
		t.Fatalf("expected valid TaskSpec, got err: %v", err)
	}
	if spec.HermeticExtensions == nil || !*spec.HermeticExtensions {
		t.Fatalf("expected default hermetic_extensions=true")
	}
	if spec.SpawningAllowed == nil || *spec.SpawningAllowed {
		t.Fatalf("expected default spawning_allowed=false")
	}

	// Reject unknown fields (additionalProperties: false).
	withExtra := strings.Replace(validTaskJSON(), `"strategy": "single",`, `"strategy": "single", "evil_extra": true,`, 1)
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(withExtra)); err == nil {
		t.Fatalf("expected unknown field rejection")
	}

	// Reject case-variant keys (smuggling defense).
	caseSmuggle := strings.Replace(validTaskJSON(), `"strategy"`, `"Strategy"`, 1)
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(caseSmuggle)); err == nil {
		t.Fatalf("expected non-canonical case key rejection")
	}

	// Reject trailing JSON objects.
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(validTaskJSON() + ` {"extra":1}`)); err == nil {
		t.Fatalf("expected trailing JSON rejection")
	}

	// Reject nested non-canonical case keys and duplicate keys.
	nestedCase := strings.Replace(validTaskJSON(), `"max_wall_sec"`, `"Max_Wall_Sec"`, 1)
	_ = nestedCase
	nestedDup := strings.Replace(validTaskJSON(), `"depends_on": []`, `"depends_on": [], "stage_id": "dup"`, 1)
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(nestedDup)); err == nil {
		t.Fatalf("expected nested duplicate key rejection")
	}
	nestedUpper := strings.Replace(validTaskJSON(), `"stage_kind"`, `"Stage_Kind"`, 1)
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(nestedUpper)); err == nil {
		t.Fatalf("expected nested non-canonical case key rejection")
	}

	// Verify MatchGlob enforces true path-segment matching without substring false positives.
	if !contracts.MatchGlob("**/.env*", "config/.env") {
		t.Fatalf("expected **/.env* to match config/.env")
	}
	if contracts.MatchGlob("src/**/test.go", "src/evil_test.go") {
		t.Fatalf("src/**/test.go must NOT match src/evil_test.go")
	}

	// Reject llm_session attempting to disable hermetic_extensions.
	llmBad := strings.Replace(validTaskJSON(), `"strategy": "single",`, `"submitted_by": "llm_session", "hermetic_extensions": false, "strategy": "single",`, 1)
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(llmBad)); err == nil {
		t.Fatalf("expected E_POLICY_WIDENING_DENIED for llm_session disabling hermetic_extensions")
	}
}

func TestTaskSpecCycleAndOverlappingSplitGlobs(t *testing.T) {
	cyclic := `{
  "schema_version": "delegate.task_spec.v1",
  "client_request_id": "req-syn-cycle-001",
  "repo_root_id": "repo1",
  "base_rev": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
  "objective": "Cycle check",
  "strategy": "single",
  "requested_tier": "T0_READ_ONLY",
  "stages": [
    {"stage_id":"a","stage_kind":"plan","depends_on":["b"],"instructions":"A","acceptance_checks":[]},
    {"stage_id":"b","stage_kind":"plan","depends_on":["a"],"instructions":"B","acceptance_checks":[]}
  ]
}`
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(cyclic)); err == nil {
		t.Fatalf("expected cycle error")
	}

	overlap := `{
  "schema_version": "delegate.task_spec.v1",
  "client_request_id": "req-syn-split-001",
  "repo_root_id": "repo1",
  "base_rev": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
  "objective": "Split overlap",
  "strategy": "split",
  "requested_tier": "T1_WORKSPACE_WRITE",
  "stages": [
    {
      "stage_id":"impl",
      "stage_kind":"implement",
      "depends_on":[],
      "instructions":"split",
      "acceptance_checks":[{"id":"t","command":"true","timeout_sec":10}],
      "subtasks":[
        {"subtask_id":"s1","allowed_write_globs":["pkg/store/*.go"],"read_globs":[]},
        {"subtask_id":"s2","allowed_write_globs":["pkg/**"],"read_globs":[]}
      ]
    }
  ]
}`
	if _, err := contracts.DecodeStrictTaskSpec(strings.NewReader(overlap)); err == nil {
		t.Fatalf("expected E_OVERLAPPING_SPLIT_SCOPE")
	}
}

func TestEpistemicAndFingerprintAndTombstoneContracts(t *testing.T) {
	// UsageSnapshot preserves "unknown" vs 0.
	u := contracts.UsageSnapshot{
		InputTokens:  contracts.KnownInt(100),
		OutputTokens: contracts.UnknownInt(),
		CachedTokens: contracts.UnknownInt(),
		USDAmount:    contracts.UnknownFloat(),
		Source:       "reported",
	}
	b, err := u.USDAmount.MarshalJSON()
	if err != nil || string(b) != `"unknown"` {
		t.Fatalf("expected \"unknown\", got %s (%v)", string(b), err)
	}

	// ConfigurationFingerprint deterministic 14-field ID and unknown preservation.
	fp1 := contracts.ConfigurationFingerprint{AgentID: "codex", RuntimeID: contracts.RuntimeDirectSubprocess, SandboxProvider: contracts.SandboxBwrapOffline}
	fp2 := fp1
	id1 := fp1.ComputeID()
	id2 := fp2.ComputeID()
	if id1 != id2 || !strings.HasPrefix(id1, "sha256:") || fp1.ResolvedModel != "unknown" {
		t.Fatalf("unexpected fingerprint: id1=%s id2=%s resolved=%s", id1, id2, fp1.ResolvedModel)
	}

	// AuditTombstone strict non-disclosure schema.
	badTombstone := `{"schema_version":"delegate.audit_tombstone.v1","tombstone_id":"t1","removed_record_id":"r1","category":"secret-purge","purged_at_utc":"2026-12-09T00:00:00Z","actor":"user_cli","policy_ref":"policy.q15.v1","secret_hash":"abc"}`
	if _, err := contracts.DecodeStrictAuditTombstone(strings.NewReader(badTombstone)); err == nil {
		t.Fatalf("expected extra field secret_hash to be rejected")
	}

	// Terminal outcome invariant: exit 0 with denials > 0 cannot succeed.
	zero := 0
	out := contracts.WorkerTerminalOutcome{
		SchemaVersion: contracts.SchemaWorkerTerminalOutcome,
		WorkerID:      "w1",
		AttemptID:     "a1",
		Status:        contracts.StatusSucceeded,
		RawExitCode:   &zero,
		DenialCount:   1,
	}
	if err := out.Validate(); err == nil {
		t.Fatalf("expected WorkerTerminalOutcome.Validate to forbid succeeded with denials > 0")
	}
}
