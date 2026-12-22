package cli

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/bombfork/releaser/internal/github"
	"github.com/bombfork/releaser/internal/release"
)

// upgradeDocURL points at the README section explaining how to move a
// repository to a newer releaser.
const upgradeDocURL = "https://github.com/bombfork/releaser#keeping-the-pinned-version-current"

// outdatedCheckTimeout bounds the whole latest-release lookup so an
// unreachable API cannot noticeably delay a run.
const outdatedCheckTimeout = 5 * time.Second

// latestReleaseLookup returns the tag of the latest bombfork/releaser
// release.
type latestReleaseLookup func(ctx context.Context) (string, error)

func clientLatestReleaseLookup(c *github.Client) latestReleaseLookup {
	return func(ctx context.Context) (string, error) {
		r, err := c.GetLatestRelease(ctx, "bombfork", "releaser")
		if err != nil {
			return "", err
		}
		return r.Tag, nil
	}
}

// withOutdatedNotice reports a newer releaser release, if any, after a
// release command ran, and returns runErr — extended with an upgrade
// hint when the command failed on an outdated version.
//
// The lookup is best-effort: any failure to determine the latest
// release leaves runErr untouched and prints nothing. client may be nil
// when the command failed before authenticating.
func withOutdatedNotice(ctx context.Context, stderr io.Writer, client *github.Client, runErr error) error {
	// The anonymous lookup comes last: its rate limit is per IP, which
	// shared CI runners exhaust quickly.
	var lookups []latestReleaseLookup
	if client != nil {
		lookups = append(lookups, clientLatestReleaseLookup(client))
	}
	lookups = append(lookups, clientLatestReleaseLookup(github.NewClient(nil)))

	ctx, cancel := context.WithTimeout(ctx, outdatedCheckTimeout)
	defer cancel()
	return reportOutdated(ctx, stderr, release.IsCIMode(), Version, runErr, lookups...)
}

func reportOutdated(ctx context.Context, stderr io.Writer, ci bool, current string, runErr error, lookups ...latestReleaseLookup) error {
	cur, latest, ok := newerRelease(ctx, current, lookups...)
	if !ok {
		return runErr
	}
	// Warning output is best-effort; it must not change the command's outcome.
	if ci {
		_, _ = fmt.Fprintf(stderr, "::warning title=releaser v%s is outdated::releaser v%s is available. Update the pinned version: %s\n", cur, latest, upgradeDocURL)
	} else {
		_, _ = fmt.Fprintf(stderr, "Warning: releaser v%s is outdated; v%s is available. See %s\n", cur, latest, upgradeDocURL)
	}
	if runErr == nil {
		return nil
	}
	return fmt.Errorf("%w\n\nThis is releaser v%s; v%s is available and may already fix this failure. See %s", runErr, cur, latest, upgradeDocURL)
}

// newerRelease returns the parsed current version and the latest
// release when the latter is strictly newer. Lookups are tried in order
// until one succeeds. It reports false when current is not a release
// version (dev or snapshot builds) or when no lookup yields a parseable
// tag.
func newerRelease(ctx context.Context, current string, lookups ...latestReleaseLookup) (cur, latest release.Semver, ok bool) {
	cur, err := release.ParseSemver(current)
	if err != nil {
		return release.Semver{}, release.Semver{}, false
	}
	for _, lookup := range lookups {
		tag, err := lookup(ctx)
		if err != nil {
			continue
		}
		latest, err := release.ParseSemver(tag)
		if err != nil {
			return release.Semver{}, release.Semver{}, false
		}
		return cur, latest, latest.Greater(cur)
	}
	return release.Semver{}, release.Semver{}, false
}
