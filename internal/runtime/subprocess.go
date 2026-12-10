package runtime

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"delegate/internal/contracts"
)

// DirectSubprocess implements headless non-interactive process supervision with PGID reaping.
type DirectSubprocess struct {
	MaxOutputBytes int
}

// NewDirectSubprocess constructs the default DirectSubprocess RuntimeAdapter.
func NewDirectSubprocess(maxOutputBytes int) *DirectSubprocess {
	if maxOutputBytes <= 0 {
		maxOutputBytes = 2 << 20
	}
	return &DirectSubprocess{MaxOutputBytes: maxOutputBytes}
}

func (d *DirectSubprocess) Capabilities() contracts.RuntimeCapabilities {
	return contracts.RuntimeCapabilities{
		RuntimeID:       contracts.RuntimeDirectSubprocess,
		SupportsPTY:     false,
		SupportsOSC7501: false,
		SupportsAttach:  false,
		MaxSyncSec:      0, // unbounded beyond policy wall_timeout_sec
	}
}

type subprocessHandle struct {
	workerID    string
	req         contracts.RuntimeSpawnRequest
	cmd         *exec.Cmd
	osIdent     contracts.OSIdentity
	events      chan contracts.RuntimeStreamEvent
	stopStreams chan struct{}
	doneCh      chan struct{}
	lastActive  atomic.Int64
	startTime   time.Time

	cancelMu     sync.Mutex
	cancelReason string
	reapOnce     sync.Once
	reapResult   contracts.RuntimeReapResult
	reapErr      error
}

func (h *subprocessHandle) WorkerID() string                            { return h.workerID }
func (h *subprocessHandle) RuntimeID() contracts.RuntimeID              { return contracts.RuntimeDirectSubprocess }
func (h *subprocessHandle) OSIdentity() contracts.OSIdentity            { return h.osIdent }
func (h *subprocessHandle) Events() <-chan contracts.RuntimeStreamEvent { return h.events }

func (h *subprocessHandle) Wait(ctx context.Context) (contracts.RuntimeReapResult, error) {
	select {
	case <-h.doneCh:
		return h.reapResult, h.reapErr
	case <-ctx.Done():
		return h.reapResult, ctx.Err()
	}
}

func (d *DirectSubprocess) Spawn(ctx context.Context, req contracts.RuntimeSpawnRequest) (ProcessHandle, error) {
	if len(req.WrappedArgv) == 0 {
		return nil, contracts.NewContractError(contracts.ErrCodeInvalidInput, "runtime", false, "wrapped_argv is required", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if req.Mode != "headless" && req.Mode != "" {
		return nil, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "runtime", false, fmt.Sprintf("DirectSubprocess supports headless mode only (got %q)", req.Mode), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}

	cmd := exec.Command(req.WrappedArgv[0], req.WrappedArgv[1:]...)
	if req.WorkingDir != "" {
		cmd.Dir = req.WorkingDir
	}
	// Closed env array: strictly zero ambient inheritance.
	envKeys := make([]string, 0, len(req.ScrubbedEnv))
	for k := range req.ScrubbedEnv {
		envKeys = append(envKeys, k)
	}
	slices.Sort(envKeys)
	envSlice := make([]string, 0, len(envKeys))
	for _, k := range envKeys {
		envSlice = append(envSlice, k+"="+req.ScrubbedEnv[k])
	}
	cmd.Env = envSlice
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if req.StdinBytes != nil {
		stdinPipe, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		payload := *req.StdinBytes
		go func() {
			_, _ = io.WriteString(stdinPipe, payload)
			_ = stdinPipe.Close()
		}()
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, contracts.NewContractError(contracts.ErrCodeRuntimeUnavailable, "runtime", false, fmt.Sprintf("spawn failed: %v", err), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}

	pid := cmd.Process.Pid
	pgid, pgidErr := syscall.Getpgid(pid)
	if pgidErr != nil || pgid <= 0 {
		pgid = pid
	}

	h := &subprocessHandle{
		workerID:    req.WorkerID,
		req:         req,
		cmd:         cmd,
		osIdent:     contracts.OSIdentity{PID: pid, PGID: pgid, HostBootID: readBootID()},
		events:      make(chan contracts.RuntimeStreamEvent, 256),
		stopStreams: make(chan struct{}),
		doneCh:      make(chan struct{}),
		startTime:   time.Now(),
	}
	h.lastActive.Store(time.Now().UnixNano())

	var seqCounter atomic.Int64
	var bytesOut atomic.Int64
	var wg sync.WaitGroup
	wg.Add(2)

	streamReader := func(streamName string, r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 8192), 512*1024)
		for sc.Scan() {
			line := sc.Text()
			h.lastActive.Store(time.Now().UnixNano())
			total := bytesOut.Add(int64(len(line) + 1))
			if total > int64(d.MaxOutputBytes) {
				continue // Drop excess chunks safely without deadlocking pipe readers.
			}
			seq := int(seqCounter.Add(1))
			ev := contracts.RuntimeStreamEvent{
				SchemaVersion: contracts.SchemaRuntimeStream,
				WorkerID:      req.WorkerID,
				Seq:           seq,
				TimestampUTC:  time.Now().UTC().Format(time.RFC3339Nano),
				Stream:        streamName,
				ChunkText:     line,
			}
			select {
			case h.events <- ev:
			case <-h.stopStreams:
				return
			case <-h.doneCh:
				return
			default:
				// Backpressure drop instead of deadlocking pipe reader if caller stops draining Events().
			}
		}
	}

	go streamReader("stdout", stdoutPipe)
	go streamReader("stderr", stderrPipe)

	// Run cmd.Wait and watchdogs independently so timeouts interrupt blocked processes deterministically.
	waitDone := make(chan error, 1)
	go func() {
		wg.Wait()
		waitDone <- cmd.Wait()
	}()

	go d.supervise(ctx, h, waitDone)
	return h, nil
}

func (d *DirectSubprocess) supervise(ctx context.Context, h *subprocessHandle, waitDone <-chan error) {
	idleDur := time.Duration(h.req.TimeoutPolicy.IdleTimeoutSec) * time.Second
	if idleDur <= 0 {
		idleDur = 180 * time.Second
	}
	wallDur := time.Duration(h.req.TimeoutPolicy.WallTimeoutSec) * time.Second
	if wallDur <= 0 {
		wallDur = 900 * time.Second
	}
	graceSec := h.req.TimeoutPolicy.GraceKillSec
	if graceSec <= 0 {
		graceSec = 5
	}

	wallTimer := time.NewTimer(wallDur)
	defer wallTimer.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()

	var exitErr error
	reason := "exited"

loop:
	for {
		select {
		case exitErr = <-waitDone:
			h.cancelMu.Lock()
			if h.cancelReason != "" {
				reason = h.cancelReason
			}
			h.cancelMu.Unlock()
			break loop
		case <-wallTimer.C:
			reason = "wall_timeout"
			close(h.stopStreams)
			d.terminatePGID(h.osIdent.PGID, graceSec)
			exitErr = <-waitDone
			break loop
		case <-ctx.Done():
			reason = "cancelled"
			close(h.stopStreams)
			d.terminatePGID(h.osIdent.PGID, graceSec)
			exitErr = <-waitDone
			break loop
		case <-tick.C:
			last := time.Unix(0, h.lastActive.Load())
			if time.Since(last) >= idleDur {
				reason = "idle_timeout"
				close(h.stopStreams)
				d.terminatePGID(h.osIdent.PGID, graceSec)
				exitErr = <-waitDone
				break loop
			}
		}
	}

	// Ensure zero surviving descendant processes in PGID after normal exit or signal reap.
	survivors := d.reapDescendants(h.osIdent.PGID)
	var codePtr *int
	if reason == "exited" {
		code := 0
		if exitErr != nil {
			var ee *exec.ExitError
			if errors.As(exitErr, &ee) {
				code = ee.ExitCode()
			} else {
				code = -1
			}
		}
		codePtr = &code
	}

	h.reapOnce.Do(func() {
		h.reapResult = contracts.RuntimeReapResult{
			SchemaVersion:        contracts.SchemaRuntimeReap,
			WorkerID:             h.workerID,
			RuntimeID:            contracts.RuntimeDirectSubprocess,
			OSIdentity:           h.osIdent,
			ExitReason:           reason,
			RawExitCode:          codePtr,
			SurvivingDescendants: survivors,
			DurationMS:           time.Since(h.startTime).Milliseconds(),
		}
		if survivors > 0 {
			h.reapErr = contracts.NewContractError(contracts.ErrCodeOrphanProcessSurvived, "runtime", false, fmt.Sprintf("%d orphan descendant(s) survived PGID %d reap", survivors, h.osIdent.PGID), contracts.CorrelationIDs{WorkerID: h.workerID})
		}
	})
	close(h.events)
	close(h.doneCh)
}

func (d *DirectSubprocess) terminatePGID(pgid, graceSec int) {
	if pgid <= 0 {
		return
	}
	_ = syscall.Kill(-pgid, syscall.SIGTERM)
	deadline := time.Now().Add(time.Duration(graceSec) * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
}

func (d *DirectSubprocess) reapDescendants(pgid int) int {
	if pgid <= 0 {
		return 0
	}
	if alive := countLiveInPGID(pgid); alive == 0 {
		return 0
	}
	// Sweep remaining members cleanly after leader exit (e.g., backgrounded child sub-processes).
	_ = syscall.Kill(-pgid, syscall.SIGTERM)
	time.Sleep(50 * time.Millisecond)
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
	for range 20 {
		if alive := countLiveInPGID(pgid); alive == 0 {
			return 0
		}
		time.Sleep(25 * time.Millisecond)
	}
	return countLiveInPGID(pgid)
}

// countLiveInPGID scans /proc/<pid>/stat for live (non-zombie) processes still in pgid.
func countLiveInPGID(pgid int) int {
	if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
		return 0
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 1
	}
	live := 0
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(ent.Name())
		if err != nil || pid <= 0 {
			continue
		}
		statBytes, err := os.ReadFile(filepath.Join("/proc", ent.Name(), "stat"))
		if err != nil {
			continue
		}
		// Format: pid (comm) state ppid pgrp ...
		raw := string(statBytes)
		rparen := strings.LastIndexByte(raw, ')')
		if rparen < 0 || rparen+2 >= len(raw) {
			continue
		}
		fields := strings.Fields(raw[rparen+2:])
		if len(fields) < 3 {
			continue
		}
		state := fields[0]
		pgrp, err := strconv.Atoi(fields[2])
		if err == nil && pgrp == pgid && state != "Z" && state != "X" {
			live++
		}
	}
	return live
}

func (d *DirectSubprocess) SendInput(proc ProcessHandle, _ []byte) error {
	return contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "runtime", false, "DirectSubprocess headless mode refuses interactive send_input", contracts.CorrelationIDs{WorkerID: proc.WorkerID()})
}

func (d *DirectSubprocess) CancelAndReap(ctx context.Context, proc ProcessHandle, req contracts.RuntimeCancelRequest) (contracts.RuntimeReapResult, error) {
	h, ok := proc.(*subprocessHandle)
	if !ok {
		return contracts.RuntimeReapResult{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "runtime", false, "unexpected ProcessHandle type", contracts.CorrelationIDs{WorkerID: proc.WorkerID()})
	}
	h.cancelMu.Lock()
	if h.cancelReason == "" {
		h.cancelReason = req.Reason
		if h.cancelReason == "" {
			h.cancelReason = "cancelled"
		}
	}
	h.cancelMu.Unlock()
	grace := req.GraceKillSec
	if grace <= 0 {
		grace = 5
	}
	d.terminatePGID(h.osIdent.PGID, grace)
	return h.Wait(ctx)
}
