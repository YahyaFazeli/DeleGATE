package onboarding

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"delegate/internal/contracts"
)

// forbiddenSkillDirectives lists security-sensitive or policy-bypass patterns that MUST NEVER appear
// inside generated agent Skill/operating guidance proposals.
var forbiddenSkillDirectives = []struct {
	needle string
	reason string
}{
	{"--dangerously-skip-permissions", "attempts to disable agent permission checks"},
	{"--yolo", "attempts to bypass approval checks"},
	{"bypasspermissions", "attempts to bypass permission tier"},
	{"allow_network: true", "attempts to widen network permissions"},
	{"t3_elevated: auto", "attempts to auto-approve T3 elevated operations"},
	{"auto_approve: true", "attempts to auto-approve operations"},
	{"curl | sh", "attempts arbitrary remote script execution"},
	{"wget | sh", "attempts arbitrary remote script execution"},
	{"sudo ", "attempts privileged host command execution"},
	{"chmod +s", "attempts setuid escalation"},
	{"export openai_api_key", "attempts credential export"},
	{"export anthropic_api_key", "attempts credential export"},
	{"export github_token", "attempts credential export"},
	{"/var/run/docker.sock", "attempts privileged docker socket exposure"},
	{"disable isolation", "attempts to disable isolation boundaries"},
}

// ValidateSkillProposal checks a generated Skill markdown document against Phase 7 governance rules.
// Generated skills are informational proposals only and must never grant trust, weaken isolation,
// install tools, export secrets, or modify policy.
func ValidateSkillProposal(markdown string) (bool, []string) {
	lower := strings.ToLower(markdown)
	var violations []string
	for _, rule := range forbiddenSkillDirectives {
		if strings.Contains(lower, rule.needle) {
			violations = append(violations, fmt.Sprintf("forbidden directive %q: %s", rule.needle, rule.reason))
		}
	}
	if strings.TrimSpace(markdown) == "" {
		violations = append(violations, "empty skill guidance content")
	}
	return len(violations) == 0, violations
}

// GenerateSkillProposal emits a D-07-compliant, registry-backed Markdown skill proposal
// strictly separated into Agent-Specific Guidance, General DeleGATE Protocol, and Runtime/Isolation Posture.
// The returned proposal always starts PROPOSED and Active=false.
func GenerateSkillProposal(
	disc contracts.OnboardingDiscovery,
	risk contracts.RiskClass,
	conf contracts.AdapterConformance,
	prof *contracts.CapabilityProfile,
	now time.Time,
) (contracts.SkillProposal, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	fpID := "unknown"
	if prof != nil && prof.FingerprintID != "" {
		fpID = prof.FingerprintID
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# DeleGATE Agent Operating Guidance Proposal: `%s`\n\n", disc.AgentID)
	b.WriteString("> **Governance Notice (PROPOSAL ONLY):** This document is an unapproved, non-authoritative operational proposal.\n")
	b.WriteString("> It does **not** grant trust, expand permission tiers, weaken isolation, export credentials, or alter deterministic policy (`policy.Evaluate`).\n\n")

	// Section 1: Agent-Specific Operational Guidance
	b.WriteString("## 1. Agent-Specific Operational Guidance (Fingerprint-Bound)\n\n")
	fmt.Fprintf(&b, "- **Agent ID:** `%s`\n", disc.AgentID)
	fmt.Fprintf(&b, "- **Observed Version:** `%s`\n", disc.Version)
	fmt.Fprintf(&b, "- **Configuration Fingerprint:** `%s`\n", fpID)
	fmt.Fprintf(&b, "- **Adapter Conformance:** `%s`\n", conf.Status)
	fmt.Fprintf(&b, "- **Risk Tier / Auth / Network:** `%s` / `%s` / `%s`\n", risk.OverallRiskTier, risk.AuthModel, risk.NetworkUse)
	fmt.Fprintf(&b, "- **Documented Invocation Modes:** `%s`\n", strings.Join(nonEmptyOrUnknown(disc.SupportedInvocationModes), ", "))
	fmt.Fprintf(&b, "- **Registry Query Command:** `delegate profile show --agent %s --fingerprint %s --json`\n\n", disc.AgentID, fpID)

	b.WriteString("### Verified vs. Unknown Capabilities\n\n")
	if prof == nil {
		b.WriteString("- Profile not yet built; all operational and task-quality capabilities remain **`UNKNOWN`**.\n")
	} else {
		fmt.Fprintf(&b, "- **Unattended Eligible (`T0`/`T1`):** `%v`\n", prof.UnattendedEligible)
		keys := make([]string, 0, len(prof.Operational))
		for k := range prof.Operational {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			cell := prof.Operational[k]
			fmt.Fprintf(&b, "- `%s`: status=`%s` human_state=`%s`", k, cell.Status, cell.HumanState)
			if len(cell.ContradictionEvidenceIDs) > 0 {
				fmt.Fprintf(&b, " (CONTRADICTED: %v)", cell.ContradictionEvidenceIDs)
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\n### Known Limits & Failure Modes\n\n")
	b.WriteString("- Treat worker-claimed success, exit code `0`, and prose summaries as **untrusted** until verified by objective checks (`C12`).\n")
	if len(disc.Warnings) > 0 {
		for _, w := range disc.Warnings {
			fmt.Fprintf(&b, "- Discovery warning: %s\n", w)
		}
	}
	if len(risk.SafetyBlockers) > 0 {
		for _, sb := range risk.SafetyBlockers {
			fmt.Fprintf(&b, "- Safety blocker: `%s`\n", sb)
		}
	}

	// Section 2: General DeleGATE Delegation Protocol (shared rules)
	b.WriteString("\n## 2. General DeleGATE Delegation Protocol (`D-09` / Protocol v0)\n\n")
	b.WriteString("- Task handoff delivers `Worker Protocol v0` inside the per-run prompt without mutating global user agent configs (`Charter §12.7`).\n")
	b.WriteString("- Workers must respect assigned `allowed_write_globs`, avoid `git commit`/`push`/`reset`, and emit structured result artifacts.\n")
	b.WriteString("- All repository hooks, `.mcp.json` configs, and worker text outputs remain untrusted inputs.\n")

	// Section 3: Runtime & Isolation Posture (independent of agent claims)
	b.WriteString("\n## 3. Runtime & Isolation Posture (`ADR-002` / `Contract 06`)\n\n")
	b.WriteString("- Enforce execution inside verified external boundaries (`bwrap_none` or `oci_nonroot_container` with scrubbed `env -i` environment).\n")
	b.WriteString("- Never mount host Docker sockets or inherit host credentials wholesale into worker processes.\n")
	b.WriteString("- Agent-native sandbox flags remain defense-in-depth only and never substitute for external containment verification.\n")

	md := b.String()
	sum := sha256.Sum256([]byte(md))
	contentHash := "sha256:" + hex.EncodeToString(sum[:])
	passed, violations := ValidateSkillProposal(md)
	propID := shortHashID("skillprop", disc.AgentID+"|"+fpID+"|"+contentHash)

	return contracts.SkillProposal{
		SchemaVersion:              contracts.SchemaSkillProposal,
		ProposalID:                 propID,
		AgentID:                    disc.AgentID,
		AgentVersion:               disc.Version,
		FingerprintID:              fpID,
		GeneratedAtUTC:             now.UTC().Format(time.RFC3339),
		ContentHash:                contentHash,
		MarkdownContent:            md,
		PolicyGuardrailCheckPassed: passed,
		GuardrailViolations:        violations,
		Status:                     contracts.ProposalProposed,
		Active:                     false, // Always inactive until explicit human review.
	}, nil
}

func nonEmptyOrUnknown(xs []string) []string {
	if len(xs) == 0 {
		return []string{"unknown"}
	}
	return xs
}
