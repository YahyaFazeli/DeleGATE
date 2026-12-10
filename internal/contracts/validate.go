package contracts

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
)

var hex40Re = regexp.MustCompile(`^[0-9a-f]{40}$`)

// validateNoDuplicateKeysAndTrailing walks the JSON token stream recursively to reject
// duplicate keys at any object depth and any trailing tokens past the root object.
func validateNoDuplicateKeysAndTrailing(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var checkVal func() error
	checkVal = func() error {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		delim, ok := tok.(json.Delim)
		if !ok {
			return nil
		}
		switch delim {
		case '{':
			seen := make(map[string]struct{})
			for dec.More() {
				ktok, err := dec.Token()
				if err != nil {
					return err
				}
				k, ok := ktok.(string)
				if !ok {
					return fmt.Errorf("expected string key")
				}
				if _, dup := seen[k]; dup {
					return fmt.Errorf("duplicate JSON key %q", k)
				}
				seen[k] = struct{}{}
				if err := checkVal(); err != nil {
					return err
				}
			}
			endTok, err := dec.Token()
			if err != nil || endTok != json.Delim('}') {
				return fmt.Errorf("expected closing brace")
			}
		case '[':
			for dec.More() {
				if err := checkVal(); err != nil {
					return err
				}
			}
			endTok, err := dec.Token()
			if err != nil || endTok != json.Delim(']') {
				return fmt.Errorf("expected closing bracket")
			}
		}
		return nil
	}
	if err := checkVal(); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("trailing JSON tokens are forbidden")
	}
	return nil
}

// validateLowercaseKeysWalk rejects mixed-case struct keys anywhere inside data except under freeformMapPaths.
func validateCanonicalStructKeys(data []byte, exemptMapKeys map[string]bool) error {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var walk func(v any, parentKey string) error
	walk = func(v any, parentKey string) error {
		switch tv := v.(type) {
		case map[string]any:
			isMap := exemptMapKeys[parentKey]
			for k, val := range tv {
				if !isMap && strings.ToLower(k) != k {
					return fmt.Errorf("non-canonical key casing %q under %q", k, parentKey)
				}
				if err := walk(val, k); err != nil {
					return err
				}
			}
		case []any:
			for _, item := range tv {
				if err := walk(item, parentKey); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(raw, "root")
}

// DecodeStrictJSON enforces exact canonical keys across all nesting levels (blocking case-insensitive Go field matching),
// rejects duplicate keys anywhere in the payload, enforces additionalProperties=false, and rejects trailing tokens.
func DecodeStrictJSON[T any](r io.Reader, allowedKeys []string, exemptMapKeys ...string) (*T, error) {
	data, err := io.ReadAll(io.LimitReader(r, 4<<20+1))
	if err != nil {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, "failed reading JSON input", CorrelationIDs{})
	}
	if len(data) > 4<<20 {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, "JSON payload exceeds 4 MiB limit", CorrelationIDs{})
	}
	if err := validateNoDuplicateKeysAndTrailing(data); err != nil {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, err.Error(), CorrelationIDs{})
	}
	exempt := make(map[string]bool, len(exemptMapKeys))
	for _, k := range exemptMapKeys {
		exempt[k] = true
	}
	if err := validateCanonicalStructKeys(data, exempt); err != nil {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, err.Error(), CorrelationIDs{})
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("invalid JSON object: %v", err), CorrelationIDs{})
	}
	if len(allowedKeys) > 0 {
		allowed := make(map[string]struct{}, len(allowedKeys))
		for _, k := range allowedKeys {
			allowed[k] = struct{}{}
		}
		for k := range raw {
			if _, ok := allowed[k]; !ok {
				return nil, NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("unknown or non-canonical JSON key %q", k), CorrelationIDs{})
			}
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var dst T
	if err := dec.Decode(&dst); err != nil {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("JSON decode failed: %v", err), CorrelationIDs{})
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, NewContractError(ErrCodeInvalidInput, "validation", false, "trailing JSON tokens are forbidden", CorrelationIDs{})
	}
	return &dst, nil
}

var taskSpecAllowedKeys = []string{
	"schema_version", "task_id", "client_request_id", "submitted_by",
	"repo_root_id", "base_rev", "objective", "strategy", "requested_tier",
	"stages", "pins", "budget", "network_allowlist", "hermetic_extensions",
	"spawning_allowed",
}

// DecodeStrictTaskSpec parses and validates a strict TaskSpec v1 document.
func DecodeStrictTaskSpec(r io.Reader) (*TaskSpec, error) {
	spec, err := DecodeStrictJSON[TaskSpec](r, taskSpecAllowedKeys)
	if err != nil {
		return nil, err
	}
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	return spec, nil
}

var auditTombstoneAllowedKeys = []string{
	"schema_version", "tombstone_id", "removed_record_id", "category",
	"purged_at_utc", "actor", "policy_ref",
}

// DecodeStrictAuditTombstone enforces Contract 09's exact 7-key non-disclosure schema.
func DecodeStrictAuditTombstone(r io.Reader) (*AuditTombstone, error) {
	t, err := DecodeStrictJSON[AuditTombstone](r, auditTombstoneAllowedKeys)
	if err != nil {
		return nil, err
	}
	if err := t.Validate(); err != nil {
		return nil, err
	}
	return t, nil
}

// ApplyDefaults populates omitted optional TaskSpec fields using restrictive safe defaults.
func (t *TaskSpec) ApplyDefaults() {
	if t.SubmittedBy == "" {
		t.SubmittedBy = SubmitterHuman
	}
	if t.HermeticExtensions == nil {
		v := true
		t.HermeticExtensions = &v
	}
	if t.SpawningAllowed == nil {
		v := false
		t.SpawningAllowed = &v
	}
	if t.Budget == nil {
		t.Budget = &BudgetSpec{MaxWallSec: 900, MaxWorkers: 4, MaxUSD: nil}
	} else {
		if t.Budget.MaxWallSec == 0 {
			t.Budget.MaxWallSec = 900
		}
		if t.Budget.MaxWorkers == 0 {
			t.Budget.MaxWorkers = 4
		}
	}
}

// Validate checks Contract 01 schema, cycle safety, split glob disjointness, and llm_session anti-widening.
func (t *TaskSpec) Validate() error {
	if t == nil {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "TaskSpec is nil", CorrelationIDs{})
	}
	if t.SchemaVersion != SchemaTaskSpec {
		return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("schema_version must be %q", SchemaTaskSpec), CorrelationIDs{TaskID: t.TaskID})
	}
	if len(t.ClientRequestID) < 8 {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "client_request_id must be >= 8 chars", CorrelationIDs{TaskID: t.TaskID})
	}
	if !hex40Re.MatchString(t.BaseRev) {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "base_rev must be lowercase 40-hex commit SHA", CorrelationIDs{TaskID: t.TaskID})
	}
	if len(t.Objective) == 0 || len(t.Objective) > 16384 {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "objective length must be 1..16384", CorrelationIDs{TaskID: t.TaskID})
	}
	if TierRank(t.RequestedTier) < 0 {
		return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("invalid requested_tier %q", t.RequestedTier), CorrelationIDs{TaskID: t.TaskID})
	}
	if !isValidStrategy(t.Strategy) {
		return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("invalid strategy %q", t.Strategy), CorrelationIDs{TaskID: t.TaskID})
	}
	if t.SubmittedBy != "" && t.SubmittedBy != SubmitterHuman && t.SubmittedBy != SubmitterLLMSession {
		return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("invalid submitted_by %q", t.SubmittedBy), CorrelationIDs{TaskID: t.TaskID})
	}
	// Anti-widening guard on untrusted/semi-trusted llm_session submissions before ApplyDefaults mutates nil.
	if t.SubmittedBy == SubmitterLLMSession {
		if t.HermeticExtensions != nil && !*t.HermeticExtensions {
			return NewContractError(ErrCodePolicyWideningDenied, "policy", false, "llm_session cannot disable hermetic_extensions", CorrelationIDs{TaskID: t.TaskID})
		}
		if t.SpawningAllowed != nil && *t.SpawningAllowed {
			return NewContractError(ErrCodePolicyWideningDenied, "policy", false, "llm_session cannot enable spawning_allowed", CorrelationIDs{TaskID: t.TaskID})
		}
		if TierRank(t.RequestedTier) >= TierRank(TierT3Elevated) {
			return NewContractError(ErrCodePolicyWideningDenied, "policy", false, "llm_session cannot elevate to T3_ELEVATED unattended", CorrelationIDs{TaskID: t.TaskID})
		}
	}
	t.ApplyDefaults()
	if len(t.NetworkAllowlist) > 0 && TierRank(t.RequestedTier) < TierRank(TierT2WorkspaceNet) {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "network_allowlist requires requested_tier >= T2_WORKSPACE_NET", CorrelationIDs{TaskID: t.TaskID})
	}
	if t.Budget.MaxWallSec <= 0 || t.Budget.MaxWorkers <= 0 {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "budget max_wall_sec and max_workers must be > 0", CorrelationIDs{TaskID: t.TaskID})
	}
	if len(t.Stages) == 0 {
		return NewContractError(ErrCodeInvalidInput, "validation", false, "stages must contain >= 1 stage", CorrelationIDs{TaskID: t.TaskID})
	}

	stageByID := make(map[string]TaskStageSpec, len(t.Stages))
	for _, st := range t.Stages {
		if st.StageID == "" {
			return NewContractError(ErrCodeInvalidInput, "validation", false, "stage_id is required", CorrelationIDs{TaskID: t.TaskID})
		}
		if _, dup := stageByID[st.StageID]; dup {
			return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("duplicate stage_id %q", st.StageID), CorrelationIDs{TaskID: t.TaskID, StageID: st.StageID})
		}
		if !isValidStageKind(st.StageKind) {
			return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("invalid stage_kind %q", st.StageKind), CorrelationIDs{TaskID: t.TaskID, StageID: st.StageID})
		}
		if st.Instructions == "" && st.PromptTemplateRef == "" {
			return NewContractError(ErrCodeInvalidInput, "validation", false, "stage instructions or prompt_template_ref required", CorrelationIDs{TaskID: t.TaskID, StageID: st.StageID})
		}
		if len(st.AcceptanceChecks) == 0 && st.StageKind != StagePlan && st.StageKind != StageReview {
			return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("acceptance_checks may only be empty for plan/review stages, got %q", st.StageKind), CorrelationIDs{TaskID: t.TaskID, StageID: st.StageID})
		}
		if t.Strategy == StrategySplit && len(st.Subtasks) > 1 {
			if err := validateDisjointSubtasks(st.Subtasks, t.TaskID, st.StageID); err != nil {
				return err
			}
		}
		stageByID[st.StageID] = st
	}

	if err := validateStageDAG(t.Stages, stageByID, t.TaskID); err != nil {
		return err
	}
	return nil
}

func isValidStrategy(s Strategy) bool {
	switch s {
	case StrategySingle, StrategySplit, StrategyParallelComp, StrategyImplementReview, StrategyAdversarial, StrategyAdjudicated:
		return true
	default:
		return false
	}
}

func isValidStageKind(k StageKind) bool {
	switch k {
	case StagePlan, StageImplement, StageVerify, StageReview, StageAdjudicate:
		return true
	default:
		return false
	}
}

func validateStageDAG(stages []TaskStageSpec, byID map[string]TaskStageSpec, taskID string) error {
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(stages))
	var dfs func(string) error
	dfs = func(id string) error {
		switch state[id] {
		case visiting:
			return NewContractError(ErrCodeStageCycle, "validation", false, fmt.Sprintf("cycle detected involving stage %q", id), CorrelationIDs{TaskID: taskID, StageID: id})
		case visited:
			return nil
		}
		state[id] = visiting
		st, ok := byID[id]
		if !ok {
			return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("unknown stage dependency %q", id), CorrelationIDs{TaskID: taskID})
		}
		for _, dep := range st.DependsOn {
			if _, ok := byID[dep]; !ok {
				return NewContractError(ErrCodeInvalidInput, "validation", false, fmt.Sprintf("stage %q depends on unknown stage %q", id, dep), CorrelationIDs{TaskID: taskID, StageID: id})
			}
			if err := dfs(dep); err != nil {
				return err
			}
		}
		state[id] = visited
		return nil
	}
	for _, st := range stages {
		if err := dfs(st.StageID); err != nil {
			return err
		}
	}
	return nil
}

func validateDisjointSubtasks(subtasks []SubtaskSpec, taskID, stageID string) error {
	for i := 0; i < len(subtasks); i++ {
		for j := i + 1; j < len(subtasks); j++ {
			for _, g1 := range subtasks[i].AllowedWriteGlobs {
				for _, g2 := range subtasks[j].AllowedWriteGlobs {
					if globsMayOverlap(g1, g2) {
						return NewContractError(
							ErrCodeOverlappingSplitScope,
							"validation",
							false,
							fmt.Sprintf("subtasks %q and %q have overlapping write globs %q vs %q", subtasks[i].SubtaskID, subtasks[j].SubtaskID, g1, g2),
							CorrelationIDs{TaskID: taskID, StageID: stageID},
						)
					}
				}
			}
		}
	}
	return nil
}

// globsMayOverlap applies a conservative static check blocking identical, prefix, or wildcard overlaps.
func globsMayOverlap(a, b string) bool {
	ca := path.Clean(strings.TrimSuffix(a, "/**"))
	cb := path.Clean(strings.TrimSuffix(b, "/**"))
	if ca == cb || ca == "." || cb == "." || ca == "*" || cb == "*" {
		return true
	}
	if match, _ := path.Match(a, b); match {
		return true
	}
	if match, _ := path.Match(b, a); match {
		return true
	}
	idxA := strings.IndexAny(ca, "*?[")
	if idxA >= 0 {
		ca = ca[:idxA]
	}
	idxB := strings.IndexAny(cb, "*?[")
	if idxB >= 0 {
		cb = cb[:idxB]
	}
	da := strings.TrimSuffix(ca, "/")
	db := strings.TrimSuffix(cb, "/")
	if da == "" || db == "" {
		return true
	}
	if da == db || strings.HasPrefix(da, db+"/") || strings.HasPrefix(db, da+"/") {
		return true
	}
	return false
}

// Validate ensures AuditTombstone v1 carries all 7 required non-disclosure fields cleanly.
func (a *AuditTombstone) Validate() error {
	if a == nil {
		return NewContractError(ErrCodeInvalidInput, "audit", false, "AuditTombstone is nil", CorrelationIDs{})
	}
	if a.SchemaVersion != SchemaAuditTombstone {
		return NewContractError(ErrCodeInvalidInput, "audit", false, "invalid tombstone schema_version", CorrelationIDs{})
	}
	if a.TombstoneID == "" || a.RemovedRecordID == "" || a.PurgedAtUTC == "" || a.PolicyRef == "" {
		return NewContractError(ErrCodeInvalidInput, "audit", false, "tombstone missing required identifier or policy_ref", CorrelationIDs{})
	}
	switch a.Category {
	case PurgeRetentionExpiry, PurgeUserRequest, PurgeSecretPurge:
	default:
		return NewContractError(ErrCodeInvalidInput, "audit", false, fmt.Sprintf("invalid tombstone category %q", a.Category), CorrelationIDs{})
	}
	switch a.Actor {
	case ActorUserCLI, ActorRetentionPolicyCron:
	default:
		return NewContractError(ErrCodeInvalidInput, "audit", false, fmt.Sprintf("invalid tombstone actor %q", a.Actor), CorrelationIDs{})
	}
	return nil
}

// ComputeID computes the canonical SHA-256 fingerprint_id over fields [1..14] only,
// filling missing observability fields with "unknown" / "default" / "empty" rather than omitting them.
func (f *ConfigurationFingerprint) ComputeID() string {
	f.SchemaVersion = SchemaConfigFingerprint
	orUnknown := func(s string) string {
		if strings.TrimSpace(s) == "" {
			return "unknown"
		}
		return s
	}
	orDefault := func(s string) string {
		if strings.TrimSpace(s) == "" {
			return "default"
		}
		return s
	}
	f.AgentID = orUnknown(f.AgentID)
	f.AgentVersion = orUnknown(f.AgentVersion)
	f.BinaryDigest = orUnknown(f.BinaryDigest)
	f.RequestedModel = orDefault(f.RequestedModel)
	f.ResolvedModel = orUnknown(f.ResolvedModel)
	f.RequestedEffort = orDefault(f.RequestedEffort)
	f.EffectiveEffortSignal = orUnknown(f.EffectiveEffortSignal)
	if f.ExecutionMode == "" {
		f.ExecutionMode = ModeHeadless
	}
	f.PermissionProfileHash = orUnknown(f.PermissionProfileHash)
	if f.SandboxProvider == "" {
		f.SandboxProvider = "unknown"
	}
	if f.RuntimeID == "" {
		f.RuntimeID = "unknown"
	}
	f.OSKernel = orUnknown(f.OSKernel)
	if strings.TrimSpace(f.ExtensionSetHash) == "" {
		f.ExtensionSetHash = "empty"
	}
	if f.AuthClass == "" {
		f.AuthClass = AuthNone
	}

	type kv struct {
		K string
		V string
	}
	fields := []kv{
		{"agent_id", f.AgentID},
		{"agent_version", f.AgentVersion},
		{"auth_class", string(f.AuthClass)},
		{"binary_digest", f.BinaryDigest},
		{"effective_effort_signal", f.EffectiveEffortSignal},
		{"execution_mode", string(f.ExecutionMode)},
		{"extension_set_hash", f.ExtensionSetHash},
		{"os_kernel", f.OSKernel},
		{"permission_profile_hash", f.PermissionProfileHash},
		{"requested_effort", f.RequestedEffort},
		{"requested_model", f.RequestedModel},
		{"resolved_model", f.ResolvedModel},
		{"runtime_id", string(f.RuntimeID)},
		{"sandbox_provider", string(f.SandboxProvider)},
	}
	slices.SortFunc(fields, func(a, b kv) int {
		return strings.Compare(a.K, b.K)
	})
	var b strings.Builder
	b.WriteByte('{')
	for i, item := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(item.K)
		vb, _ := json.Marshal(item.V)
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	sum := sha256.Sum256([]byte(b.String()))
	f.FingerprintID = "sha256:" + hex.EncodeToString(sum[:])
	return f.FingerprintID
}

// ValidateOutcome enforces Contract 07 invariants (forbidding StatusSucceeded when denials,
// out-of-scope effects, partial completion, non-zero exit, or failed/unrun checks exist).
func (o *WorkerTerminalOutcome) Validate(checks ...CheckResult) error {
	if o == nil {
		return NewContractError(ErrCodeOutcomeInvariant, "outcome", false, "outcome is nil", CorrelationIDs{})
	}
	if o.SchemaVersion != SchemaWorkerTerminalOutcome {
		return NewContractError(ErrCodeOutcomeInvariant, "outcome", false, "invalid outcome schema_version", CorrelationIDs{WorkerID: o.WorkerID, AttemptID: o.AttemptID})
	}
	if o.Status == StatusSucceeded {
		if o.DenialCount > 0 || o.OutOfScopeEffectsDetected > 0 || o.IsPartial {
			return NewContractError(
				ErrCodeOutcomeInvariant,
				"outcome",
				false,
				"outcome cannot be succeeded with denials, out-of-scope effects, or partial status",
				CorrelationIDs{WorkerID: o.WorkerID, AttemptID: o.AttemptID},
			)
		}
		if o.RawExitCode == nil || *o.RawExitCode != 0 {
			return NewContractError(ErrCodeOutcomeInvariant, "outcome", false, "outcome cannot be succeeded without exit_code 0", CorrelationIDs{WorkerID: o.WorkerID, AttemptID: o.AttemptID})
		}
		for _, ch := range checks {
			if ch.Status != "passed" {
				return NewContractError(ErrCodeOutcomeInvariant, "outcome", false, fmt.Sprintf("outcome cannot be succeeded while objective check %q is %q", ch.ID, ch.Status), CorrelationIDs{WorkerID: o.WorkerID, AttemptID: o.AttemptID})
			}
		}
	}
	return nil
}

// MatchGlob checks whether a relative workspace path matches an allowed write glob
// cleanly at path segment boundaries without substring false positives.
func MatchGlob(pattern, relPath string) bool {
	pattern = path.Clean(strings.TrimPrefix(pattern, "./"))
	relPath = path.Clean(strings.TrimPrefix(relPath, "./"))
	if pattern == "" || relPath == "." || pattern == "." {
		return false
	}
	patSegs := strings.Split(pattern, "/")
	pathSegs := strings.Split(relPath, "/")
	return matchSegments(patSegs, pathSegs)
}

func matchSegments(pat, p []string) bool {
	if len(pat) == 0 {
		return len(p) == 0
	}
	if pat[0] == "**" {
		// "**" matches 0 or more path segments.
		for i := 0; i <= len(p); i++ {
			if matchSegments(pat[1:], p[i:]) {
				return true
			}
		}
		return false
	}
	if len(p) == 0 {
		return false
	}
	ok, err := path.Match(pat[0], p[0])
	if err != nil || !ok {
		return false
	}
	return matchSegments(pat[1:], p[1:])
}
