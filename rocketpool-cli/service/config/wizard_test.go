package config

import (
	"testing"

	"github.com/rivo/tview"

	"github.com/rocket-pool/smartnode/shared/services/config"
	cfgtypes "github.com/rocket-pool/smartnode/shared/types/config"
)

func newTestWizard(t *testing.T, mode cfgtypes.Mode) *wizard {
	t.Helper()
	cfg, err := config.NewRocketPoolConfig("/rp", false)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ExecutionClientMode.Value = mode
	cfg.ConsensusClientMode.Value = mode
	md := NewMainDisplay(tview.NewApplication(), nil, cfg, true, false, false)
	return md.dockerWizard
}

func assertWizardPage(t *testing.T, wiz *wizard, want *page) {
	t.Helper()
	if got, _ := wiz.md.pages.GetFrontPage(); got != want.id {
		t.Fatalf("on page %s, want %s", got, want.id)
	}
}

// The local graffiti step can't handle an external client, and used to crash after going back to it
func TestUseFallbackBackWithExternalClients(t *testing.T) {
	for _, option := range newTestWizard(t, cfgtypes.Mode_External).md.Config.ExternalConsensusClient.Options {
		t.Run(option.Name, func(t *testing.T) {
			wiz := newTestWizard(t, cfgtypes.Mode_External)
			wiz.md.Config.ExternalConsensusClient.Value = option.Value

			wiz.externalDoppelgangerModal.show()
			wiz.externalDoppelgangerModal.modal.done(0, "")
			assertWizardPage(t, wiz, wiz.useFallbackModal.modal.page)
			wiz.useFallbackModal.modal.back()
			assertWizardPage(t, wiz, wiz.externalDoppelgangerModal.modal.page)
			wiz.externalDoppelgangerModal.modal.back()
			assertWizardPage(t, wiz, wiz.externalGraffitiModal.modal.page)
		})
	}
}

func TestUseFallbackBackWithLocalClients(t *testing.T) {
	wiz := newTestWizard(t, cfgtypes.Mode_Local)
	wiz.useFallbackModal.show()
	wiz.useFallbackModal.modal.back()
	assertWizardPage(t, wiz, wiz.graffitiModal.modal.page)
}
