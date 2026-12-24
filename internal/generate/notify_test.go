package generate_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/bombfork/releaser/internal/adapter/generic"
	"github.com/bombfork/releaser/internal/config"
	"github.com/bombfork/releaser/internal/generate"
)

func notifyInputs(notify config.Notify) generate.Inputs {
	return generate.Inputs{
		Config: config.Config{
			Adapter: config.Adapter{Type: "generic"},
			Release: config.Release{Auth: config.Auth{
				Mode: config.AuthModeGitHubApp,
				App: &config.AuthApp{
					AppIDVar:          "APP_ID",
					InstallationIDVar: "APP_INST_ID",
					PrivateKeySecret:  "APP_PEM",
				},
			}},
			Notify: notify,
		},
		Adapter:       generic.New(),
		ActionRef:     "abcdef0123456789abcdef0123456789abcdef01 # v1.2.3",
		ActionVersion: "v1.2.3",
	}
}

func renderWorkflow(t *testing.T, in generate.Inputs) string {
	t.Helper()
	files, err := generate.GenerateFiles(in)
	if err != nil {
		t.Fatalf("GenerateFiles: %v", err)
	}
	return string(files[".github/workflows/"+config.DefaultWorkflows().File])
}

// The pin of bombfork/notifier is the same on every line that uses it.
var notifierUses = regexp.MustCompile(`uses: bombfork/notifier@([0-9a-f]{40}) # (v\d+\.\d+\.\d+)\n\s+with:\n\s+version: (v\d+\.\d+\.\d+)\n`)

func TestGenerate_WithDiscordAnnouncesAfterReleaser(t *testing.T) {
	body := renderWorkflow(t, notifyInputs(config.Notify{
		Discord: &config.NotifyDiscord{WebhookSecret: "DISCORD_WEBHOOK"},
	}))

	uses := notifierUses.FindAllStringSubmatch(body, -1)
	if len(uses) != 2 {
		t.Fatalf("notifier is used %d times with a commit, its tag and the version input, want 2:\n%s", len(uses), body)
	}
	for _, use := range uses {
		if use[1] != uses[0][1] || use[2] != uses[0][2] || use[3] != use[2] {
			t.Errorf("pins of notifier differ, or the version input is not the tag: %v", uses)
		}
	}

	// The marker stands for the pinned reference, which the regexp above
	// has checked.
	steps := notifierUses.ReplaceAllString(body[strings.Index(body, "      - name: Run releaser"):], "uses: NOTIFIER\n")
	want := `      - name: Run releaser
        id: releaser
        uses: bombfork/releaser@abcdef0123456789abcdef0123456789abcdef01 # v1.2.3
        with:
          version: v1.2.3
          command: ${{ steps.mode.outputs.command }} ${{ inputs.dry_run && '--dry-run' || '' }}
          app-id: ${{ vars.APP_ID }}
          app-installation-id: ${{ vars.APP_INST_ID }}
          app-private-key: ${{ secrets.APP_PEM }}

      # notifier (https://github.com/bombfork/notifier) announces what
      # releaser did, after it: nothing about the announcements keeps a
      # release from being prepared or published. Set by the notify block
      # of the releaser configuration.
      - name: Announce the release
        if: ${{ steps.releaser.outputs.published == 'true' }}
        # The release is out: an announcement that did not get through, or
        # a secret that is not set, does not make the run a failure. The
        # step still shows as failed in the run.
        continue-on-error: true
        uses: NOTIFIER
          channels: discord
          discord-webhook-url: ${{ secrets.DISCORD_WEBHOOK }}
          status: success
          title: ${{ github.repository }} ${{ steps.releaser.outputs.tag }} is released
          url: ${{ steps.releaser.outputs.release-url }}
      - name: Announce a failure
        if: ${{ failure() && !inputs.dry_run }}
        uses: NOTIFIER
          channels: discord
          discord-webhook-url: ${{ secrets.DISCORD_WEBHOOK }}
          status: failure
          title: releaser failed in ${{ github.repository }}
          url: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
`
	if steps != want {
		t.Errorf("steps =\n%s\nwant\n%s", steps, want)
	}
}

func TestGenerate_WithoutNotifyAnnouncesNothing(t *testing.T) {
	body := renderWorkflow(t, notifyInputs(config.Notify{}))

	for _, unwanted := range []string{"notifier", "id: releaser", "continue-on-error"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("workflow holds %q without a notify block:\n%s", unwanted, body)
		}
	}
	// The file ends where it did before announcements existed.
	if !strings.HasSuffix(body, "          app-private-key: ${{ secrets.APP_PEM }}\n") {
		t.Errorf("workflow does not end with the releaser step:\n%s", body)
	}
}

func TestGenerate_RefusesWhatIsNotASecretName(t *testing.T) {
	_, err := generate.GenerateFiles(notifyInputs(config.Notify{
		Discord: &config.NotifyDiscord{WebhookSecret: "https://discord.com/api/webhooks/1/token"},
	}))
	if err == nil || !strings.Contains(err.Error(), "notify.discord.webhook_secret") {
		t.Errorf("err = %v, want it to name notify.discord.webhook_secret", err)
	}
}
