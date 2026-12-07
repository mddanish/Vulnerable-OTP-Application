package labs

import (
	"fmt"
	"net/http"

	"vulnotp/internal/otp"
)

// L-14 — Disable 2FA without re-authentication (CSRF).
//
// Turning off 2FA is a sensitive action. It must require an unpredictable CSRF
// token and re-authentication. Each vulnerable level drops that protection.

const l14StaticToken = "static-csrf-token" // predictable; disclosed in source

func init() {
	Register(Lab{
		ID:      "14",
		Title:   "L-14 Disable 2FA via CSRF",
		Summary: "Turn off the victim's 2FA without re-auth: via GET, via tokenless POST, or with a predictable token.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"A state change over GET is trivially CSRF-able.", "GET /lab/14/disable turns 2FA off."},
			Medium:     {"POST, but no CSRF token and no re-auth.", "POST /lab/14/disable with no token works from anywhere."},
			High:       {"There is a CSRF token, but it never changes.", "It is 'static-csrf-token'. POST it to /lab/14/disable."},
			Impossible: {"Unpredictable per-session token plus re-authentication are required."},
		},
		Source: map[string]string{
			Low:        `mux.HandleFunc("GET /disable", ...) // state change on GET`,
			Medium:     `// POST /disable: no token, no re-auth check`,
			High:       `if token==l14StaticToken {disable()} // predictable token`,
			Impossible: `if token==session.csrf && reauth(pw) {disable()}`,
		},
		New: newLab14,
	})
}

func newLab14(env Env) http.Handler {
	const id = "14"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	ensure := func(pid int64, lv string) {
		if _, ok := env.Get(pid, id, lv, "2fa"); !ok {
			env.Set(pid, id, lv, "2fa", "on")
		}
		if lv == Impossible {
			if _, ok := env.Get(pid, id, lv, "csrf"); !ok {
				env.Set(pid, id, lv, "csrf", otp.RandomSecret(10))
			}
		}
	}

	status := func(pid int64, lv string) string {
		v, _ := env.Get(pid, id, lv, "2fa")
		return v
	}

	win := func(w http.ResponseWriter, pid int64, lv string) {
		env.Set(pid, id, lv, "2fa", "off")
		if lv == Impossible {
			Page(w, id, "L-14 — Result", lv, `<p class="good">2FA disabled — but only with the per-session token and re-auth. No flag.</p>`)
			return
		}
		Page(w, id, "L-14 — Result", lv, `<p class="good">2FA disabled without proper authorization.</p>`+flagBox(env.Flag(pid, id, lv)))
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		ensure(pid, lv)
		extra := ""
		if lv == Impossible {
			csrf, _ := env.Get(pid, id, lv, "csrf")
			extra = fmt.Sprintf(`<p>Session CSRF token: <code>%s</code> (re-auth password: <code>hunter2</code>)</p>`, csrf)
		}
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>2FA is currently: <strong>%s</strong>. Disable it without authorization. Endpoint: <code>/lab/%s/disable</code>. Status: <a href="/lab/%s/status">/status</a>.</p>
%s%s
%s`, E(labSummary(id)), status(pid, lv), id, id, extra, LevelPicker(id, lv), resetBtn(id))
		Page(w, id, "L-14 Disable 2FA via CSRF", lv, body)
	})

	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		ensure(pid, lv)
		Page(w, id, "L-14 — Status", lv, fmt.Sprintf(`<p>2FA: <strong>%s</strong></p>`, status(pid, lv)))
	})

	// Low: state change on GET.
	mux.HandleFunc("GET /disable", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		ensure(pid, lv)
		if lv == Low {
			win(w, pid, lv)
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})

	// Medium/High/Impossible: POST.
	mux.HandleFunc("POST /disable", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		ensure(pid, lv)
		switch lv {
		case Medium:
			win(w, pid, lv) // BUG: no token, no re-auth
		case High:
			if r.FormValue("csrf") == l14StaticToken { // BUG: predictable token
				win(w, pid, lv)
				return
			}
			Page(w, id, "L-14 — Result", lv, `<p class="bad">Missing or wrong CSRF token.</p>`)
		case Impossible:
			csrf, _ := env.Get(pid, id, lv, "csrf")
			if r.FormValue("csrf") == csrf && r.FormValue("password") == "hunter2" {
				win(w, pid, lv)
				return
			}
			Page(w, id, "L-14 — Result", lv, `<p class="bad">Rejected: valid per-session CSRF token and re-auth required.</p>`)
		default: // Low posts not expected
			http.Error(w, "use GET at this level", http.StatusMethodNotAllowed)
		}
	})

	return mux
}
