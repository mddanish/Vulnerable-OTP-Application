package labs

import (
	"fmt"
	"net/http"

	"vulnotp/internal/otp"
)

// L-09 — 2FA step skip via forced browsing.
//
// The password step is already done. The protected area must require the OTP
// step too — but at each vulnerable level some route forgets to check.

func init() {
	Register(Lab{
		ID:      "09",
		Title:   "L-09 2FA Step Skip",
		Summary: "Password is accepted; the OTP step is pending. Reach protected content without completing OTP.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"Does the account page check anything?", "Just request GET /lab/09/account directly."},
			Medium:     {"The account page checks otp_ok. When is it set?", "The password step wrongly sets otp_ok before OTP. Just load /account."},
			High:       {"/account is guarded now. Is every route?", "GET /lab/09/data forgot the check. Hit it directly."},
			Impossible: {"Every protected route checks a server-side otp_ok set only on OTP success."},
		},
		Source: map[string]string{
			Low:        `// GET /account has no 2FA check at all`,
			Medium:     `// POST /password sets otp_ok=1 (before any OTP)`,
			High:       `// /account checks otp_ok; /data forgot to`,
			Impossible: `if !otpOK { deny() } // on every protected route`,
		},
		New: newLab09,
	})
}

func newLab09(env Env) http.Handler {
	const id = "09"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	// begin marks the password step complete; medium also wrongly sets otp_ok.
	begin := func(pid int64, lv string) {
		env.Set(pid, id, lv, "pwd_ok", "1")
		if lv == Medium {
			env.Set(pid, id, lv, "otp_ok", "1") // BUG
		}
		if _, ok := env.Get(pid, id, lv, "otp"); !ok {
			code := otp.SecureNumeric(6)
			env.Set(pid, id, lv, "otp", code)
			env.Deliver(pid, "email", "you@corp.test", "Your login code", "Code: "+code)
		}
	}

	otpOK := func(pid int64, lv string) bool {
		v, _ := env.Get(pid, id, lv, "otp_ok")
		return v == "1"
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		begin(pid, lv)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Password step is done. The real flow wants the OTP next (in your <a href="/inbox">inbox</a>). Protected routes: <a href="/lab/%s/account">/account</a>, <a href="/lab/%s/data">/data</a>. OTP entry: <a href="/lab/%s/otp">/otp</a>.</p>
%s
%s`, E(labSummary(id)), id, id, id, LevelPicker(id, lv), resetBtn(id))
		Page(w, id, "L-09 2FA Step Skip", lv, body)
	})

	mux.HandleFunc("GET /otp", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<form method="post" action="/lab/%s/verify"><label>OTP <input name="otp"></label><button type="submit">Verify</button></form>`, id)
		Page(w, id, "L-09 — OTP", lv, body)
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		stored, _ := env.Get(pid, id, lv, "otp")
		if r.FormValue("otp") == stored {
			env.Set(pid, id, lv, "otp_ok", "1")
			Page(w, id, "L-09 — OTP", lv, `<p class="good">OTP accepted.</p><p><a href="/lab/`+id+`/account">Account</a></p>`)
			return
		}
		Page(w, id, "L-09 — OTP", lv, `<p class="bad">Wrong code.</p>`)
	})

	mux.HandleFunc("GET /account", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		// Low: no check. Others: require otp_ok.
		if lv == Low {
			Page(w, id, "L-09 — Account", lv, `<p class="good">Account page (no 2FA check).</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		if !otpOK(pid, lv) {
			Page(w, id, "L-09 — Account", lv, `<p class="bad">Access denied. Complete the OTP step.</p>`)
			return
		}
		if lv == Medium {
			Page(w, id, "L-09 — Account", lv, `<p class="good">In — otp_ok was set at the password step.</p>`+ProfileCard("you@corp.test")+flagBox(env.Flag(pid, id, lv)))
			return
		}
		if lv == Impossible {
			Page(w, id, "L-09 — Account", lv, `<p class="good">In — but only after a real OTP. No flag.</p>`)
			return
		}
		Page(w, id, "L-09 — Account", lv, `<p class="good">Account page. (This route is guarded.)</p>`)
	})

	mux.HandleFunc("GET /data", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		if lv == High {
			// BUG: this protected route forgot the otp_ok check.
			Page(w, id, "L-09 — Data", lv, `<p class="good">Protected data — and this route forgot to check 2FA.</p>`+CompanyPanel()+flagBox(env.Flag(pid, id, lv)))
			return
		}
		if !otpOK(pid, lv) {
			Page(w, id, "L-09 — Data", lv, `<p class="bad">Access denied.</p>`)
			return
		}
		Page(w, id, "L-09 — Data", lv, `<p class="good">Protected data.</p>`)
	})

	return mux
}
