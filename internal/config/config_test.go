package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"delegate/internal/config"
	"delegate/internal/contracts"
)

func TestDefaultAndFailClosedValidation(t *testing.T) {
	cfg := config.Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config must validate cleanly: %v", err)
	}
	if cfg.DefaultTier != contracts.TierT0ReadOnly {
		t.Fatalf("expected restrictive default tier T0_READ_ONLY, got %s", cfg.DefaultTier)
	}

	// Refuse fail_closed = false.
	bad := cfg
	f := false
	bad.Isolation.FailClosed = &f
	if err := bad.Validate(); err == nil {
		t.Fatalf("expected fail_closed=false rejection")
	}

	// Refuse credential env var in allowlist.
	bad2 := cfg
	bad2.EnvAllowlist = append(bad2.EnvAllowlist, "OPENAI_API_KEY")
	if err := bad2.Validate(); err == nil {
		t.Fatalf("expected credential env var rejection in env_allowlist")
	}

	// Refuse none_supervised as unattended default.
	bad3 := cfg
	bad3.Isolation.Provider = contracts.SandboxNoneSupervised
	if err := bad3.Validate(); err == nil {
		t.Fatalf("expected none_supervised rejection")
	}
}

func TestRepoNarrowingAndLoadFile(t *testing.T) {
	cfg := config.Default()
	// Valid narrowing reduces tier and timeout.
	if err := cfg.MergeRepoNarrowing([]byte(`{"max_tier":"T0_READ_ONLY","max_wall_timeout_sec":120}`)); err != nil {
		t.Fatalf("valid narrowing failed: %v", err)
	}
	if cfg.MaxAllowedTier != contracts.TierT0ReadOnly || cfg.Timeouts.WallTimeoutSec != 120 {
		t.Fatalf("expected narrowed values, got tier=%s wall=%d", cfg.MaxAllowedTier, cfg.Timeouts.WallTimeoutSec)
	}

	// Widening tier from T0_READ_ONLY back to T1 must be rejected.
	if err := cfg.MergeRepoNarrowing([]byte(`{"max_tier":"T1_WORKSPACE_WRITE"}`)); err == nil {
		t.Fatalf("expected widening rejection")
	}
	// Unknown / smuggling key rejected.
	if err := cfg.MergeRepoNarrowing([]byte(`{"fail_closed":false}`)); err == nil {
		t.Fatalf("expected unknown/widening field rejection")
	}

	tmp := filepath.Join(t.TempDir(), "cfg.json")
	if err := os.WriteFile(tmp, []byte(`{"schema_version":"delegate.config.v1","default_tier":"T0_READ_ONLY","timeouts":{"idle_timeout_sec":30,"wall_timeout_sec":60,"grace_kill_sec":2}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.LoadFile(tmp)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	if loaded.Timeouts.WallTimeoutSec != 60 {
		t.Fatalf("expected wall timeout 60, got %d", loaded.Timeouts.WallTimeoutSec)
	}
}
