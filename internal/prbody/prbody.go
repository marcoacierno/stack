// Package prbody renders and maintains the stack-navigation block inside a
// GitHub PR description. All functions are pure string transforms so they are
// trivially testable.
package prbody

import (
	"fmt"
	"strings"
)

const (
	startMarker = "<!-- stack-nav:start -->"
	endMarker   = "<!-- stack-nav:end -->"
)

// Entry is one branch/PR in the stack, ordered top-to-bottom by the caller.
type Entry struct {
	Branch  string
	PR      int // 0 when no PR exists yet
	Current bool
}

// Render builds the navigation block (including markers) for the given stack.
// The result has no trailing newline so that Replace stays idempotent.
func Render(entries []Entry) string {
	var b strings.Builder
	b.WriteString(startMarker + "\n")
	b.WriteString("**Stack** (top to bottom):\n")
	for _, e := range entries {
		desc := e.Branch
		if e.PR > 0 {
			desc = fmt.Sprintf("#%d %s", e.PR, e.Branch)
		}
		line := "- " + desc
		if e.Current {
			line += "  ⬅ this PR"
		}
		b.WriteString(line + "\n")
	}
	b.WriteString(endMarker)
	return b.String()
}

// Replace inserts block into body, replacing any existing nav block. If no block
// is present it is appended. Applying Replace twice with the same block yields
// the same result.
func Replace(body, block string) string {
	s := strings.Index(body, startMarker)
	e := strings.Index(body, endMarker)
	if s >= 0 && e >= s {
		return body[:s] + block + body[e+len(endMarker):]
	}
	trimmed := strings.TrimRight(body, "\n")
	if trimmed == "" {
		return block + "\n"
	}
	return trimmed + "\n\n" + block + "\n"
}
