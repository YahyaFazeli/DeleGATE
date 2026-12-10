package orchestrator

import (
	"fmt"
	"path/filepath"
	"strings"

	"delegate/internal/contracts"
)

// TemplateRequest parameterizes bounded non-LLM Phase 5 task templates (`Workflow Step 2`).
type TemplateRequest struct {
	Template         contracts.Strategy
	TaskID           string
	ClientRequestID  string
	RepoPath         string
	RepoRootID       string
	BaseRev          string
	Objective        string
	RequestedTier    contracts.PermissionTier
	WriteGlobs       []string
	SplitSubtasks    []contracts.SubtaskSpec
	AcceptanceChecks []contracts.AcceptanceCheck
	ParallelWorkers  int
	Pins             *contracts.ManualPinOverride
	Budget           *contracts.BudgetSpec
	CrossFamily      bool
	EnableEscalation bool
}

// BuildTaskFromTemplate generates a strict, validated TaskSpec v1 from a bounded workflow template
// without calling any LLM planner.
func BuildTaskFromTemplate(req TemplateRequest) (contracts.TaskSpec, error) {
	if req.RequestedTier == "" {
		req.RequestedTier = contracts.TierT1WorkspaceWrite
	}
	if req.ClientRequestID == "" {
		req.ClientRequestID = newID("req")
	}
	if req.RepoRootID == "" && req.RepoPath != "" {
		req.RepoRootID = "repo_" + sanitizeIDString(filepath.Base(req.RepoPath))
	}
	if len(req.AcceptanceChecks) == 0 && req.RequestedTier != contracts.TierT0ReadOnly {
		req.AcceptanceChecks = []contracts.AcceptanceCheck{{ID: "default_check", Command: "true", TimeoutSec: 30}}
	}
	if len(req.WriteGlobs) == 0 && req.RequestedTier != contracts.TierT0ReadOnly {
		req.WriteGlobs = []string{"**"}
	}

	hermetic := true
	spawning := false
	wc1 := 1
	spec := contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		TaskID:             req.TaskID,
		ClientRequestID:    req.ClientRequestID,
		SubmittedBy:        contracts.SubmitterHuman,
		RepoRootID:         req.RepoRootID,
		BaseRev:            req.BaseRev,
		Objective:          req.Objective,
		Strategy:           req.Template,
		RequestedTier:      req.RequestedTier,
		Pins:               req.Pins,
		Budget:             req.Budget,
		HermeticExtensions: &hermetic,
		SpawningAllowed:    &spawning,
	}

	switch req.Template {
	case "", contracts.StrategySingle:
		spec.Strategy = contracts.StrategySingle
		kind := contracts.StageImplement
		checks := req.AcceptanceChecks
		if req.RequestedTier == contracts.TierT0ReadOnly {
			kind = contracts.StagePlan
			checks = []contracts.AcceptanceCheck{}
		}
		var subs []contracts.SubtaskSpec
		if len(req.WriteGlobs) > 0 {
			subs = []contracts.SubtaskSpec{{SubtaskID: "sub_main", AllowedWriteGlobs: req.WriteGlobs, ReadGlobs: []string{"**"}}}
		}
		spec.Stages = []contracts.TaskStageSpec{
			{
				StageID:          "stg_main",
				StageKind:        kind,
				DependsOn:        []string{},
				Instructions:     req.Objective,
				AcceptanceChecks: checks,
				Subtasks:         subs,
				WorkerCount:      &wc1,
			},
		}

	case contracts.StrategySplit:
		if len(req.SplitSubtasks) < 2 {
			return contracts.TaskSpec{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "template", false, "split template requires >= 2 subtasks with disjoint allowed_write_globs", contracts.CorrelationIDs{})
		}
		spec.Stages = []contracts.TaskStageSpec{
			{
				StageID:          "stg_split_impl",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     req.Objective,
				AcceptanceChecks: req.AcceptanceChecks,
				Subtasks:         req.SplitSubtasks,
			},
			{
				StageID:          "stg_verify",
				StageKind:        contracts.StageVerify,
				DependsOn:        []string{"stg_split_impl"},
				Instructions:     "Verify combined workspace outputs against objective acceptance checks.",
				AcceptanceChecks: req.AcceptanceChecks,
				StagePins:        &contracts.ManualPinOverride{RequestedTier: contracts.TierT0ReadOnly},
			},
		}

	case contracts.StrategyImplementReview, contracts.StrategyAdversarial:
		revCross := req.CrossFamily
		revInstr := "Review candidate diff and objective check results independently. Report factual findings without mutating files."
		if req.Template == contracts.StrategyAdversarial {
			revInstr = "Perform adversarial review targeting failure modes, security regressions, boundary violations, and untested edge cases. Reporting only."
		}
		var escSpec *contracts.EffortEscalationSpec
		if req.EnableEscalation {
			escSpec = &contracts.EffortEscalationSpec{Enabled: true, Ladder: []string{"low", "medium", "high"}, MaxEscalations: 1}
		}
		spec.Stages = []contracts.TaskStageSpec{
			{
				StageID:          "stg_impl",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     req.Objective,
				AcceptanceChecks: req.AcceptanceChecks,
				Subtasks:         []contracts.SubtaskSpec{{SubtaskID: "sub_impl", AllowedWriteGlobs: req.WriteGlobs, ReadGlobs: []string{"**"}}},
				EffortEscalation: escSpec,
			},
			{
				StageID:                "stg_review",
				StageKind:              contracts.StageReview,
				DependsOn:              []string{"stg_impl"},
				Instructions:           revInstr,
				AcceptanceChecks:       []contracts.AcceptanceCheck{},
				IndependenceFromStages: []string{"stg_impl"},
				StagePins:              &contracts.ManualPinOverride{RequestedTier: contracts.TierT0ReadOnly, PreferredCrossFamily: &revCross},
			},
		}

	case contracts.StrategyParallelComp, contracts.StrategyAdjudicated:
		n := req.ParallelWorkers
		if n < 2 {
			n = 2
		}
		spec.Stages = []contracts.TaskStageSpec{
			{
				StageID:          "stg_compete",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     req.Objective,
				AcceptanceChecks: req.AcceptanceChecks,
				Subtasks:         []contracts.SubtaskSpec{{SubtaskID: "sub_comp", AllowedWriteGlobs: req.WriteGlobs, ReadGlobs: []string{"**"}}},
				WorkerCount:      &n,
			},
			{
				StageID:                "stg_adjudicate",
				StageKind:              contracts.StageAdjudicate,
				DependsOn:              []string{"stg_compete"},
				Instructions:           "Compare blinded candidates objectively and summarize factual diffs and regression checks for human integration choice.",
				AcceptanceChecks:       req.AcceptanceChecks,
				IndependenceFromStages: []string{"stg_compete"},
				StagePins:              &contracts.ManualPinOverride{RequestedTier: contracts.TierT0ReadOnly},
			},
		}

	default:
		return contracts.TaskSpec{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "template", false, fmt.Sprintf("unsupported template strategy %q", req.Template), contracts.CorrelationIDs{})
	}

	if err := spec.Validate(); err != nil {
		return contracts.TaskSpec{}, err
	}
	return spec, nil
}

func sanitizeIDString(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "repo"
	}
	return b.String()
}
