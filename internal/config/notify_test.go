package config_test

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/bombfork/releaser/internal/config"
)

func TestNotify_Validate(t *testing.T) {
	valid := []config.Notify{
		{},
		{Discord: &config.NotifyDiscord{WebhookSecret: "DISCORD_WEBHOOK"}},
		{Discord: &config.NotifyDiscord{WebhookSecret: "_discord2"}},
	}
	for _, n := range valid {
		if err := n.Validate(); err != nil {
			t.Errorf("%+v: %v", n.Discord, err)
		}
	}

	invalid := map[string]string{
		"": "webhook_secret is required",
		"https://discord.com/api/webhooks/1/token": "must be the name of a workflow secret",
		"${{ secrets.DISCORD_WEBHOOK }}":           "must be the name of a workflow secret",
		"DISCORD WEBHOOK":                          "must be the name of a workflow secret",
		"2DISCORD":                                 "must be the name of a workflow secret",
	}
	for name, want := range invalid {
		err := config.Notify{Discord: &config.NotifyDiscord{WebhookSecret: name}}.Validate()
		if err == nil {
			t.Errorf("%q: no error", name)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q: error %q does not contain %q", name, err, want)
		}
		// A URL pasted in place of the name must not come back in the error.
		if name != "" && strings.Contains(err.Error(), name) {
			t.Errorf("%q: error holds the value: %q", name, err)
		}
	}
}

func TestNotify_YAML(t *testing.T) {
	var cfg config.Config
	source := "adapter:\n  type: generic\nnotify:\n  discord:\n    webhook_secret: DISCORD_WEBHOOK\n"
	if err := yaml.Unmarshal([]byte(source), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Notify.Discord == nil || cfg.Notify.Discord.WebhookSecret != "DISCORD_WEBHOOK" {
		t.Errorf("notify = %+v", cfg.Notify)
	}

	// A configuration without announcements stays without a notify key.
	out, err := yaml.Marshal(config.Config{Adapter: config.Adapter{Type: "generic"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "notify") {
		t.Errorf("an empty notify block is written:\n%s", out)
	}
}
