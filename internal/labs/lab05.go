package labs

import (
	"fmt"
	"net/http"

	"vulnotp/internal/otp"
)

// L-05 — OTP leaked in the server response.
//
// The code is sent to a victim device you cannot read. The only way to learn
// it is a leak in the server's own response (body, HTML comment, or header).

func init() {
	Register(Lab{
		ID:      "05",
		Title:   "L-05 OTP Leaked in Response",
		Summary: "The victim's code is not in your inbox. The send response leaks it anyway — find where.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"Read the raw send response body.", "The JSON/debug block contains the code. Submit it."},
			Medium:     {"The visible page hides it. View the HTML source.", "The code is in an HTML comment."},
			High:       {"The body is clean. Look at the response headers.", "Header X-Debug-OTP carries the code."},
			Impossible: {"No leak. The code only reaches the victim's device."},
		},
		Source: map[string]string{
			Low:        `fmt.Fprintf(w, "{\"status\":\"sent\",\"otp\":\"%s\"}", code) // leaks in body`,
			Medium:     `fmt.Fprintf(w, "<!-- debug otp=%s -->", code) // leaks in comment`,
			High:       `w.Header().Set("X-Debug-OTP", code) // leaks in header`,
			Impossible: "// nothing about the code is returned to the caller",
		},
		New: newLab05,
	})
}

func newLab05(env Env) http.Handler {
	const id = "05"
	const victim = "dave@corp.test"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>Victim: <code>%s</code>. The code goes to the victim's device, not your inbox. Send it, inspect the response, then verify.</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Send OTP to victim</button></form>
<form method="post" action="/lab/%s/verify">
<label>OTP <input name="otp" autocomplete="off"></label><button type="submit">Verify</button>
</form>
%s`, E(labSummary(id)), victim, LevelPicker(id, lv), id, id, resetBtn(id))
		Page(w, id, "L-05 OTP Leaked in Response", lv, body)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		code := otp.SecureNumeric(6)
		env.Set(pid, id, lv, "otp", code)
		env.Deliver(pid, "sms", victim, "Verification", "A code was sent to the victim's device (not shown here).")

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch lv {
		case Low:
			// BUG: code echoed in a debug field.
			fmt.Fprintf(w, `<!doctype html><link rel="stylesheet" href="/static/style.css"><div class="wrap">
<p class="good">Sent. Debug response:</p>
<pre>{"status":"sent","to":"%s","otp":"%s"}</pre>
<p><a href="/lab/%s/">Back to lab</a></p></div>`, victim, code, id)
		case Medium:
			// BUG: code in an HTML comment.
			fmt.Fprintf(w, `<!doctype html><link rel="stylesheet" href="/static/style.css"><div class="wrap">
<!-- debug otp=%s -->
<p class="good">Sent to %s. (Nothing useful on screen — view source.)</p>
<p><a href="/lab/%s/">Back to lab</a></p></div>`, code, victim, id)
		case High:
			// BUG: code in a response header.
			w.Header().Set("X-Debug-OTP", code)
			fmt.Fprintf(w, `<!doctype html><link rel="stylesheet" href="/static/style.css"><div class="wrap">
<p class="good">Sent to %s. (Body is clean — check the response headers.)</p>
<p><a href="/lab/%s/">Back to lab</a></p></div>`, victim, id)
		default:
			fmt.Fprintf(w, `<!doctype html><link rel="stylesheet" href="/static/style.css"><div class="wrap">
<p class="good">Sent to %s. No code is disclosed to you.</p>
<p><a href="/lab/%s/">Back to lab</a></p></div>`, victim, id)
		}
	})

	mux.HandleFunc("POST /verify", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		stored, _ := env.Get(pid, id, lv, "otp")
		if r.FormValue("otp") != "" && r.FormValue("otp") == stored {
			if lv == Impossible {
				Page(w, id, "L-05 — Result", lv, `<p class="good">Correct — but nothing leaked it, so you should not have it. No flag.</p>`)
				return
			}
			Page(w, id, "L-05 — Result", lv, `<p class="good">Correct code — pulled from the leak.</p>`+flagBox(env.Flag(pid, id, lv)))
			return
		}
		Page(w, id, "L-05 — Result", lv, `<p class="bad">Incorrect.</p>`)
	})

	return mux
}
