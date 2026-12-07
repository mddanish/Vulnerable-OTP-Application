package labs

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

// L-12 — Remember-device cookie tampering.
//
// A "remember this device" cookie lets you skip OTP. When it is not integrity-
// protected, you can forge it to become the victim.

const l12Victim = "victim@corp.test"

// l12Key signs the impossible-level cookie. Random per process, so it cannot
// be forged by a player.
var l12Key = func() []byte {
	b := make([]byte, 32)
	rand.Read(b)
	return b
}()

func init() {
	Register(Lab{
		ID:      "12",
		Title:   "L-12 Remember-Device Cookie Tampering",
		Summary: "Forge the remember-device cookie to skip OTP and land in the victim's account.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"The cookie is a bare flag.", "Set cookie remember=1 and load /lab/12/account."},
			Medium:     {"The cookie names the user in plaintext.", "Set remember_user=victim@corp.test."},
			High:       {"The cookie is base64 of user|trusted — no signature.", "Set remember_tok=$(printf 'victim@corp.test|1' | base64)."},
			Impossible: {"The cookie is HMAC-signed and bound to the user. Forgery fails."},
		},
		Source: map[string]string{
			Low:        `if cookie("remember")=="1" { skipOTP() }`,
			Medium:     `user := cookie("remember_user") // trusted verbatim`,
			High:       `u,t := split(b64decode(cookie("remember_tok")),"|") // unsigned`,
			Impossible: `verifyHMAC(cookie, key) // tamper detected`,
		},
		New: newLab12,
	})
}

func newLab12(env Env) http.Handler {
	const id = "12"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Target: <code>%s</code>. A trusted-device cookie skips OTP. Forge it, then load <a href="/lab/%s/account">/lab/%s/account</a>.</p>
%s
%s`, E(labSummary(id)), l12Victim, id, id, LevelPicker(id, lv), resetBtn(id))
		Page(w, id, "L-12 Remember-Device Cookie Tampering", lv, body)
	})

	mux.HandleFunc("GET /account", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		who, trusted := "", false
		switch lv {
		case Low:
			if c, err := r.Cookie("remember"); err == nil && c.Value == "1" {
				who, trusted = l12Victim, true // flag assumes the victim's device
			}
		case Medium:
			if c, err := r.Cookie("remember_user"); err == nil && c.Value != "" {
				who, trusted = c.Value, true
			}
		case High:
			if c, err := r.Cookie("remember_tok"); err == nil {
				if b, err := base64.StdEncoding.DecodeString(c.Value); err == nil {
					parts := strings.SplitN(string(b), "|", 2)
					if len(parts) == 2 && parts[1] == "1" {
						who, trusted = parts[0], true
					}
				}
			}
		case Impossible:
			if c, err := r.Cookie("remember_tok"); err == nil {
				if u, ok := l12Verify(c.Value); ok {
					who, trusted = u, true
				}
			}
		}
		if !trusted {
			Page(w, id, "L-12 — Account", lv, `<p class="bad">Not a trusted device. OTP required.</p>`)
			return
		}
		if who == l12Victim && lv != Impossible {
			Page(w, id, "L-12 — Account", lv, `<p class="good">Trusted as the victim via a forged cookie.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		Page(w, id, "L-12 — Account", lv, fmt.Sprintf(`<p class="good">Trusted device for %s.</p>`, E(who)))
	})

	return mux
}

func l12Sign(user string) string {
	mac := hmac.New(sha256.New, l12Key)
	mac.Write([]byte(user))
	return user + "." + hex.EncodeToString(mac.Sum(nil))
}

func l12Verify(v string) (string, bool) {
	i := strings.LastIndex(v, ".")
	if i < 0 {
		return "", false
	}
	user, sig := v[:i], v[i+1:]
	mac := hmac.New(sha256.New, l12Key)
	mac.Write([]byte(user))
	if hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(sig)) {
		return user, true
	}
	return "", false
}
