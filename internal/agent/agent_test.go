package agent_test

import (
	"slices"
	"testing"

	"delegate/internal/agent"
	"delegate/internal/contracts"
)

func TestHermeticCommandSpecsAndParsing(t *testing.T) {
	ctx := contracts.ImmutableExecutionContext{
		WorkerID:           "w1",
		ExecutionMode:      contracts.ModeHeadless,
		Tier:               contracts.TierT1WorkspaceWrite,
		RequestedModel:     "gpt-syn",
		RequestedEffort:    "medium",
		WorkerHomeDir:      "/run/w1/home",
		WorkerTmpDir:       "/run/w1/tmp",
		WorkerCacheDir:     "/run/w1/cache",
		HermeticExtensions: true,
	}
	prompt := contracts.WorkerPromptPayload{ProtocolHeader: "[PROTOCOL]", TaskInstructions: "Do task"}

	// Codex hermetic flags & omitted model rule (EV-05).
	cx := agent.NewCodexAdapter()
	invCx, err := cx.BuildInvocation(ctx, prompt, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(invCx.Argv, "--ignore-rules") || !slices.Contains(invCx.Argv, "--ignore-user-config") || invCx.EnvOverrides["CODEX_HOME"] != "/run/w1/home" {
		t.Fatalf("codex hermetic flags missing: %+v", invCx)
	}
	parsedCx := cx.ParseOutcome(0, []byte(`{"type":"thread.started","thread_id":"thr_1","model":"ignored-alias"}`+"\n"), nil)
	if !parsedCx.ParsedOK || parsedCx.ObservedResolvedModel != "unknown" || parsedCx.ObservedSessionID != "thr_1" {
		t.Fatalf("unexpected codex parse outcome: %+v", parsedCx)
	}

	// Claude hermetic flags (--bare --strict-mcp-config) & explicit resume ID (EV-06).
	cl := agent.NewClaudeAdapter()
	invCl, err := cl.BuildInvocation(ctx, prompt, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(invCl.Argv, "--bare") || !slices.Contains(invCl.Argv, "--strict-mcp-config") || invCl.EnvOverrides["CLAUDE_CONFIG_DIR"] != "/run/w1/home" {
		t.Fatalf("claude hermetic flags missing: %+v", invCl)
	}

	// Antigravity exit-0 soft denial detection (EV-07).
	agy := agent.NewAgyAdapter()
	parsedAgy := agy.ParseOutcome(0, []byte(`{"session_id":"c1","denied_actions":[{"tool":"bash","reason":"denied","raw_code":"TOOL_DENIED"}]}`+"\n"), nil)
	if !parsedAgy.ParsedOK || len(parsedAgy.DenialsDetected) != 1 {
		t.Fatalf("expected denial extracted from exit-0 agy JSONL: %+v", parsedAgy)
	}

	// Rate limit HTTP 429 signature + malformed JSON failure.
	parsed429 := agent.NewMockAdapter().ParseOutcome(1, []byte(`{"type":"rate_limit","message":"HTTP 429"}`+"\n"), nil)
	if !parsed429.RateLimitDetected {
		t.Fatalf("expected rate limit detection")
	}
	parsedBad := agent.NewMockAdapter().ParseOutcome(0, []byte("not-json"), nil)
	if parsedBad.ParsedOK {
		t.Fatalf("expected malformed JSON ParsedOK=false")
	}

	// Copilot & OpenCode adapters build hermetic invocations without leaking config dirs.
	cop, err := agent.Resolve("copilot")
	if err != nil {
		t.Fatal(err)
	}
	invCop, err := cop.BuildInvocation(ctx, prompt, "")
	if err != nil || !slices.Contains(invCop.Argv, "--disable-builtin-mcps") || !slices.Contains(invCop.Argv, "--no-custom-instructions") || invCop.EnvOverrides["HOME"] != "/run/w1/home" {
		t.Fatalf("unexpected copilot invocation: err=%v inv=%+v", err, invCop)
	}

	oc, err := agent.Resolve("opencode")
	if err != nil {
		t.Fatal(err)
	}
	invOC, err := oc.BuildInvocation(ctx, prompt, "")
	if err != nil || !slices.Contains(invOC.Argv, "--standalone") || invOC.EnvOverrides["XDG_CONFIG_HOME"] != "/run/w1/home" {
		t.Fatalf("unexpected opencode invocation: err=%v inv=%+v", err, invOC)
	}

	// Nested subagent_spawn extraction from worker stream.
	parsedSpawn := agent.NewMockAdapter().ParseOutcome(0, []byte(`{"type":"subagent_spawn","child_id":"ch_1","agent_id":"mock","role":"helper","pid":4242}`+"\n"), nil)
	if !parsedSpawn.ParsedOK || len(parsedSpawn.SpawnedChildren) != 1 || parsedSpawn.SpawnedChildren[0].ChildID != "ch_1" {
		t.Fatalf("expected parsed subagent_spawn attribution, got %+v", parsedSpawn)
	}

	// Stage 1 adapter regression checks:
	// 1. Codex explicit resume + cached_input_tokens parsing.
	sessID := "thr_resume_99"
	resumeCtx := ctx
	resumeCtx.ExplicitResumeSessionID = &sessID
	invCxResume, err := cx.BuildInvocation(resumeCtx, prompt, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(invCxResume.Argv, "resume") || slices.Contains(invCxResume.Argv, "--ephemeral") || slices.Contains(invCxResume.Argv, "--sandbox") || !slices.Contains(invCxResume.Argv, sessID) {
		t.Fatalf("unexpected codex resume invocation: %+v", invCxResume.Argv)
	}
	parsedCxUsage := cx.ParseOutcome(0, []byte(`{"type":"turn.completed","usage":{"input_tokens":10,"cached_input_tokens":4,"output_tokens":7}}`+"\n"), nil)
	if !parsedCxUsage.ParsedOK || !parsedCxUsage.Usage.CachedTokens.Known || parsedCxUsage.Usage.CachedTokens.Value != 4 {
		t.Fatalf("expected codex cached_input_tokens parsed, got %+v", parsedCxUsage.Usage)
	}

	// 2. Copilot COPILOT_HOME isolation + nested data.selectedModel parsing.
	if invCop.EnvOverrides["COPILOT_HOME"] != "/run/w1/home" || invCop.EnvOverrides["COPILOT_CACHE_HOME"] != "/run/w1/cache" {
		t.Fatalf("expected COPILOT_HOME/COPILOT_CACHE_HOME overrides, got %+v", invCop.EnvOverrides)
	}
	parsedCop := cop.ParseOutcome(0, []byte(`{"type":"session.start","data":{"selectedModel":"gpt-synthetic-cop"}}`+"\n"), nil)
	if !parsedCop.ParsedOK || parsedCop.ObservedResolvedModel != "gpt-synthetic-cop" {
		t.Fatalf("expected copilot data.selectedModel parsed, got %+v", parsedCop)
	}

	// 3. OpenCode -m model flag + sessionID + part.tokens/part.cost parsing.
	if !slices.Contains(invOC.Argv, "-m") || !slices.Contains(invOC.Argv, "gpt-syn") {
		t.Fatalf("expected opencode -m requested model flag, got %+v", invOC.Argv)
	}
	parsedOC := oc.ParseOutcome(0, []byte(`{"type":"step_finish","sessionID":"ses_oc_1","part":{"sessionID":"ses_oc_1","cost":0.002,"tokens":{"input":12,"output":5,"cache":{"read":3}}}}`+"\n"), nil)
	if !parsedOC.ParsedOK || parsedOC.ObservedSessionID != "ses_oc_1" || !parsedOC.Usage.InputTokens.Known || parsedOC.Usage.InputTokens.Value != 12 || parsedOC.Usage.CachedTokens.Value != 3 || !parsedOC.Usage.USDAmount.Known {
		t.Fatalf("expected opencode sessionID and part.tokens/cost parsed, got %+v", parsedOC)
	}
}
