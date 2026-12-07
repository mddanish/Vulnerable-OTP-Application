package labs

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"vulnotp/internal/otp"
)

// L-06 — Weak or predictable OTP.
//
// The code can be derived or exhausted without ever seeing the victim's copy:
// static, clock-derived, or too short.

func init() {
	Register(Lab{
		ID:      "06",
		Title:   "L-06 Weak / Predictable OTP",
		Summary: "The code is static, derived from the server clock, or too short. Produce it without the victim's device.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"The code is not random.", "It is always 000000."},
			Medium:     {"The code is derived from the server clock.", "It is the send-time Unix seconds mod 1000000. Read the Date header on the /send response."},
			High:       {"Randomness is fine, but how big is the keyspace?", "Only 3 digits. Brute 000–999; there is no limit."},
			Impossible: {"6 random digits with a strict per-account lockout."},
		},
		Source: map[string]string{
			Low:        `code := "000000" // never randomised`,
			Medium:     `code := fmt.Sprintf("%06d", time.Now().Unix()%1000000) // clock-derived`,
			High:       `code := otp.SecureNumeric(3) // only 1000 possibilities, no limit`,
			Impossible: `code := otp.SecureNumeric(6); lockout after 5 attempts`,
		},
		New: newLab06,
	})
}

func newLab06(env Env) http.Handler {
	const id = "06"
	const victim = "erin@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	gen := func(lv string) string {
		switch lv {
		case Low:
			return "000000"
		case Medium:
			return fmt.Sprintf("%06d", time.Now().Unix()%1000000)
		case High:
			return otp.SecureNumeric(3)
		default:
			return otp.SecureNumeric(6)
		}
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim: <code>%s</code>. The code goes to the victim, not you. Derive it and verify at POST <code>/lab/%s/verify</code> (field <code>otp</code>).</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Send OTP to victim</button></form>
<form method="post" action="/lab/%s/verify"><label>OTP <input name="otp" autocomplete="off"></label><button type="submit">Verify</button></form>
%s`, E(labSummary(id)), victim, id, LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-06 Weak / Predictable OTP", lv, body)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		env.Set(pid, id, lv, "otp", gen(lv))
		env.Set(pid, id, lv, "attempts", "0")
		env.Deliver(pid, "sms", victim, "Verification", "A code was sent to the victim's device (not shown).")
		// Non-redirect so the Date header is easy to read for the medium level.
		Page(w, id, "L-06 — Sent", lv, fmt.Sprintf(`<p class="good">Code sent to %s.</p><p><a href="/lab/%s/">Back</a></p>`, victim, id))
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		stored, ok := env.Get(pid, id, lv, "otp")
		if !ok {
			stored = gen(lv)
			env.Set(pid, id, lv, "otp", stored)
			env.Set(pid, id, lv, "attempts", "0")
		}
		if lv == Impossible {
			av, _ := env.Get(pid, id, lv, "attempts")
			n, _ := strconv.Atoi(av)
			if n >= 5 {
				w.WriteHeader(http.StatusTooManyRequests)
				Page(w, id, "L-06 — Result", lv, `<p class="bad">Locked out.</p>`)
				return
			}
		}
		if r.FormValue("otp") == stored {
			if lv == Impossible {
				Page(w, id, "L-06 — Result", lv, `<p class="good">Correct — but 6 random digits plus a lockout made this infeasible to derive. No flag.</p>`)
				return
			}
			Page(w, id, "L-06 — Result", lv, `<p class="good">Correct — you produced the code without the victim.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		if lv == Impossible {
			av, _ := env.Get(pid, id, lv, "attempts")
			n, _ := strconv.Atoi(av)
			env.Set(pid, id, lv, "attempts", strconv.Itoa(n+1))
		}
		Page(w, id, "L-06 — Result", lv, `<p class="bad">Incorrect.</p>`)
	})

	return mux
}
