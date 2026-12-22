#!/usr/bin/env bash
# Re-pins a repository's generated releaser workflow to the version of
# the releaser binary in use, by re-running `releaser generate` in a
# fresh clone and opening a pull request.
#
# Usage: pin-consumer.sh [--dry-run] <owner/repo>
#
# RELEASER_BIN selects the binary (default: releaser on PATH). It must
# be a released build: its version becomes the pin.
# --dry-run stops after printing the diff; nothing is pushed.
set -euo pipefail

dry_run=false
if [[ "${1:-}" == "--dry-run" ]]; then
  dry_run=true
  shift
fi
repo="${1:?usage: pin-consumer.sh [--dry-run] <owner/repo>}"
bin="${RELEASER_BIN:-releaser}"

version="v$("${bin}" --version | head -n1 | awk '{print $3}')"
if [[ ! "${version}" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "releaser binary reports ${version}, not a released version" >&2
  exit 1
fi

workdir="$(mktemp -d)"
trap 'rm -rf "${workdir}"' EXIT

gh repo clone "${repo}" "${workdir}" -- --quiet --depth 1
"${bin}" generate --repo-root "${workdir}"

if [[ -z "$(git -C "${workdir}" status --porcelain)" ]]; then
  echo "${repo}: already pinned to ${version}, nothing to do"
  exit 0
fi

git -C "${workdir}" status --short
git -C "${workdir}" --no-pager diff

if "${dry_run}"; then
  exit 0
fi

branch="releaser/pin-${version}"
title="chore(workflows): pin releaser action to ${version}"
git -C "${workdir}" switch --quiet -c "${branch}"
git -C "${workdir}" add --all
git -C "${workdir}" commit --quiet -m "${title}"
git -C "${workdir}" push --quiet -u origin "${branch}"
gh pr create --repo "${repo}" --head "${branch}" --title "${title}" \
  --body "Regenerated with \`releaser generate\` from the ${version} binary, so the \`uses:\` commit SHA and the \`version:\` input move together."
