// Package labs holds the intentionally vulnerable OTP/2FA challenges.
//
// Every handler in this package is deliberately insecure at the low, medium
// and high levels, and is corrected at the "impossible" level. The code is
// teaching material. Do not reuse it in real systems.
package labs

import (
	"fmt"
	"html"
	"net/http"
	"sort"
)

// Levels, in order of increasing difficulty.
const (
	Low        = "low"
	Medium     = "medium"
	High       = "high"
	Impossible = "impossible"
)

// Env is the surface the platform exposes to a lab. The platform implements
// it; labs never import the platform package, which keeps the dependency
// one-directional.
type Env interface {
	// PlayerID returns the authenticated player for this request.
	PlayerID(r *http.Request) int64

	// Level returns the difficulty the player selected for this lab.
	Level(playerID int64, lab string) string
	SetLevel(playerID int64, lab, level string)

	// Per-(player,lab,level) key/value scratch state.
	Get(playerID int64, lab, level, key string) (string, bool)
	Set(playerID int64, lab, level, key, value string)
	Del(playerID int64, lab, level, key string)

	// ResetLab clears all state and delivered messages for one lab.
	ResetLab(playerID int64, lab string)

	// Deliver writes an OTP/magic-link message to the player's fake inbox.
	Deliver(playerID int64, channel, recipient, subject, body string)

	// Flag returns the per-player flag for a solved lab+level.
	Flag(playerID int64, lab, level string) string
}

// Lab describes one challenge and its handler.
type Lab struct {
	ID      string
	Title   string
	Summary string
	Levels  []string
	Hints   map[string][]string // level -> ordered hints
	Source  map[string]string   // level -> handler source shown in the viewer
	// New builds the HTTP handler for this lab. Subpaths are relative to
	// /lab/{ID}; the root path "/" is the lab landing page.
	New func(env Env) http.Handler
}

var registry []Lab

// Register adds a lab to the global registry. Called from each lab's init.
func Register(l Lab) { registry = append(registry, l) }

// All returns the registered labs sorted by ID.
func All() []Lab {
	out := make([]Lab, len(registry))
	copy(out, registry)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Get returns a lab by ID.
func Get(id string) (Lab, bool) {
	for _, l := range registry {
		if l.ID == id {
			return l, true
		}
	}
	return Lab{}, false
}

// Points is the score awarded for solving a lab at a given level.
func Points(level string) int {
	switch level {
	case Low:
		return 100
	case Medium:
		return 200
	case High:
		return 300
	default:
		return 0 // impossible has no flag
	}
}

// Page wraps body HTML in the shared lab layout.
func Page(w http.ResponseWriter, labID, title, level, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><html lang="en"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s</title><link rel="stylesheet" href="/static/style.css"></head>
<body><div class="wrap"><nav class="labnav">
<a href="/dashboard">&larr; Dashboard</a>
<span class="pill">%s</span>
<span class="pill level-%s">%s</span>
<a href="/lab/%s/">Lab home</a>
<a href="/source?lab=%s&amp;level=%s">Source</a>
<a href="/inbox">Inbox</a>
</nav><h1>%s</h1>%s%s</div></body></html>`,
		html.EscapeString(title), html.EscapeString(labID),
		html.EscapeString(level), html.EscapeString(level),
		labID, labID, level, html.EscapeString(title), ScenarioBanner(labID), body)
}

// LevelPicker renders the difficulty selector form for a lab landing page.
func LevelPicker(labID, current string) string {
	s := `<form method="post" action="/lab/` + labID + `/level" class="levels">`
	for _, lv := range []string{Low, Medium, High, Impossible} {
		sel := ""
		if lv == current {
			sel = " checked"
		}
		s += fmt.Sprintf(`<label class="level-%s"><input type="radio" name="level" value="%s"%s> %s</label>`, lv, lv, sel, lv)
	}
	s += `<button type="submit">Set level</button></form>`
	return s
}

// E escapes a string for safe HTML output.
func E(s string) string { return html.EscapeString(s) }
