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

// Steps have to start with the saved settings, or going through the wizard replaces them
func TestExternalClientStepsShowSavedSettings(t *testing.T) {
	settings := map[cfgtypes.ConsensusClient]func(cfg *config.RocketPoolConfig) (graffiti, doppelganger *cfgtypes.Parameter){
		cfgtypes.ConsensusClient_Lighthouse: func(cfg *config.RocketPoolConfig) (*cfgtypes.Parameter, *cfgtypes.Parameter) {
			return &cfg.ExternalLighthouse.Graffiti, &cfg.ExternalLighthouse.DoppelgangerDetection
		},
		cfgtypes.ConsensusClient_Lodestar: func(cfg *config.RocketPoolConfig) (*cfgtypes.Parameter, *cfgtypes.Parameter) {
			return &cfg.ExternalLodestar.Graffiti, &cfg.ExternalLodestar.DoppelgangerDetection
		},
		cfgtypes.ConsensusClient_Nimbus: func(cfg *config.RocketPoolConfig) (*cfgtypes.Parameter, *cfgtypes.Parameter) {
			return &cfg.ExternalNimbus.Graffiti, &cfg.ExternalNimbus.DoppelgangerDetection
		},
		cfgtypes.ConsensusClient_Prysm: func(cfg *config.RocketPoolConfig) (*cfgtypes.Parameter, *cfgtypes.Parameter) {
			return &cfg.ExternalPrysm.Graffiti, &cfg.ExternalPrysm.DoppelgangerDetection
		},
		cfgtypes.ConsensusClient_Teku: func(cfg *config.RocketPoolConfig) (*cfgtypes.Parameter, *cfgtypes.Parameter) {
			return &cfg.ExternalTeku.Graffiti, &cfg.ExternalTeku.DoppelgangerDetection
		},
	}
	for _, option := range newTestWizard(t, cfgtypes.Mode_External).md.Config.ExternalConsensusClient.Options {
		t.Run(option.Name, func(t *testing.T) {
			getSettings, ok := settings[option.Value.(cfgtypes.ConsensusClient)]
			if !ok {
				t.Fatal("this client is missing from the test")
			}
			wiz := newTestWizard(t, cfgtypes.Mode_External)
			wiz.md.Config.ExternalConsensusClient.Value = option.Value
			graffiti, doppelganger := getSettings(wiz.md.Config)

			for _, enabled := range []bool{false, true} {
				graffiti.Value = "saved graffiti"
				doppelganger.Value = enabled

				// Press Next on both steps without changing anything
				wiz.externalGraffitiModal.show()
				text := map[string]string{}
				for label, box := range wiz.externalGraffitiModal.modal.textboxes {
					text[label] = box.GetText()
				}
				wiz.externalGraffitiModal.modal.done(text)
				assertWizardPage(t, wiz, wiz.externalDoppelgangerModal.modal.page)
				wiz.externalDoppelgangerModal.modal.done(wiz.externalDoppelgangerModal.modal.selected, "")

				if graffiti.Value != "saved graffiti" {
					t.Errorf("graffiti was changed to %q", graffiti.Value)
				}
				if doppelganger.Value != enabled {
					t.Errorf("doppelganger detection was changed from %t to %v", enabled, doppelganger.Value)
				}
			}
		})
	}
}
