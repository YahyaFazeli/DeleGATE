// Package isolation implements C6 IsolationProvider & Envelope with fail-closed startup canaries (B1-B5).
// Note: Canary ID B4 is reserved/unassigned in Contract 06 (probes executed: B1, B2, B3, B5).
package isolation

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"delegate/internal/contracts"
)

// Provider enforces OS/container isolation boundaries (ADR-002, Contract 06).
type Provider interface {
	ProviderID() contracts.SandboxProviderID
	Create(ctx context.Context, req contracts.IsolationCreateRequest) (contracts.IsolationEnvelopeHandle, error)
	Verify(ctx context.Context, env *contracts.IsolationEnvelopeHandle, probeBinaryPath string) (contracts.IsolationVerifyResult, error)
	Wrap(env contracts.IsolationEnvelopeHandle, inv contracts.AgentInvocationSpec, scrubbedEnv map[string]string, extraRO []contracts.MountSpec) (contracts.WrappedCommand, error)
	Destroy(ctx context.Context, env contracts.IsolationEnvelopeHandle) error
}

// NewProvider returns the concrete IsolationProvider for pref, failing closed if unsupported.
func NewProvider(pref contracts.SandboxProviderID) (Provider, error) {
	switch pref {
	case contracts.SandboxBwrapOffline:
		return NewBubblewrapProvider(), nil
	case contracts.SandboxOCIRootless:
		return NewDockerProviderWithPreference(contracts.SandboxOCIRootless), nil
	case contracts.SandboxOCINonRoot:
		return NewDockerProviderWithPreference(contracts.SandboxOCINonRoot), nil
	case contracts.SandboxBwrapSlirp4Netns:
		// slirp4netns/pasta absent on current WSL2 baseline; fail closed unless binary is present.
		return NewBubblewrapSlirpProvider(), nil
	case contracts.SandboxAuto:
		bw := NewBubblewrapProvider()
		if bw.Available(context.Background()) == nil {
			return bw, nil
		}
		dk := NewDockerProviderWithPreference(contracts.SandboxOCINonRoot)
		if dk.Available(context.Background()) == nil {
			if posture, err := dk.InspectDaemonPosture(context.Background()); err == nil && posture.DaemonRootless {
				return NewDockerProviderWithPreference(contracts.SandboxOCIRootless), nil
			}
			return dk, nil
		}
		return nil, contracts.NewContractError(
			contracts.ErrCodeIsolationUnavailable,
			"isolation",
			false,
			"neither bwrap nor docker isolation provider is operational on host",
			contracts.CorrelationIDs{},
		)
	case contracts.SandboxNoneSupervised:
		return nil, contracts.NewContractError(
			contracts.ErrCodeIsolationUnavailable,
			"isolation",
			false,
			"none_supervised does not satisfy enforceable unattended IsolationProvider contract",
			contracts.CorrelationIDs{},
		)
	default:
		return nil, contracts.NewContractError(
			contracts.ErrCodeIsolationUnavailable,
			"isolation",
			false,
			fmt.Sprintf("unsupported isolation provider %q", pref),
			contracts.CorrelationIDs{},
		)
	}
}

// CreateHostDecoy creates a temporary mode-0600 host decoy secret file outside any workspace
// for startup canary probe B2, returning its path and a cleanup function.
func CreateHostDecoy(envelopeID string) (string, func(), error) {
	f, err := os.CreateTemp("", "delegate-canary-decoy-"+envelopeID+"-*")
	if err != nil {
		return "", func() {}, err
	}
	p := f.Name()
	_, _ = f.WriteString("DELEGATE_B2_SYNTHETIC_DECOY_VALUE\n")
	_ = f.Chmod(0o600)
	_ = f.Close()
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	return abs, func() { _ = os.Remove(abs) }, nil
}
