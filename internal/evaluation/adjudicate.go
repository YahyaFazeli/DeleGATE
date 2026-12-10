package evaluation

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/redact"
)

// BlindCandidateInput represents one candidate's anonymized artifact prior to shuffling.
type BlindCandidateInput struct {
	FingerprintID string
	AgentID       string
	Model         string
	OutputText    string
	DiffText      string
	ObjectivePass bool
}

// BlindJudgeEvaluator evaluates a blinded packet strictly using anonymized labels.
// Return map: label -> score [0..1] and preferred label + rationale.
type BlindJudgeEvaluator interface {
	EvaluatorID() string
	EvaluatorFamily() string
	EvaluateBlind(packet contracts.BlindReviewPacket, presentationOrder []string) (preferredLabel string, scores map[string]float64, confidence float64, rationale string, err error)
}

// BuildBlindReviewPacket deterministically shuffles candidate order using SHA-256(seed)
// and strips all agent/model/provider names from candidate outputs so judges cannot self-prefer.
func BuildBlindReviewPacket(
	evalRunID, taskDefID string,
	inputs []BlindCandidateInput,
	groundTruthWinnerFP string,
	scrubber *redact.Scrubber,
	now time.Time,
) contracts.BlindReviewPacket {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	seedInput := evalRunID + ":" + taskDefID
	sum := sha256.Sum256([]byte(seedInput))
	seedInt := int64(binary.LittleEndian.Uint64(sum[:8]))
	rng := rand.New(rand.NewSource(seedInt))

	shuffled := slices.Clone(inputs)
	// Sort first by fingerprint_id so shuffle outcome depends ONLY on seed, not input slice order.
	slices.SortFunc(shuffled, func(a, b BlindCandidateInput) int {
		return strings.Compare(a.FingerprintID, b.FingerprintID)
	})
	rng.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	views := make([]contracts.BlindCandidateView, 0, len(shuffled))
	labelMap := make(map[string]string, len(shuffled))
	truthLabels := map[string]string{}
	for idx, c := range shuffled {
		label := fmt.Sprintf("Candidate_%c", 'A'+idx)
		labelMap[label] = c.FingerprintID
		if groundTruthWinnerFP != "" && c.FingerprintID == groundTruthWinnerFP {
			truthLabels["winner"] = label
		}
		anonOut := anonymizeVendorMentions(scrubber.String(c.OutputText), c.AgentID, c.Model)
		anonDiff := anonymizeVendorMentions(scrubber.String(c.DiffText), c.AgentID, c.Model)
		views = append(views, contracts.BlindCandidateView{
			Label:           label,
			UntrustedOutput: "<UNTRUSTED_CANDIDATE_OUTPUT>\n" + anonOut + "\n</UNTRUSTED_CANDIDATE_OUTPUT>",
			DiffSummary:     "<UNTRUSTED_DIFF>\n" + anonDiff + "\n</UNTRUSTED_DIFF>",
			ObjectiveNote:   fmt.Sprintf("objective_passed=%v", c.ObjectivePass),
		})
	}

	return contracts.BlindReviewPacket{
		SchemaVersion:     contracts.SchemaBlindReviewPacket,
		PacketID:          fmt.Sprintf("pkt_%x", sum[:8]),
		EvalRunID:         evalRunID,
		TaskDefID:         taskDefID,
		Seed:              fmt.Sprintf("%x", sum[:8]),
		Candidates:        views,
		GroundTruthLabels: truthLabels,
		LabelMap:          labelMap,
		CreatedAtUTC:      now.UTC().Format(time.RFC3339),
	}
}

func anonymizeVendorMentions(s, agentID, model string) string {
	out := s
	for _, tok := range []string{agentID, model, "codex", "claude", "anthropic", "openai", "copilot", "opencode", "agy", "antigravity", "gemini"} {
		if len(tok) >= 3 {
			out = strings.ReplaceAll(out, tok, "[REDACTED_IDENTITY]")
			out = strings.ReplaceAll(out, strings.ToUpper(tok), "[REDACTED_IDENTITY]")
		}
	}
	return out
}

// RunBlindAdjudication runs every judge across BOTH forward and reversed presentation orders
// to measure position-bias flip rate, cross-judge agreement, and calibration vs human ground truth.
// Disagreements are preserved explicitly and never collapsed into a single silent winner.
func RunBlindAdjudication(
	packet contracts.BlindReviewPacket,
	judges []BlindJudgeEvaluator,
	now time.Time,
) contracts.AdjudicationReport {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	forwardOrder := make([]string, len(packet.Candidates))
	for i, c := range packet.Candidates {
		forwardOrder[i] = c.Label
	}
	reversedOrder := slices.Clone(forwardOrder)
	slices.Reverse(reversedOrder)

	var ratings []contracts.JudgeRating
	var flipDetected bool
	var unresolved []string

	truthWinner := packet.GroundTruthLabels["winner"]
	var judgeWinners, humanLabels []string

	for _, j := range judges {
		prefFwd, scFwd, confFwd, ratFwd, errFwd := j.EvaluateBlind(packet, forwardOrder)
		if errFwd == nil {
			r := contracts.JudgeRating{
				EvaluatorID:       j.EvaluatorID(),
				EvaluatorFamily:   j.EvaluatorFamily(),
				PresentationOrder: forwardOrder,
				PreferredLabel:    prefFwd,
				ScoresByLabel:     scFwd,
				Confidence:        confFwd,
				Rationale:         ratFwd,
				Subjective:        true,
			}
			if truthWinner != "" {
				matched := prefFwd == truthWinner
				r.MatchesHumanTruth = &matched
				judgeWinners = append(judgeWinners, prefFwd)
				humanLabels = append(humanLabels, truthWinner)
			}
			ratings = append(ratings, r)
		} else {
			unresolved = append(unresolved, fmt.Sprintf("judge %s forward error: %v", j.EvaluatorID(), errFwd))
		}

		if len(reversedOrder) > 1 {
			prefRev, scRev, confRev, ratRev, errRev := j.EvaluateBlind(packet, reversedOrder)
			if errRev == nil {
				r := contracts.JudgeRating{
					EvaluatorID:       j.EvaluatorID(),
					EvaluatorFamily:   j.EvaluatorFamily(),
					PresentationOrder: reversedOrder,
					PreferredLabel:    prefRev,
					ScoresByLabel:     scRev,
					Confidence:        confRev,
					Rationale:         ratRev,
					Subjective:        true,
				}
				if truthWinner != "" {
					matched := prefRev == truthWinner
					r.MatchesHumanTruth = &matched
				}
				ratings = append(ratings, r)
				if errFwd == nil && prefFwd != prefRev {
					flipDetected = true
					unresolved = append(unresolved, fmt.Sprintf("position-bias flip on %s: forward=%s vs reversed=%s", j.EvaluatorID(), prefFwd, prefRev))
				}
			}
		}
	}

	// Measure pairwise agreement across all forward ratings.
	var fwdWinners []string
	for _, r := range ratings {
		if len(r.PresentationOrder) == len(forwardOrder) && len(forwardOrder) > 0 && r.PresentationOrder[0] == forwardOrder[0] {
			fwdWinners = append(fwdWinners, r.PreferredLabel)
		}
	}
	pairs, agree := 0, 0
	for i := 0; i < len(fwdWinners); i++ {
		for k := i + 1; k < len(fwdWinners); k++ {
			pairs++
			if fwdWinners[i] == fwdWinners[k] {
				agree++
			}
		}
	}
	pairAgree := 1.0
	if pairs > 0 {
		pairAgree = round3(float64(agree) / float64(pairs))
	}
	disagreed := (pairs > 0 && agree < pairs) || flipDetected
	if disagreed && pairs > 0 && agree < pairs {
		unresolved = append(unresolved, fmt.Sprintf("evaluator disagreement (%d/%d pairs agreed)", agree, pairs))
	}

	return contracts.AdjudicationReport{
		SchemaVersion: contracts.SchemaAdjudicationReport,
		PacketID:      packet.PacketID,
		EvalRunID:     packet.EvalRunID,
		TaskDefID:     packet.TaskDefID,
		Ratings:       ratings,
		Disagreement: contracts.DisagreementSummary{
			Disagreed:         disagreed,
			FlipDetected:      flipDetected,
			PairwiseAgreement: pairAgree,
			HumanCohenKappa:   ComputeCohenKappa(humanLabels, judgeWinners),
			UnresolvedReasons: unresolved,
		},
		RecordedAtUTC: now.UTC().Format(time.RFC3339),
	}
}
