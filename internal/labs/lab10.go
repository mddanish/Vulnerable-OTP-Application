package labs

import (
	"encoding/base64"
	"fmt"
	"net/http"

	"vulnotp/internal/otp"
)

// L-10 — Password-reset OTP not bound to the account (IDOR).
//
// You can request a reset for your own account, but the server lets you redirect
// the reset at the victim.

const l10Victim = "victim@corp.test"

func init() {
	Register(Lab{
		ID:      "10",
		Title:   "L-10 Password-Reset OTP IDOR",
		Summary: "Request a reset for yourself, then redirect it to reset the victim's password.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"Does /reset check the OTP at all?", "It does not. POST target=victim@corp.test and the password resets."},
			Medium:     {"Your OTP is valid, but who says whose account it resets?", "Request your OTP, then POST otp=<yours>&target=victim@corp.test."},
			High:       {"OTP is bound to the target now — but a token can skip it.", "POST token=base64(\"victim@corp.test\") and no OTP is needed."},
			Impossible: {"The target is taken from the session that owns the OTP. No client target or token."},
		},
		Source: map[string]string{
			Low:        `reset(r.FormValue("target")) // no OTP check, client picks target`,
			Medium:     `if otp==stored { reset(r.FormValue("target")) } // target is client-chosen`,
			High:       `if token!="" { reset(decode(token)) } // token trusted, OTP skipped`,
			Impossible: `reset(session.account) // target from server state only`,
		},
		New: newLab10,
	})
}

func newLab10(env Env) http.Handler {
	const id = "10"
	const self = "me@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>You control <code>%s</code>. Target to take over: <code>%s</code>. Request a reset (OTP lands in your <a href="/inbox">inbox</a>), then POST to <code>/lab/%s/do-reset</code>.</p>
%s
<form method="post" action="/lab/%s/request"><button type="submit">Request reset for me@corp.test</button></form>
<form method="post" action="/lab/%s/do-reset">
<label>otp <input name="otp" autocomplete="off"></label>
<label>target <input name="target" value="%s"></label>
<label>new password <input name="pw" value="pwned"></label>
<button type="submit">Reset</button></form>
%s`, E(labSummary(id)), self, l10Victim, id, LevelPicker(id, lv), id, id, self, resetBtn(id))
		Page(w, id, "L-10 Password-Reset OTP IDOR", lv, body)
	})

	mux.HandleFunc("POST /request", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		code := otp.SecureNumeric(6)
		env.Set(pid, id, lv, "otp", code)        // OTP issued to the requester (self)
		env.Set(pid, id, lv, "otp_owner", self)  // which account it was issued for
		env.Deliver(pid, "email", self, "Reset your password", "Your reset code is "+code)
		http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
	})

	done := func(w http.ResponseWriter, pid int64, lv, target string) {
		if target == l10Victim {
			Page(w, id, "L-10 — Result", lv, `<p class="good">Victim password reset. Account taken over.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		Page(w, id, "L-10 — Result", lv, fmt.Sprintf(`<p class="good">Password reset for %s.</p>`, E(target)))
	}

	mux.HandleFunc("POST /do-reset", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		stored, _ := env.Get(pid, id, lv, "otp")
		owner, _ := env.Get(pid, id, lv, "otp_owner")
		target := r.FormValue("target")
		otpv := r.FormValue("otp")
		token := r.FormValue("token")

		switch lv {
		case Low:
			// BUG: no OTP check; target is whatever the client sends.
			done(w, pid, lv, target)
		case Medium:
			// OTP must be the requester's valid code, but target is client-chosen.
			if otpv != "" && otpv == stored {
				done(w, pid, lv, target) // BUG: target not bound to the OTP
				return
			}
			Page(w, id, "L-10 — Result", lv, `<p class="bad">Invalid reset code.</p>`)
		case High:
			// OTP is bound to its owner, but a token bypasses the OTP entirely.
			if token != "" {
				if b, err := base64.StdEncoding.DecodeString(token); err == nil {
					done(w, pid, lv, string(b)) // BUG: token trusted, no OTP
					return
				}
			}
			if otpv == stored && target == owner {
				done(w, pid, lv, owner)
				return
			}
			Page(w, id, "L-10 — Result", lv, `<p class="bad">Provide a valid OTP for your own account, or a reset token.</p>`)
		default: // Impossible
			// Target is the account that owns the OTP; client target/token ignored.
			if otpv != "" && otpv == stored {
				done(w, pid, lv, owner)
				return
			}
			Page(w, id, "L-10 — Result", lv, `<p class="bad">Invalid reset code.</p>`)
		}
	})

	return mux
}
