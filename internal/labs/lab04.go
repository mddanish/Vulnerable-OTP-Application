package labs

import (
	"fmt"
	"net/http"
	"strconv"

	"vulnotp/internal/otp"
)

// L-04 — OTP reuse / missing expiry.
//
// Codes should be single-use, invalidated when a new one is issued, and
// short-lived. Each vulnerable level drops one of those guarantees.

func init() {
	Register(Lab{
		ID:      "04",
		Title:   "L-04 OTP Reuse / No Expiry",
		Summary: "Codes are not consumed, not superseded, or never expire. Get a code accepted that a correct server would reject.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"A one-time code should work once.", "Verify the same code twice. The second accept is the bug."},
			Medium:     {"What happens to the old code when you request a new one?", "Send twice, then verify the FIRST (superseded) code."},
			High:       {"The code is single-use here. What about its age?", "Set age_minutes above 5. An expired code is still accepted."},
			Impossible: {"Single-use, superseded on resend, and 5-minute expiry are all enforced."},
		},
		Source: map[string]string{
			Low:        "// success never marks the code used; reuse is accepted",
			Medium:     "// issuing a new code does not invalidate the previous one",
			High:       "// age is never checked against the 5-minute window",
			Impossible: "ok := code==current && !used[code] && ageMin<=5",
		},
		New: newLab04,
	})
}

func newLab04(env Env) http.Handler {
	const id = "04"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	send := func(pid int64, lv string) {
		cur, _ := env.Get(pid, id, lv, "otp")
		if cur != "" {
			env.Set(pid, id, lv, "prev", cur)
		}
		code := otp.SecureNumeric(6)
		env.Set(pid, id, lv, "otp", code)
		env.Deliver(pid, "email", "you@corp.test", "Your code", "Code: "+code+" (valid 5 minutes, one use)")
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Codes land in your <a href="/inbox">inbox</a>. Then verify below. <code>age_minutes</code> simulates how long ago the code was issued.</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Send a code</button></form>
<form method="post" action="/lab/%s/verify">
<label>OTP <input name="otp" autocomplete="off"></label>
<label>age_minutes <input name="age_minutes" value="0" size="4"></label>
<button type="submit">Verify</button>
</form>
%s`, E(labSummary(id)), LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-04 OTP Reuse / No Expiry", lv, body)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		send(pid, env.Level(pid, id))
		http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		if _, ok := env.Get(pid, id, lv, "otp"); !ok {
			send(pid, lv)
		}
		cur, _ := env.Get(pid, id, lv, "otp")
		prev, _ := env.Get(pid, id, lv, "prev")
		code := r.FormValue("otp")
		age, _ := strconv.Atoi(r.FormValue("age_minutes"))
		consumed, _ := env.Get(pid, id, lv, "used:"+code)
		isCur := code != "" && code == cur
		isPrev := code != "" && code == prev
		used := consumed == "1"

		var accepted, buggy bool
		switch lv {
		case Low:
			accepted = isCur || isPrev
			buggy = accepted && (used || isPrev)
		case Medium:
			accepted = (isCur || isPrev) && !used
			buggy = accepted && isPrev
		case High:
			accepted = isCur && !used
			buggy = accepted && age > 5
		case Impossible:
			accepted = isCur && !used && age <= 5
		}

		if !accepted {
			Page(w, id, "L-04 — Result", lv, `<p class="bad">Rejected.</p>`)
			return
		}
		env.Set(pid, id, lv, "used:"+code, "1")
		if buggy {
			Page(w, id, "L-04 — Result", lv, `<p class="good">Accepted a code a correct server would reject.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		if lv == Impossible {
			Page(w, id, "L-04 — Result", lv, `<p class="good">Accepted (valid, unused, within 5 minutes). No flag at this level.</p>`)
			return
		}
		Page(w, id, "L-04 — Result", lv, `<p class="good">Accepted (expected for a fresh, unused code). Now try to break a guarantee — see the hints.</p>`)
	})

	return mux
}
