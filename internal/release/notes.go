package release

import (
	"fmt"
	"regexp"
	"strings"
)

// depsType is the conventional-commit type routed to the Dependencies
// section, whose commit bodies are rendered under their bullet.
const depsType = "deps"

// maxInlineBodyLines is the number of body lines rendered directly under a
// bullet. Longer bodies are folded into a <details> block.
const maxInlineBodyLines = 10

// listItemRe matches a markdown list item. Capture groups: 1=indentation,
// 2=item text.
var listItemRe = regexp.MustCompile(`^([ \t]*)[-*+][ \t]+(\S.*)$`)

// FormatReleaseNotes renders a markdown-formatted changelog from the
// commits in plan, grouped into Breaking changes / Features / Bug fixes /
// Dependencies / Other changes. Multi-parent merge commits are skipped.
// Returns the empty string if no commits remain after filtering.
//
// Commits of type deps carry the list items of their body under their
// bullet, in whichever section they land.
//
// The output is suitable for both the pending-release PR body and (later)
// the GitHub release body.
func FormatReleaseNotes(plan *Plan) string {
	if plan == nil {
		return ""
	}
	var breaking, features, fixes, deps, other []ParsedCommit
	for _, c := range plan.Commits {
		if c.ParentCount >= 2 {
			continue
		}
		switch {
		case c.Breaking:
			breaking = append(breaking, c)
		case c.Type == "feat":
			features = append(features, c)
		case c.Type == "fix":
			fixes = append(fixes, c)
		case c.Type == depsType:
			deps = append(deps, c)
		default:
			other = append(other, c)
		}
	}

	var b strings.Builder
	writeNotesSection(&b, "Breaking changes", breaking)
	writeNotesSection(&b, "Features", features)
	writeNotesSection(&b, "Bug fixes", fixes)
	writeNotesSection(&b, "Dependencies", deps)
	writeNotesSection(&b, "Other changes", other)
	return strings.TrimRight(b.String(), "\n")
}

func writeNotesSection(b *strings.Builder, title string, commits []ParsedCommit) {
	if len(commits) == 0 {
		return
	}
	fmt.Fprintf(b, "### %s\n\n", title)
	for _, c := range commits {
		fmt.Fprintf(b, "- %s (%s)\n", c.Subject, shortHash(c.Hash))
		if c.Type == depsType {
			writeBodyList(b, c.Body)
		}
	}
	b.WriteString("\n")
}

// writeBodyList renders the list items of a commit body as a sub-list of
// the bullet just written.
func writeBodyList(b *strings.Builder, body string) {
	lines, items := bodyListLines(body)
	if len(lines) == 0 {
		return
	}
	folded := len(lines) > maxInlineBodyLines
	if folded {
		// The blank lines are what makes the nested list render as markdown
		// inside the HTML block.
		fmt.Fprintf(b, "  <details>\n  <summary>%d updates</summary>\n\n", items)
	}
	for _, l := range lines {
		fmt.Fprintf(b, "  %s\n", l)
	}
	if folded {
		b.WriteString("\n  </details>\n")
	}
}

// bodyListLines extracts the markdown list from a commit body: list items,
// plus the indented lines continuing them. Everything else (prose, trailers)
// is dropped. Items are normalized to the "-" marker and keep their
// indentation, so nesting survives. It also returns the number of items.
func bodyListLines(body string) (lines []string, items int) {
	inItem := false
	for _, raw := range strings.Split(body, "\n") {
		line := strings.TrimRight(raw, " \t\r")
		if m := listItemRe.FindStringSubmatch(line); m != nil {
			lines = append(lines, m[1]+"- "+m[2])
			items++
			inItem = true
			continue
		}
		continuation := inItem && line != "" && (line[0] == ' ' || line[0] == '\t')
		if continuation {
			lines = append(lines, line)
			continue
		}
		inItem = false
	}
	return lines, items
}
