package config

import (
	"testing"

	log "github.com/rocket-pool/smartnode/shared/logger"
)

func TestLogSettings(t *testing.T) {
	cfg := mustNewRocketPoolConfig(t, "/tmp/rp-test", false)
	if got := cfg.Smartnode.GetLogFormat(); got != log.FormatText {
		t.Fatalf("default log format %q, want %q", got, log.FormatText)
	}
	if got := cfg.Smartnode.GetLogLevel(); got != "info" {
		t.Fatalf("default log level %q, want info", got)
	}

	// Every option must be one the logger accepts
	for _, opt := range cfg.Smartnode.LogFormat.Options {
		if v := opt.Value.(string); v != log.FormatText && v != log.FormatJSON {
			t.Errorf("log format option %q is not a logger format", v)
		}
	}
	for _, opt := range cfg.Smartnode.LogLevel.Options {
		if _, err := log.ParseLevel(opt.Value.(string)); err != nil {
			t.Errorf("log level option: %v", err)
		}
	}

	// Saved values survive a round trip through user-settings.yml
	serialized := cfg.Serialize()
	serialized["smartnode"]["logFormat"] = "json"
	serialized["smartnode"]["logLevel"] = "warn"
	loaded := mustNewRocketPoolConfig(t, "/tmp/rp-test", false)
	if err := loaded.Deserialize(serialized); err != nil {
		t.Fatal(err)
	}
	if loaded.Smartnode.GetLogFormat() != "json" || loaded.Smartnode.GetLogLevel() != "warn" {
		t.Fatalf("loaded %q/%q, want json/warn", loaded.Smartnode.GetLogFormat(), loaded.Smartnode.GetLogLevel())
	}
}
