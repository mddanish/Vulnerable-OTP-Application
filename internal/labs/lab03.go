package labs

import (
	"fmt"
	"net/http"
	"strconv"

	"vulnotp/internal/otp"
)

// L-03 — Rate-limit bypass via a spoofable identifier.
//
// A limit exists, but it is keyed on something the client controls
// (X-Forwarded-For, then a device cookie) instead of the account.

func init() {
	Register(Lab{
		ID:      "03",
		Title:   "L-03 Rate-Limit Bypass",
		Summary: "There is a 5-try limit, but it is keyed on a value you can change. Rotate it and brute the 4-digit code.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"What identifier does the limiter count against?", "It trusts the X-Forwarded-For header. Change it every 5 guesses."},
			Medium:     {"Same header, still client-controlled.", "Send a fresh X-Forwarded-For per batch of 5."},
			High:       {"The header is ignored now. What else is per-client?", "The limiter keys on the deviceid cookie. Rotate the cookie."},
			Impossible: {"The counter is keyed on the authenticated account and does not reset on resend."},
		},
		Source: map[string]string{
			Low:        "key := r.Header.Get(\"X-Forwarded-For\") // attacker-controlled",
			Medium:     "key := firstIP(r.Header.Get(\"X-Forwarded-For\"))",
			High:       "key := cookie(r, \"deviceid\") // still attacker-controlled",
			Impossible: "key := accountID(session) // server-side, send does not reset",
		},
		New: newLab03,
	})
}

func newLab03(env Env) http.Handler {
	const id = "03"
	const victim = "carol@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	ident := func(lv string, r *http.Request, pid int64) string {
		switch lv {
		case Low, Medium:
			if v := r.Header.Get("X-Forwarded-For"); v != "" {
				return "xff:" + v
			}
			return "xff:default"
		case High:
			if c, err := r.Cookie("deviceid"); err == nil && c.Value != "" {
				return "dev:" + c.Value
			}
			return "dev:default"
		default:
			return "acct:" + strconv.FormatInt(pid, 10)
		}
	}

	send := func(pid int64, lv string) {
		env.Set(pid, id, lv, "otp", otp.SecureNumeric(4))
		if lv != Impossible {
			// BUG (low/med/high): resending clears every per-identifier counter.
			env.Set(pid, id, lv, "gen", pickGen(env, pid, id, lv))
		}
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim: <code>%s</code>. 4-digit code, 5 tries per identifier. Guess at POST <code>/lab/%s/verify</code> (field <code>otp</code>).</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Send OTP</button></form>
<form method="post" action="/lab/%s/verify">
<label>OTP <input name="otp" autocomplete="off"></label><button type="submit">Verify</button>
</form>
%s`, E(labSummary(id)), victim, id, LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-03 Rate-Limit Bypass", lv, body)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		send(pid, env.Level(pid, id))
		http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		stored, ok := env.Get(pid, id, lv, "otp")
		if !ok {
			send(pid, lv)
			stored, _ = env.Get(pid, id, lv, "otp")
		}
		gen, _ := env.Get(pid, id, lv, "gen")
		key := "att:" + gen + ":" + ident(lv, r, pid)
		av, _ := env.Get(pid, id, lv, key)
		attempts, _ := strconv.Atoi(av)
		if attempts >= 5 {
			w.WriteHeader(http.StatusTooManyRequests)
			Page(w, id, "L-03 — Result", lv, `<p class="bad">Rate limited for this identifier.</p>`)
			return
		}
		if r.FormValue("otp") == stored {
			if lv == Impossible {
				Page(w, id, "L-03 — Result", lv, `<p class="good">Correct — but the limit is keyed on your account, so you could not out-run it. No flag.</p>`)
				return
			}
			Page(w, id, "L-03 — Result", lv, `<p class="good">Correct code.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		attempts++
		env.Set(pid, id, lv, key, strconv.Itoa(attempts))
		Page(w, id, "L-03 — Result", lv, fmt.Sprintf(`<p class="bad">Incorrect. Tries on this identifier: %d/5</p>`, attempts))
	})

	return mux
}
