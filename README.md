# releaser

A CLI and companion GitHub Action to automate project releases on GitHub.

The CLI is a single binary (`releaser`) with four subcommands:

| Command | Purpose |
|---|---|
| `releaser init` | Gather project information and write the configuration file at the repository root |
| `releaser config get/set` | Inspect or modify scalar configuration values |
| `releaser config add/rm/list` | Manage entries in list-valued fields (artifacts, targets, version locations) |
| `releaser generate` | Generate the GitHub Actions workflows that drive the release process |
| `releaser release [--dry-run]` | Cut a release. Interactive locally, non-interactive in CI. Idempotent on retry |

## Release model

- Every commit on the default branch since the last release belongs to a pending release.
- A single open pull request tracks the pending release: it bumps the project version in the configured locations and carries the draft release notes.
- Merging the pending-release PR makes the same workflow publish the release: tag, GitHub release, build, asset upload.
- The first commit on the default branch after a release re-opens a new pending-release PR.
- Versions are computed from conventional commits (with a configurable mapping of commit types to bump levels). Manual releases accept user input.
- All steps of the release workflow are idempotent: re-running a failed release only performs what is missing.

A single generated workflow (`.github/workflows/releaser.yml` by default) drives both halves. On every push to the default branch — and on `workflow_dispatch` — a first step inspects the head commit and runs either `releaser release prepare` or `releaser release publish`. The detection signal is the head commit message: a `chore(release): prepare vX.Y.Z` prefix or a default merge-commit `from <owner>/<release-branch>` substring routes to publish; everything else routes to prepare. `workflow_dispatch` exposes a `mode` input (`auto` / `prepare` / `publish`) to override auto-detection when needed.

The workflow pins the action ref it consumes (`uses: bombfork/releaser@<commit-sha> # vX.Y.Z`). Releaser's own workflows and the templates it generates pin every `uses:` reference to a commit SHA — with the tag in a trailing comment — to reduce the blast radius of upstream action compromises. The action-version line is intentionally not in `adapter.version.locations`, because bumping it as part of the release PR would have the next release try to consume itself before publishing. After each release ships, bump the SHA (and comment) by hand to the just-released tag.

## Requirements

- **CI**: nothing beyond the generated workflow and a **GitHub App**
  installed on the repository with `contents: write` and
  `pull-requests: write` permissions. The workflow reads the App
  credentials from a repo/org variable pair and a secret (default
  names: `RELEASER_APP_ID`, `RELEASER_APP_INSTALLATION_ID`,
  `RELEASER_APP_PRIVATE_KEY`).
- **Local**: `git` and the `gh` CLI, logged in (`gh auth login`). The
  GitHub token comes from `gh auth token` — no token env vars needed.
  Pushes use your normal git credentials (SSH keys or credential
  helper; `gh` commonly serves as the HTTPS credential helper).

## Authentication

GitHub App is the only supported auth mode (`release.auth.mode:
github_app`). The configuration stores only the *names* of the
workflow variables/secret carrying the credentials — never the values.

Token/PAT auth was removed in v0.14.0: GitHub never signs API-created
commits made with a PAT, so on repositories requiring signed commits
the release PR could never be merged.

### Commit signing & attribution

Two execution domains, two identities — both doing what you'd expect:

- **CI** (`GITHUB_ACTIONS=true`): commits are created through GitHub's
  Git Data API with the App installation token, with author/committer
  omitted. GitHub then attributes the commit to `<app-slug>[bot]` and
  signs it with its own key — the commit shows **Verified**, and
  branch protection requiring signed commits accepts the
  pending-release PR with no extra configuration. (This behavior is
  not in GitHub's official docs but is widely relied upon; see
  [community discussion #50055](https://github.com/orgs/community/discussions/50055).)
- **Local**: commits go through your own `git` in a temporary
  worktree. They carry your identity, are signed if and only if your
  git config signs (`commit.gpgsign` / `gpg.format`), and run your
  hooks; the push uses your normal credentials. In short: exactly what
  a manual `git commit && git push` would have produced.

### Migrating from v0.13

`release.auth.mode: token`, `release.auth.token`, and
`release.bot_identity` are gone. In `.github/releaser.yaml`, switch to
`mode: github_app` with an `app:` block, delete the removed keys, and
re-run `releaser generate`. Repositories consuming the action must
regenerate their workflow after upgrading — the old one passes a
`token` input that no longer exists.

## Installation

```bash
mise use github:bombfork/releaser
```

## GitHub Action

This repository also ships a composite action that downloads the matching released binary and invokes it from a workflow. Action and CLI share a single release; the action ref and the binary version are always the same.

### Keeping the pinned version current

Nothing bumps the pin in a repository that uses releaser: it keeps running the version that generated its workflow until someone updates it. To move to a newer release:

1. Upgrade the CLI: `mise use github:bombfork/releaser@latest`.
2. Run `releaser generate` at the repository root.
3. Commit the regenerated workflow.

Do not edit the pin by hand. It has two halves that must match — the `uses: bombfork/releaser@<commit-sha> # vX.Y.Z` ref and the `version: vX.Y.Z` input next to it — and a new release can change the rest of the workflow too. Dependabot and Renovate only bump the `uses:` SHA, which leaves the action downloading the old binary; do not let them manage this line.

To make an outdated pin visible, `releaser release prepare` and `releaser release publish` compare their own version with the latest bombfork/releaser release:

- When a newer release exists, the run emits a warning — a `::warning::` annotation on the workflow run in CI, a line on stderr locally.
- When the run also fails, the error message ends with the running and the latest version, since the failure may already be fixed upstream.

The check is best-effort: if the latest release cannot be determined within a few seconds, the run proceeds without it.

### Outputs

| Output | |
|---|---|
| `published` | `true` when the run published something: `release publish` created the release, or attached the assets a previous run had left missing. Empty otherwise: for `release prepare`, for a dry run, and when the release was already complete, so that running the workflow again does not report the release twice |
| `tag`, `release-url` | the release, when `published` is `true` |
| `pull-request` | URL of the pending-release pull request `release prepare` left open; empty when there is none, and for a dry run |

A failed run sets none of them.

### Announcements

The generated workflow is not edited by hand, so the announcements are asked for in the configuration. With a `notify` block, `releaser generate` adds the steps that announce on Discord what releaser did, with [notifier](https://github.com/bombfork/notifier):

```yaml
notify:
  discord:
    webhook_secret: DISCORD_WEBHOOK
```

`webhook_secret` is the name of a workflow secret that holds the URL of a Discord webhook, not the URL: anything that is not a name is refused. Two steps are added after releaser:

- a published release is announced, with a link to it. An announcement that does not get through leaves the run green: the release is out;
- a failed run is announced, with a link to it. Not for a dry run.

Nothing about the announcements keeps releaser from running. When the secret is not set, or is not a Discord webhook URL, the release is prepared and published all the same: the announcing step shows as failed in a run that stays green, and nothing reaches Discord.

Without the block the workflow is what it was, and nothing is announced. The notifier action is pinned to a commit by releaser, and moves when a newer releaser generates the workflow again.

## Scope of v1

Single-project repositories only. The user provides:

- the build command or script that produces the release artifacts,
- one or more globs describing which artifact files to attach to the release (the union of matches is uploaded; duplicates are deduplicated),
- the list of (file path, regex) locations where the project version string lives,
- optionally, custom commit-type → bump-level overrides.

The `artifacts` field is a YAML sequence:

```yaml
adapter:
  type: go
  build:
    command: ./scripts/package.sh
    artifacts:
      - dist/releaser_*.tar.gz
      - dist/checksums.txt
```

Monorepos and stack-specific autodetection adapters are future work.
