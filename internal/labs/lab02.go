package labs

import (
	"fmt"
	"net/http"
	"strconv"

	"vulnotp/internal/otp"
)

// L-02 — OTP brute force (missing or ineffective server-side rate limit).

func init() {
	Register(Lab{
		ID:      "02",
		Title:   "L-02 OTP Brute Force",
		Summary: "The OTP verify endpoint does not stop repeated guesses. Brute-force the code.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"How many possible codes are there at this level?", "Script a loop over every code against POST /verify. Look for FLAG{ in the response."},
			Medium:     {"The limit is only in the browser.", "POST straight to /verify and ignore the disabled button and maxlength."},
			High:       {"The server does count attempts. What clears the counter?", "Calling /send resets the attempt budget. Interleave resend with batches of guesses."},
			Impossible: {"The account locks after a few attempts, per account, with a cooldown."},
		},
		Source: map[string]string{
			Low:        "// no attempt counter at all; code is only 4 digits",
			Medium:     "// server has no limit; the cap is client-side JS only",
			High:       "attempts=0 on /send; lock only when attempts>=5 for the current code",
			Impossible: "if attempts >= 5 { lockUntil = now+15m } // per account, server-side",
		},
		New: newLab02,
	})
}

func newLab02(env Env) http.Handler {
	const id = "02"
	const victim = "bob@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	digitsFor := func(lv string) int {
		switch lv {
		case Low, High:
			return 4
		default:
			return 6
		}
	}

	send := func(pid int64, lv string) {
		n := digitsFor(lv)
		cur, _ := env.Get(pid, id, lv, "otp")
		switch lv {
		case High:
			// BUG: a resend keeps the same code but resets the attempt
			// counter, so the 5-try lockout never actually holds.
			if cur == "" {
				cur = otp.SecureNumeric(n)
				env.Set(pid, id, lv, "otp", cur)
			}
			env.Set(pid, id, lv, "attempts", "0")
		case Impossible:
			// Resend does not reset the counter, so the lockout holds.
			if cur == "" {
				env.Set(pid, id, lv, "otp", otp.SecureNumeric(n))
				env.Set(pid, id, lv, "attempts", "0")
			}
		default:
			env.Set(pid, id, lv, "otp", otp.SecureNumeric(n))
			env.Set(pid, id, lv, "attempts", "0")
		}
		env.Deliver(pid, "sms", "+1-555-0102", "Verification",
			fmt.Sprintf("A %d-digit code was sent to the victim's phone.", n))
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim: <code>%s</code>. A %d-digit code is sent to the victim's phone (you cannot read it). Guess it at POST <code>/lab/%s/verify</code> with field <code>otp</code>.</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Send OTP to victim</button></form>
<form method="post" action="/lab/%s/verify">
<label>OTP <input name="otp" autocomplete="off"></label><button type="submit">Verify</button>
</form>
%s`, E(labSummary(id)), victim, digitsFor(lv), id, LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-02 OTP Brute Force", lv, body)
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
		code := r.FormValue("otp")
		av, _ := env.Get(pid, id, lv, "attempts")
		attempts, _ := strconv.Atoi(av)

		// Impossible and High enforce a cap; Low and Medium do not.
		if lv == Impossible || lv == High {
			if attempts >= 5 {
				w.WriteHeader(http.StatusTooManyRequests)
				Page(w, id, "L-02 — Result", lv, `<p class="bad">Locked out. Too many attempts.</p>`)
				return
			}
		}
		if code == stored {
			if lv == Impossible {
				Page(w, id, "L-02 — Result", lv, `<p class="good">Correct — but you were capped at 5 tries, so brute force was not feasible. No flag.</p>`)
				return
			}
			Page(w, id, "L-02 — Result", lv, `<p class="good">Correct code.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		attempts++
		env.Set(pid, id, lv, "attempts", strconv.Itoa(attempts))
		Page(w, id, "L-02 — Result", lv, fmt.Sprintf(`<p class="bad">Incorrect. Attempts: %d</p>`, attempts))
	})

	return mux
}
