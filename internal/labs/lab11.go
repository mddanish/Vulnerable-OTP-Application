package labs

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"

	"vulnotp/internal/otp"
)

// L-11 — Magic-link token flaws.
//
// The passwordless login token is forgeable, enumerable, or issued to the
// wrong party.

const l11Victim = "victim@corp.test"

func init() {
	Register(Lab{
		ID:      "11",
		Title:   "L-11 Magic Link Token Flaws",
		Summary: "Log in as the victim through the magic-link endpoint: forge, enumerate, or mis-request the token.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"The token is not random.", "It is base64 of the email. GET /lab/11/login?token=$(printf victim@corp.test | base64)."},
			Medium:     {"The token is a small sequential integer.", "Enumerate /lab/11/login?token=1,2,3,…"},
			High:       {"You can request a link for any address, and it is shown to you.", "POST /lab/11/request with target=victim@corp.test, read the token from your inbox, then use it."},
			Impossible: {"Random, single-use, expiring, and only ever delivered to the owner."},
		},
		Source: map[string]string{
			Low:        `ok := base64Decode(token) == email // forgeable`,
			Medium:     `token := nextSeq() // 1,2,3… enumerable`,
			High:       `issueLink(r.FormValue("target")) // link returned to requester`,
			Impossible: `tok := random(); bind(tok, session.account); singleUse; expire(10m)`,
		},
		New: newLab11,
	})
}

func newLab11(env Env) http.Handler {
	const id = "11"
	const self = "me@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		if _, ok := env.Get(pid, id, lv, "victim_token"); !ok {
			env.Set(pid, id, lv, "victim_token", "7") // medium: seeded small sequential token
		}
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Target: <code>%s</code>. Reach <code>/lab/%s/login?token=…</code> authenticated as the victim.</p>
%s
<form method="post" action="/lab/%s/request"><label>request link for <input name="target" value="%s"></label><button type="submit">Send link</button></form>
%s`, E(labSummary(id)), l11Victim, id, LevelPicker(id, lv), id, self, resetBtn(id))
		Page(w, id, "L-11 Magic Link Token Flaws", lv, body)
	})

	mux.HandleFunc("POST /request", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		target := r.FormValue("target")
		tok := otp.RandomSecret(10)
		switch lv {
		case High:
			// BUG: issues a link for any requested address and shows it to you.
			env.Set(pid, id, lv, "tok:"+tok, target)
			env.Deliver(pid, "email", self, "Your magic link",
				fmt.Sprintf("Login link for %s: /lab/%s/login?token=%s", target, id, tok))
		case Impossible:
			// Link is always for the requester and delivered only to them.
			env.Set(pid, id, lv, "tok:"+tok, self)
			env.Deliver(pid, "email", self, "Your magic link",
				fmt.Sprintf("Login link: /lab/%s/login?token=%s (single use, 10 min)", id, tok))
		default:
			env.Deliver(pid, "email", self, "Your magic link", "A login link was sent.")
		}
		http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		token := r.URL.Query().Get("token")
		who := ""
		switch lv {
		case Low:
			if b, err := base64.StdEncoding.DecodeString(token); err == nil {
				who = string(b)
			}
		case Medium:
			vt, _ := env.Get(pid, id, lv, "victim_token")
			if _, err := strconv.Atoi(token); err == nil && token == vt {
				who = l11Victim
			}
		case High, Impossible:
			if em, ok := env.Get(pid, id, lv, "tok:"+token); ok {
				who = em
				if lv == Impossible {
					env.Del(pid, id, lv, "tok:"+token) // single use
				}
			}
		}
		if who == l11Victim {
			Page(w, id, "L-11 — Login", lv, `<p class="good">Logged in as the victim via magic link.</p>`+ProfileCard(l11Victim)+flagBox(env.Flag(pid, id, lv)))
			return
		}
		if who != "" {
			Page(w, id, "L-11 — Login", lv, fmt.Sprintf(`<p class="good">Logged in as %s.</p>`, E(who)))
			return
		}
		Page(w, id, "L-11 — Login", lv, `<p class="bad">Invalid or expired token.</p>`)
	})

	return mux
}
