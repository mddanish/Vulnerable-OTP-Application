package labs

import (
	"fmt"
	"net/http"

	"vulnotp/internal/otp"
)

// L-01 — OTP bypass via response / state trust.
//
// The theme: the server decides "OTP passed" from something the client can
// influence, instead of from a server-side check alone.

func init() {
	Register(Lab{
		ID:      "01",
		Title:   "L-01 OTP Bypass via Response Tampering",
		Summary: "The login flow trusts the client to report whether the OTP step passed. Reach the account page without the real code.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"Watch what the server stores before it compares your code.", "Does a wrong code still let you reach /account?"},
			Medium:     {"Look at every field the verify form submits.", "The server honours a field the UI never shows. Add verified=true."},
			High:       {"Read the failure response carefully.", "It hands you a next-step URL with a trust parameter. Follow it."},
			Impossible: {"Nothing client-side flips the auth state here."},
		},
		Source: map[string]string{
			Low:        "env.Set(pid, lab, level, \"authed\", \"1\") // set BEFORE the OTP compare",
			Medium:     "if code == stored || r.FormValue(\"verified\") == \"true\" { authed = true }",
			High:       "// failure body returns /account?ok=1; /account trusts ok=1",
			Impossible: "if subtleEqual(code, stored) { session.authed = true } // server-side only",
		},
		New: newLab01,
	})
}

func newLab01(env Env) http.Handler {
	const id = "01"
	const victim = "alice@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim account: <code>%s</code> (password already phished). Trigger the OTP, then try to reach the account page.</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Send OTP to victim</button></form>
<p><a href="/lab/%s/otp">Go to OTP entry &rarr;</a></p>
%s`, E(labSummary(id)), victim, LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-01 OTP Bypass via Response Tampering", lv, body)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		code := otp.SecureNumeric(6)
		env.Set(pid, id, lv, "otp", code)
		env.Del(pid, id, lv, "authed")
		env.Deliver(pid, "email", victim, "Your login code",
			"Your one-time code is "+code+". It expires in 5 minutes.")
		http.Redirect(w, r, "/lab/"+id+"/otp", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /otp", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p>A code was emailed to %s. Check the <a href="/inbox">inbox</a>.</p>
<form method="post" action="/lab/%s/verify">
<label>OTP code <input name="otp" autocomplete="off"></label>
<button type="submit">Verify</button>
</form>`, victim, id)
		Page(w, id, "L-01 — Enter OTP", lv, body)
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		code := r.FormValue("otp")
		stored, _ := env.Get(pid, id, lv, "otp")

		switch lv {
		case Low:
			// BUG: auth state recorded before the code is validated.
			env.Set(pid, id, lv, "authed", "1")
		case Medium:
			// BUG: a hidden client field can assert success.
			if code == stored || r.FormValue("verified") == "true" {
				env.Set(pid, id, lv, "authed", "1")
			}
		case High, Impossible:
			if code == stored {
				env.Set(pid, id, lv, "authed", "1")
			}
		}

		ok := code == stored
		msg := `<p class="bad">Invalid code.</p>`
		if ok {
			msg = `<p class="good">Code accepted.</p>`
		}
		next := fmt.Sprintf(`<p><a href="/lab/%s/account">Continue to account</a></p>`, id)
		if lv == High && !ok {
			// BUG: failure response hands the client a trusted next-step URL.
			next = fmt.Sprintf(`<p>Verification failed. <a href="/lab/%s/account?ok=1">Return to your account</a></p>`, id)
		}
		Page(w, id, "L-01 — Result", lv, msg+next)
	})

	mux.HandleFunc("GET /account", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		v, _ := env.Get(pid, id, lv, "authed")
		authed := v == "1"
		if lv == High && r.URL.Query().Get("ok") == "1" {
			authed = true // BUG: trusts a client-supplied parameter.
		}
		if !authed {
			Page(w, id, "L-01 — Account", lv, `<p class="bad">Access denied. Complete OTP verification first.</p>`)
			return
		}
		if lv == Impossible {
			Page(w, id, "L-01 — Account", lv, `<p class="good">You are in — but only because the OTP compare succeeded server-side. No flag at this level.</p>`)
			return
		}
		Page(w, id, "L-01 — Account", lv, `<p class="good">Welcome back, Alice.</p>`+ProfileCard(victim)+flagBox(env.Flag(pid, id, lv)))
	})

	return mux
}
