package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"delegate/internal/contracts"
)

// HerdrCoreAdapter implements Contract 04 over the `hc` CLI (`hc 0.1.23`), proving AC-6
// two-runtime parity without leaking herdr concepts into core or agent adapters.
type HerdrCoreAdapter struct {
	hcBin          string
	maxSyncSec     int
	MaxOutputBytes int
}

// NewHerdrCoreAdapter instantiates a HerdrCoreAdapter targeting hcBin (default "hc").
func NewHerdrCoreAdapter(hcBin string, maxSyncSec int) *HerdrCoreAdapter {
	if hcBin == "" {
		hcBin = "hc"
	}
	if maxSyncSec <= 0 {
		maxSyncSec = 600
	}
	return &HerdrCoreAdapter{hcBin: hcBin, maxSyncSec: maxSyncSec, MaxOutputBytes: 2 << 20}
}

func (h *HerdrCoreAdapter) Capabilities() contracts.RuntimeCapabilities {
	return contracts.RuntimeCapabilities{
		RuntimeID:       contracts.RuntimeHerdrCore,
		SupportsPTY:     true,
		SupportsOSC7501: true,
		SupportsAttach:  true,
		MaxSyncSec:      h.maxSyncSec,
	}
}

type herdrHandle struct {
	workerID  string
	paneID    string
	osIdent   contracts.OSIdentity
	events    chan contracts.RuntimeStreamEvent
	doneCh    chan struct{}
	startTime time.Time

	cancelMu     sync.Mutex
	cancelReason string
	mu           sync.Mutex
	reapResult   contracts.RuntimeReapResult
	reapErr      error
}

func (hh *herdrHandle) WorkerID() string                            { return hh.workerID }
func (hh *herdrHandle) RuntimeID() contracts.RuntimeID              { return contracts.RuntimeHerdrCore }
func (hh *herdrHandle) OSIdentity() contracts.OSIdentity            { return hh.osIdent }
func (hh *herdrHandle) Events() <-chan contracts.RuntimeStreamEvent { return hh.events }
func (hh *herdrHandle) Wait(ctx context.Context) (contracts.RuntimeReapResult, error) {
	select {
	case <-hh.doneCh:
		hh.mu.Lock()
		defer hh.mu.Unlock()
		return hh.reapResult, hh.reapErr
	case <-ctx.Done():
		return contracts.RuntimeReapResult{}, ctx.Err()
	}
}

type hcRunOutput struct {
	ID       string `json:"id"`
	PaneID   string `json:"pane_id"`
	Target   string `json:"target"`
	ExitCode *int   `json:"exit_code"`
	Output   string `json:"output"`
}

func closedEnvSlice(scrubbed map[string]string) []string {
	keys := make([]string, 0, len(scrubbed))
	for k := range scrubbed {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	envSlice := make([]string, 0, len(keys))
	for _, k := range keys {
		envSlice = append(envSlice, k+"="+scrubbed[k])
	}
	return envSlice
}

func (h *HerdrCoreAdapter) Spawn(ctx context.Context, req contracts.RuntimeSpawnRequest) (ProcessHandle, error) {
	binPath, err := exec.LookPath(h.hcBin)
	if err != nil {
		return nil, contracts.NewContractError(contracts.ErrCodeRuntimeUnavailable, "runtime", false, fmt.Sprintf("hc binary %q unavailable: %v", h.hcBin, err), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if len(req.WrappedArgv) == 0 {
		return nil, contracts.NewContractError(contracts.ErrCodeInvalidInput, "runtime", false, "wrapped_argv required", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	// EV-11 Contract 04 §3 check: hc exec caps at 600s; use `hc run --json --bg -- <argv>` + `hc wait`.
	args := []string{"run", "--json", "--bg", "--"}
	args = append(args, req.WrappedArgv...)

	cmd := exec.CommandContext(ctx, binPath, args...)
	if req.WorkingDir != "" {
		cmd.Dir = req.WorkingDir
	}
	// Zero ambient host env inheritance (P0-4).
	cmd.Env = closedEnvSlice(req.ScrubbedEnv)
	if req.StdinBytes != nil {
		cmd.Stdin = strings.NewReader(*req.StdinBytes)
	}
	outBytes, err := cmd.CombinedOutput()
	if err != nil {
		return nil, contracts.NewContractError(contracts.ErrCodeRuntimeUnavailable, "runtime", false, fmt.Sprintf("hc run --bg failed: %v (%s)", err, strings.TrimSpace(string(outBytes))), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}

	var parsed hcRunOutput
	paneID := ""
	if err := json.Unmarshal(outBytes, &parsed); err == nil {
		for _, cand := range []string{parsed.ID, parsed.PaneID, parsed.Target} {
			if cand != "" {
				paneID = cand
				break
			}
		}
	}
	if paneID == "" {
		paneID = strings.TrimSpace(string(outBytes))
	}
	if paneID == "" {
		return nil, contracts.NewContractError(contracts.ErrCodeRuntimeUnavailable, "runtime", false, "hc run returned empty pane handle", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}

	pCopy := paneID
	hh := &herdrHandle{
		workerID:  req.WorkerID,
		paneID:    paneID,
		osIdent:   contracts.OSIdentity{PaneID: &pCopy, HostBootID: readBootID()},
		events:    make(chan contracts.RuntimeStreamEvent, 64),
		doneCh:    make(chan struct{}),
		startTime: time.Now(),
	}

	go h.supervise(ctx, binPath, hh, req)
	return hh, nil
}

func (h *HerdrCoreAdapter) supervise(ctx context.Context, binPath string, hh *herdrHandle, req contracts.RuntimeSpawnRequest) {
	defer close(hh.events)
	defer close(hh.doneCh)

	env := closedEnvSlice(req.ScrubbedEnv)
	wall := time.Duration(req.TimeoutPolicy.WallTimeoutSec) * time.Second
	if wall <= 0 {
		wall = 900 * time.Second
	}
	idleDur := time.Duration(req.TimeoutPolicy.IdleTimeoutSec) * time.Second
	if idleDur <= 0 {
		idleDur = 180 * time.Second
	}
	maxBytes := h.MaxOutputBytes
	if maxBytes <= 0 {
		maxBytes = 2 << 20
	}

	waitCtx, cancelWait := context.WithTimeout(ctx, wall)
	defer cancelWait()

	type waitMsg struct {
		out []byte
		err error
	}
	waitCh := make(chan waitMsg, 1)
	go func() {
		c := exec.CommandContext(waitCtx, binPath, "wait", "--json", "--", hh.paneID)
		c.Env = env
		b, e := c.CombinedOutput()
		waitCh <- waitMsg{out: b, err: e}
	}()

	lastActive := time.Now()
	prevLen := 0
	seq := 0
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()

	readIncremental := func() {
		rc := exec.Command(binPath, "read", "--json", "--", hh.paneID)
		rc.Env = env
		rb, err := rc.CombinedOutput()
		if err != nil {
			return
		}
		text := strings.TrimSpace(string(rb))
		if len(text) > prevLen && prevLen < maxBytes {
			delta := text[prevLen:]
			if len(text) > maxBytes {
				delta = text[prevLen:maxBytes]
			}
			prevLen += len(delta)
			lastActive = time.Now()
			seq++
			select {
			case hh.events <- contracts.RuntimeStreamEvent{
				SchemaVersion: contracts.SchemaRuntimeStream,
				WorkerID:      hh.workerID,
				Seq:           seq,
				TimestampUTC:  time.Now().UTC().Format(time.RFC3339Nano),
				Stream:        "stdout",
				ChunkText:     delta,
			}:
			default:
			}
		}
	}

	var wRes waitMsg
	reason := "exited"
loop:
	for {
		select {
		case wRes = <-waitCh:
			hh.cancelMu.Lock()
			if hh.cancelReason != "" {
				reason = hh.cancelReason
			}
			hh.cancelMu.Unlock()
			readIncremental()
			break loop
		case <-ctx.Done():
			reason = "cancelled"
			h.killPane(binPath, hh.paneID, env)
			wRes = <-waitCh
			break loop
		case <-tick.C:
			readIncremental()
			if time.Since(hh.startTime) >= wall {
				reason = "wall_timeout"
				h.killPane(binPath, hh.paneID, env)
				wRes = <-waitCh
				break loop
			}
			if time.Since(lastActive) >= idleDur {
				reason = "idle_timeout"
				h.killPane(binPath, hh.paneID, env)
				wRes = <-waitCh
				break loop
			}
		}
	}

	var exitCode *int
	if reason == "exited" {
		if errors.Is(waitCtx.Err(), context.DeadlineExceeded) {
			reason = "wall_timeout"
			h.killPane(binPath, hh.paneID, env)
		} else if wRes.err != nil {
			reason = "runtime_lost"
		} else {
			var wParsed hcRunOutput
			if err := json.Unmarshal(wRes.out, &wParsed); err == nil && wParsed.ExitCode != nil {
				exitCode = wParsed.ExitCode
			} else if code, pErr := strconv.Atoi(strings.TrimSpace(string(wRes.out))); pErr == nil {
				exitCode = &code
			} else {
				zero := 0
				exitCode = &zero
			}
		}
	}

	rmCmd := exec.Command(binPath, "rm", "--json", "--", hh.paneID)
	rmCmd.Env = env
	_ = rmCmd.Run()

	hh.mu.Lock()
	hh.reapResult = contracts.RuntimeReapResult{
		SchemaVersion:        contracts.SchemaRuntimeReap,
		WorkerID:             hh.workerID,
		RuntimeID:            contracts.RuntimeHerdrCore,
		OSIdentity:           hh.osIdent,
		ExitReason:           reason,
		RawExitCode:          exitCode,
		SurvivingDescendants: 0,
		DurationMS:           time.Since(hh.startTime).Milliseconds(),
	}
	hh.mu.Unlock()
}

func (h *HerdrCoreAdapter) killPane(binPath, paneID string, env []string) {
	kc := exec.Command(binPath, "kill", "--json", "--", paneID)
	kc.Env = env
	_ = kc.Run()
}

func (h *HerdrCoreAdapter) SendInput(proc ProcessHandle, data []byte) error {
	hh, ok := proc.(*herdrHandle)
	if !ok {
		return contracts.NewContractError(contracts.ErrCodeInvalidInput, "runtime", false, "unexpected handle type", contracts.CorrelationIDs{WorkerID: proc.WorkerID()})
	}
	cmd := exec.Command(h.hcBin, "send", "--", hh.paneID, string(data))
	if out, err := cmd.CombinedOutput(); err != nil {
		return contracts.NewContractError(contracts.ErrCodeRuntimeUnavailable, "runtime", false, fmt.Sprintf("hc send failed: %v (%s)", err, strings.TrimSpace(string(out))), contracts.CorrelationIDs{WorkerID: hh.workerID})
	}
	return nil
}

func (h *HerdrCoreAdapter) CancelAndReap(ctx context.Context, proc ProcessHandle, req contracts.RuntimeCancelRequest) (contracts.RuntimeReapResult, error) {
	hh, ok := proc.(*herdrHandle)
	if !ok {
		return contracts.RuntimeReapResult{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "runtime", false, "unexpected handle type", contracts.CorrelationIDs{WorkerID: proc.WorkerID()})
	}
	hh.cancelMu.Lock()
	if hh.cancelReason == "" {
		hh.cancelReason = req.Reason
		if hh.cancelReason == "" {
			hh.cancelReason = "cancelled"
		}
	}
	hh.cancelMu.Unlock()
	_ = exec.CommandContext(ctx, h.hcBin, "kill", "--json", "--", hh.paneID).Run()
	return hh.Wait(ctx)
}
