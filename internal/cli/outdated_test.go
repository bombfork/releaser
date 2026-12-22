package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func fixedLookup(tag string, err error) latestReleaseLookup {
	return func(context.Context) (string, error) { return tag, err }
}

func TestNewerRelease(t *testing.T) {
	failing := fixedLookup("", errors.New("rate limited"))
	cases := []struct {
		name    string
		current string
		lookups []latestReleaseLookup
		want    string
		wantOK  bool
	}{
		{"behind", "0.13.0", []latestReleaseLookup{fixedLookup("v0.14.1", nil)}, "0.14.1", true},
		{"behind with v prefix", "v0.13.0", []latestReleaseLookup{fixedLookup("v0.14.1", nil)}, "0.14.1", true},
		{"up to date", "0.14.1", []latestReleaseLookup{fixedLookup("v0.14.1", nil)}, "", false},
		{"ahead of latest", "0.15.0", []latestReleaseLookup{fixedLookup("v0.14.1", nil)}, "", false},
		{"dev build", "dev", []latestReleaseLookup{fixedLookup("v0.14.1", nil)}, "", false},
		{"snapshot build", "0.13.0-snapshot", []latestReleaseLookup{fixedLookup("v0.14.1", nil)}, "", false},
		{"lookup fails", "0.13.0", []latestReleaseLookup{failing}, "", false},
		{"falls back to next lookup", "0.13.0", []latestReleaseLookup{failing, fixedLookup("v0.14.1", nil)}, "0.14.1", true},
		{"unparseable tag", "0.13.0", []latestReleaseLookup{fixedLookup("nightly", nil)}, "", false},
		{"no lookups", "0.13.0", nil, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got, ok := newerRelease(context.Background(), c.current, c.lookups...)
			if ok != c.wantOK {
				t.Fatalf("ok: got %v, want %v", ok, c.wantOK)
			}
			if ok && got.String() != c.want {
				t.Errorf("latest: got %q, want %q", got, c.want)
			}
		})
	}
}

func TestNewerRelease_SkipsLookupForNonReleaseBuild(t *testing.T) {
	called := false
	lookup := func(context.Context) (string, error) {
		called = true
		return "v9.9.9", nil
	}
	if _, _, ok := newerRelease(context.Background(), "dev", lookup); ok || called {
		t.Errorf("dev build: ok=%v called=%v, want neither", ok, called)
	}
}

func TestReportOutdated_CIEmitsWarningAnnotation(t *testing.T) {
	var stderr bytes.Buffer
	err := reportOutdated(context.Background(), &stderr, true, "0.13.0", nil, fixedLookup("v0.14.1", nil))
	if err != nil {
		t.Fatalf("successful run must stay successful, got %v", err)
	}
	out := stderr.String()
	if !strings.HasPrefix(out, "::warning title=releaser v0.13.0 is outdated::") {
		t.Errorf("missing warning annotation:\n%s", out)
	}
	if !strings.Contains(out, "v0.14.1") || !strings.Contains(out, upgradeDocURL) {
		t.Errorf("annotation should name the latest release and the upgrade doc:\n%s", out)
	}
	if strings.Count(out, "\n") != 1 {
		t.Errorf("annotation must be a single line:\n%q", out)
	}
}

func TestReportOutdated_LocalPrintsPlainWarning(t *testing.T) {
	var stderr bytes.Buffer
	if err := reportOutdated(context.Background(), &stderr, false, "0.13.0", nil, fixedLookup("v0.14.1", nil)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := stderr.String()
	if !strings.HasPrefix(out, "Warning: releaser v0.13.0 is outdated; v0.14.1 is available") {
		t.Errorf("unexpected local warning:\n%s", out)
	}
}

func TestReportOutdated_FailureGetsUpgradeHint(t *testing.T) {
	runErr := errors.New("422 Reference does not exist")
	var stderr bytes.Buffer
	err := reportOutdated(context.Background(), &stderr, true, "0.13.0", runErr, fixedLookup("v0.14.1", nil))
	if !errors.Is(err, runErr) {
		t.Fatalf("original error must stay in the chain, got %v", err)
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, runErr.Error()) {
		t.Errorf("original message must come first:\n%s", msg)
	}
	if !strings.Contains(msg, "This is releaser v0.13.0; v0.14.1 is available") {
		t.Errorf("missing upgrade hint:\n%s", msg)
	}
}

func TestReportOutdated_SilentWhenNotBehind(t *testing.T) {
	runErr := errors.New("boom")
	cases := []struct {
		name   string
		lookup latestReleaseLookup
	}{
		{"up to date", fixedLookup("v0.14.1", nil)},
		{"lookup fails", fixedLookup("", errors.New("offline"))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stderr bytes.Buffer
			err := reportOutdated(context.Background(), &stderr, true, "0.14.1", runErr, c.lookup)
			if err != runErr {
				t.Errorf("error must be returned untouched, got %v", err)
			}
			if stderr.Len() != 0 {
				t.Errorf("expected no output, got:\n%s", stderr.String())
			}
		})
	}
}
