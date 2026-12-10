// Package runtime implements C5 RuntimeAdapter (DirectSubprocess & HerdrCoreAdapter),
// independent stdout/stderr streaming without deadlock, idle/wall watchdogs, and PGID process reaping.
// Boundary Rule I-1 / #2: runtime has ZERO imports from isolation, agent, or workspace packages.
package runtime

import (
	"context"
	"os"
	"strings"

	"delegate/internal/contracts"
)

// ProcessHandle represents a live worker runtime process/pane managed by C5.
type ProcessHandle interface {
	WorkerID() string
	RuntimeID() contracts.RuntimeID
	OSIdentity() contracts.OSIdentity
	Events() <-chan contracts.RuntimeStreamEvent
	Wait(ctx context.Context) (contracts.RuntimeReapResult, error)
}

// Adapter defines Contract 04 §1 deterministic lifecycle operations.
type Adapter interface {
	Capabilities() contracts.RuntimeCapabilities
	Spawn(ctx context.Context, req contracts.RuntimeSpawnRequest) (ProcessHandle, error)
	SendInput(proc ProcessHandle, data []byte) error
	CancelAndReap(ctx context.Context, proc ProcessHandle, req contracts.RuntimeCancelRequest) (contracts.RuntimeReapResult, error)
}

func readBootID() string {
	b, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(b))
}
