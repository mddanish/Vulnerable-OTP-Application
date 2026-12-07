package labs

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"vulnotp/internal/otp"
)

// L-07 — TOTP secret exposure.
//
// The authenticator secret is retrievable or derivable, so an attacker can
// generate valid TOTP codes at will.

const weakTOTPSecret = "JBSWY3DPEHPK3PXP" // classic test secret, disclosed in source

func init() {
	Register(Lab{
		ID:      "07",
		Title:   "L-07 TOTP Secret Exposure",
		Summary: "The TOTP secret can be read or derived. Recover it, generate the current code, and log in.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"Enrollment secrets should never be refetchable.", "GET /lab/07/secret returns the base32 secret. Feed it to oathtool."},
			Medium:     {"No plaintext secret — but the provisioning QR is refetchable.", "GET /lab/07/qr returns the otpauth:// URI; its secret= parameter is the key."},
			High:       {"Nothing is exposed over the network. Read the source.", "The secret is a hardcoded constant. It is in the Source tab."},
			Impossible: {"Strong random secret, never served, never derivable."},
		},
		Source: map[string]string{
			Low:        `w.Write([]byte(secret)) // GET /secret leaks the base32 secret`,
			Medium:     `uri := "otpauth://totp/...?secret="+secret // GET /qr leaks it`,
			High:       `secret := "JBSWY3DPEHPK3PXP" // hardcoded, identical for everyone`,
			Impossible: `secret := otp.RandomSecret(20) // random, stored server-side only`,
		},
		New: newLab07,
	})
}

func newLab07(env Env) http.Handler {
	const id = "07"
	const victim = "frank@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	secretFor := func(pid int64, lv string) string {
		if lv == High {
			return weakTOTPSecret
		}
		if s, ok := env.Get(pid, id, lv, "secret"); ok {
			return s
		}
		n := 10
		if lv == Impossible {
			n = 20
		}
		s := otp.RandomSecret(n)
		env.Set(pid, id, lv, "secret", s)
		return s
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		secretFor(pid, lv) // ensure one exists
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim: <code>%s</code> uses an authenticator app. Recover the secret, compute the current 6-digit TOTP, and verify.</p>
%s
<p>Endpoints: <a href="/lab/%s/secret">/secret</a> · <a href="/lab/%s/qr">/qr</a></p>
<form method="post" action="/lab/%s/verify"><label>TOTP <input name="otp" autocomplete="off"></label><button type="submit">Verify</button></form>
%s`, E(labSummary(id)), victim, LevelPicker(id, lv), id, id, id, resetBtn(id))
		Page(w, id, "L-07 TOTP Secret Exposure", lv, body)
	})

	mux.HandleFunc("GET /secret", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		if lv == Low { // BUG: secret served in the clear
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, secretFor(pid, lv))
			return
		}
		http.Error(w, "not available", http.StatusForbidden)
	})

	mux.HandleFunc("GET /qr", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		if lv == Low || lv == Medium { // BUG: provisioning URI refetchable
			uri := fmt.Sprintf("otpauth://totp/VulnOTP:%s?secret=%s&issuer=VulnOTP",
				url.QueryEscape(victim), secretFor(pid, lv))
			w.Header().Set("Content-Type", "text/plain")
			fmt.Fprint(w, uri)
			return
		}
		http.Error(w, "not available", http.StatusForbidden)
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		secret := secretFor(pid, lv)
		if otp.ValidTOTP(secret, r.FormValue("otp"), time.Now()) {
			if lv == Impossible {
				Page(w, id, "L-07 — Result", lv, `<p class="good">Valid — but you could only do that by knowing the hidden random secret. No flag.</p>`)
				return
			}
			Page(w, id, "L-07 — Result", lv, `<p class="good">Valid TOTP from a recovered secret.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		Page(w, id, "L-07 — Result", lv, `<p class="bad">Invalid or expired TOTP.</p>`)
	})

	return mux
}
