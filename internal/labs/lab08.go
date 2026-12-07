package labs

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"vulnotp/internal/otp"
)

// L-08 — Backup / recovery code flaws.
//
// Recovery codes are static, guessable, or reusable.

func init() {
	Register(Lab{
		ID:      "08",
		Title:   "L-08 Backup Code Flaws",
		Summary: "Recovery codes are static, too short, or never consumed. Recover the account with them.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"The recovery code is a fixed default.", "It is RECOVERY1."},
			Medium:     {"Codes are random but tiny, and there is no limit.", "They are 3 digits. Brute 000–999 at POST /verify."},
			High:       {"Generate codes — they land in your inbox. A one-time code should die after one use.", "Use a code once, then submit the SAME code again. Reuse is the bug."},
			Impossible: {"Long random codes, single-use, with a lockout."},
		},
		Source: map[string]string{
			Low:        `codes := []string{"RECOVERY1"} // fixed default`,
			Medium:     `codes = fiveRandom(3-digit); // no attempt limit`,
			High:       `if valid(code) { grant() } // never marks the code used`,
			Impossible: `if valid(code) && !used[code] && attempts<5 { consume(code) }`,
		},
		New: newLab08,
	})
}

func newLab08(env Env) http.Handler {
	const id = "08"
	const victim = "grace@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	generate := func(pid int64, lv string) []string {
		var codes []string
		switch lv {
		case Low:
			codes = []string{"RECOVERY1"}
		case Medium:
			for i := 0; i < 5; i++ {
				codes = append(codes, otp.SecureNumeric(3))
			}
		case High:
			for i := 0; i < 5; i++ {
				codes = append(codes, strings.ToLower(otp.RandomSecret(5))[:8])
			}
			env.Deliver(pid, "email", victim, "Your recovery codes",
				"Backup codes: "+strings.Join(codes, ", "))
		default:
			for i := 0; i < 5; i++ {
				codes = append(codes, strings.ToLower(otp.RandomSecret(7))[:10])
			}
		}
		env.Set(pid, id, lv, "codes", strings.Join(codes, ","))
		env.Set(pid, id, lv, "attempts", "0")
		return codes
	}

	codesFor := func(pid int64, lv string) []string {
		v, ok := env.Get(pid, id, lv, "codes")
		if !ok || v == "" {
			return generate(pid, lv)
		}
		return strings.Split(v, ",")
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		codesFor(pid, lv)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim: <code>%s</code>. Recover the account with a backup code at POST <code>/lab/%s/verify</code> (field <code>code</code>).</p>
%s
<form method="post" action="/lab/%s/generate"><button type="submit">(Re)generate codes</button></form>
<form method="post" action="/lab/%s/verify"><label>Code <input name="code" autocomplete="off"></label><button type="submit">Use code</button></form>
%s`, E(labSummary(id)), victim, id, LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-08 Backup Code Flaws", lv, body)
	})

	mux.HandleFunc("POST /generate", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		generate(pid, env.Level(pid, id))
		http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		codes := codesFor(pid, lv)
		code := strings.TrimSpace(r.FormValue("code"))
		valid := false
		for _, c := range codes {
			if c == code {
				valid = true
				break
			}
		}
		usedV, _ := env.Get(pid, id, lv, "used:"+code)
		used := usedV == "1"

		if lv == Impossible {
			av, _ := env.Get(pid, id, lv, "attempts")
			n, _ := strconv.Atoi(av)
			if n >= 5 {
				w.WriteHeader(http.StatusTooManyRequests)
				Page(w, id, "L-08 — Result", lv, `<p class="bad">Locked out.</p>`)
				return
			}
			if valid && !used {
				env.Set(pid, id, lv, "used:"+code, "1")
				Page(w, id, "L-08 — Result", lv, `<p class="good">Recovered — but each long code works once only. No flag.</p>`)
				return
			}
			env.Set(pid, id, lv, "attempts", strconv.Itoa(n+1))
			Page(w, id, "L-08 — Result", lv, `<p class="bad">Rejected.</p>`)
			return
		}

		if !valid {
			Page(w, id, "L-08 — Result", lv, `<p class="bad">Rejected.</p>`)
			return
		}
		switch lv {
		case High:
			if used { // BUG: reuse accepted
				Page(w, id, "L-08 — Result", lv, `<p class="good">Reused a spent code.</p>`+flagBox(env.Flag(pid, id, lv)))
				return
			}
			env.Set(pid, id, lv, "used:"+code, "1")
			Page(w, id, "L-08 — Result", lv, `<p class="good">Accepted (first use). Now submit the same code again.</p>`)
		default: // Low, Medium
			Page(w, id, "L-08 — Result", lv, `<p class="good">Account recovered with a weak code.</p>`+flagBox(env.Flag(pid, id, lv)))
		}
	})

	return mux
}
