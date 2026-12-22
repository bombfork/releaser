package release_test

import (
	"strings"
	"testing"

	"github.com/bombfork/releaser/internal/config"
	"github.com/bombfork/releaser/internal/release"
)

func TestFormatReleaseNotes_GroupsByCategory(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "aaaaaaaaaa", Subject: "feat: add foo"}, Type: "feat", Bump: config.BumpMinor},
			{Commit: release.Commit{Hash: "bbbbbbbbbb", Subject: "fix: small bug"}, Type: "fix", Bump: config.BumpPatch},
			{Commit: release.Commit{Hash: "cccccccccc", Subject: "feat!: drop old api"}, Type: "feat", Breaking: true, Bump: config.BumpMajor},
			{Commit: release.Commit{Hash: "dddddddddd", Subject: "chore: tidy"}, Type: "chore"},
		},
	}
	got := release.FormatReleaseNotes(plan)
	wantSections := []string{
		"### Breaking changes",
		"### Features",
		"### Bug fixes",
		"### Other changes",
	}
	for _, s := range wantSections {
		if !strings.Contains(got, s) {
			t.Errorf("missing section %q:\n%s", s, got)
		}
	}
	// Breaking comes before Features (and features before fixes, etc.).
	posBreaking := strings.Index(got, "### Breaking changes")
	posFeatures := strings.Index(got, "### Features")
	posFixes := strings.Index(got, "### Bug fixes")
	posOther := strings.Index(got, "### Other changes")
	if posBreaking >= posFeatures || posFeatures >= posFixes || posFixes >= posOther {
		t.Errorf("sections out of order:\n%s", got)
	}
}

func TestFormatReleaseNotes_BreakingFeatGoesToBreakingNotFeatures(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "feat!: drop old api"}, Type: "feat", Breaking: true, Bump: config.BumpMajor},
		},
	}
	got := release.FormatReleaseNotes(plan)
	if !strings.Contains(got, "### Breaking changes") {
		t.Errorf("missing Breaking changes section:\n%s", got)
	}
	if strings.Contains(got, "### Features") {
		t.Errorf("Features section should be omitted when its only commit is breaking:\n%s", got)
	}
}

func TestFormatReleaseNotes_OmitsEmptySections(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "feat: only feature"}, Type: "feat", Bump: config.BumpMinor},
		},
	}
	got := release.FormatReleaseNotes(plan)
	if !strings.Contains(got, "### Features") {
		t.Errorf("missing Features:\n%s", got)
	}
	for _, s := range []string{"### Breaking changes", "### Bug fixes", "### Other changes"} {
		if strings.Contains(got, s) {
			t.Errorf("unexpected section %q:\n%s", s, got)
		}
	}
}

func TestFormatReleaseNotes_IncludesShortHashAndSubject(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abcdef1234567890", Subject: "feat: add foo"}, Type: "feat", Bump: config.BumpMinor},
		},
	}
	got := release.FormatReleaseNotes(plan)
	if !strings.Contains(got, "feat: add foo") {
		t.Errorf("missing subject:\n%s", got)
	}
	if !strings.Contains(got, "abcdef1") {
		t.Errorf("missing short hash:\n%s", got)
	}
	if strings.Contains(got, "abcdef1234567890") {
		t.Errorf("full hash leaked into output:\n%s", got)
	}
}

func TestFormatReleaseNotes_SkipsMergeCommits(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "Merge branch foo", ParentCount: 2}},
			{Commit: release.Commit{Hash: "def1234567", Subject: "feat: kept"}, Type: "feat", Bump: config.BumpMinor},
		},
	}
	got := release.FormatReleaseNotes(plan)
	if strings.Contains(got, "Merge branch foo") {
		t.Errorf("merge commit leaked into notes:\n%s", got)
	}
	if !strings.Contains(got, "feat: kept") {
		t.Errorf("missing kept commit:\n%s", got)
	}
}

func TestFormatReleaseNotes_EmptyPlanReturnsEmptyString(t *testing.T) {
	if got := release.FormatReleaseNotes(&release.Plan{}); got != "" {
		t.Errorf("got %q, want empty", got)
	}
	if got := release.FormatReleaseNotes(nil); got != "" {
		t.Errorf("nil plan: got %q, want empty", got)
	}
}

func TestFormatReleaseNotes_DepsGetTheirOwnSection(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "aaaaaaaaaa", Subject: "fix: small bug"}, Type: "fix", Bump: config.BumpPatch},
			{Commit: release.Commit{Hash: "bbbbbbbbbb", Subject: "deps(go): bump go deps"}, Type: "deps", Scope: "go", Bump: config.BumpPatch},
			{Commit: release.Commit{Hash: "cccccccccc", Subject: "chore: tidy"}, Type: "chore"},
		},
	}
	got := release.FormatReleaseNotes(plan)
	posFixes := strings.Index(got, "### Bug fixes")
	posDeps := strings.Index(got, "### Dependencies")
	posOther := strings.Index(got, "### Other changes")
	if posDeps < 0 || posFixes >= posDeps || posDeps >= posOther {
		t.Fatalf("Dependencies section missing or out of order:\n%s", got)
	}
	if strings.Contains(got[posOther:], "deps(go)") {
		t.Errorf("deps commit leaked into Other changes:\n%s", got)
	}
}

func TestFormatReleaseNotes_RendersDepsBodyListUnderBullet(t *testing.T) {
	body := "Weekly bump.\n\n" +
		"- github.com/spf13/cobra 1.9.1 -> 1.10.0\n" +
		"* golang.org/x/sys 0.30.0 -> 0.31.0\n" +
		"  wrapped continuation\n" +
		"\n" +
		"Signed-off-by: Bot <bot@example.com>\n" +
		"Co-authored-by: Someone <someone@example.com>\n"
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "deps(go): bump go deps", Body: body}, Type: "deps", Bump: config.BumpPatch},
		},
	}
	want := "### Dependencies\n\n" +
		"- deps(go): bump go deps (abc1234)\n" +
		"  - github.com/spf13/cobra 1.9.1 -> 1.10.0\n" +
		"  - golang.org/x/sys 0.30.0 -> 0.31.0\n" +
		"    wrapped continuation"
	if got := release.FormatReleaseNotes(plan); got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestFormatReleaseNotes_DepsWithoutBodyListIsPlainBullet(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "deps: bump all", Body: "Just prose.\n\nSigned-off-by: Bot <bot@example.com>"}, Type: "deps"},
		},
	}
	want := "### Dependencies\n\n- deps: bump all (abc1234)"
	if got := release.FormatReleaseNotes(plan); got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestFormatReleaseNotes_BodyIgnoredOutsideDeps(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "feat: add foo", Body: "- detail one\n- detail two"}, Type: "feat", Bump: config.BumpMinor},
		},
	}
	if got := release.FormatReleaseNotes(plan); strings.Contains(got, "detail") {
		t.Errorf("body of a non-deps commit leaked into notes:\n%s", got)
	}
}

func TestFormatReleaseNotes_BreakingDepsKeepsBodyList(t *testing.T) {
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "abc1234567", Subject: "deps!: bump foo", Body: "- foo 1.0.0 -> 2.0.0"}, Type: "deps", Breaking: true, Bump: config.BumpMajor},
		},
	}
	want := "### Breaking changes\n\n- deps!: bump foo (abc1234)\n  - foo 1.0.0 -> 2.0.0"
	if got := release.FormatReleaseNotes(plan); got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestFormatReleaseNotes_FoldsLongDepsBody(t *testing.T) {
	item := "- example.com/mod 1.0.0 -> 1.1.0\n"
	plan := &release.Plan{
		Commits: []release.ParsedCommit{
			{Commit: release.Commit{Hash: "aaaaaaaaaa", Subject: "deps(go): short", Body: strings.Repeat(item, 10)}, Type: "deps"},
			{Commit: release.Commit{Hash: "bbbbbbbbbb", Subject: "deps(go): long", Body: strings.Repeat(item, 11)}, Type: "deps"},
		},
	}
	got := release.FormatReleaseNotes(plan)
	long := strings.Index(got, "deps(go): long")
	if strings.Contains(got[:long], "<details>") {
		t.Errorf("body at the limit should stay inline:\n%s", got)
	}
	wantTail := "- deps(go): long (bbbbbbb)\n" +
		"  <details>\n" +
		"  <summary>11 updates</summary>\n\n" +
		strings.Repeat("  - example.com/mod 1.0.0 -> 1.1.0\n", 11) +
		"\n  </details>"
	if !strings.HasSuffix(got, wantTail) {
		t.Errorf("long body not folded as expected:\n%s", got)
	}
}
