package labs

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"vulnotp/internal/otp"
)

// L-13 — Race condition on OTP verify (TOCTOU).
//
// A correct one-time code grants a single-use privilege. The check ("already
// redeemed?") and the write ("mark redeemed") are not atomic, so concurrent
// requests with the same code redeem more than once. The impossible level
// serialises the critical section with a per-player lock.

func init() {
	Register(Lab{
		ID:      "13",
		Title:   "L-13 Race Condition on OTP Verify",
		Summary: "A valid one-time code should redeem once. Race concurrent requests to redeem it twice.",
		Levels:  []string{Low, Medium, High, Impossible},
		Hints: map[string][]string{
			Low:        {"Check-then-set is not atomic.", "Send the code (in your inbox) to /redeem many times in parallel (xargs -P). Two redeems = flag."},
			Medium:     {"Same bug, slightly narrower window.", "Fire 20+ parallel requests at once."},
			High:       {"The window is small but still open.", "Use high concurrency (50+ parallel) to win the race."},
			Impossible: {"The critical section is locked per player; only one redeem wins."},
		},
		Source: map[string]string{
			Low:        `if used=="1" {deny}; sleep; set used=1; n++ // wide TOCTOU window`,
			Medium:     `if used=="1" {deny}; sleep(short); set used=1; n++`,
			High:       `if used=="1" {deny}; set used=1; n++ // tiny window`,
			Impossible: `mu.Lock(); defer mu.Unlock(); if used=="1"{deny}; set used=1`,
		},
		New: newLab13,
	})
}

func newLab13(env Env) http.Handler {
	const id = "13"
	mux := http.NewServeMux()
	mountLevel(mux, env, id)

	var mapMu sync.Mutex
	locks := map[int64]*sync.Mutex{}
	lockFor := func(pid int64) *sync.Mutex {
		mapMu.Lock()
		defer mapMu.Unlock()
		if locks[pid] == nil {
			locks[pid] = &sync.Mutex{}
		}
		return locks[pid]
	}

	send := func(pid int64, lv string) string {
		code := otp.SecureNumeric(6)
		env.Set(pid, id, lv, "otp", code)
		env.Set(pid, id, lv, "used", "0")
		env.Set(pid, id, lv, "redeems", "0")
		env.Deliver(pid, "email", "you@corp.test", "One-time redemption code", "Code: "+code)
		return code
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		if _, ok := env.Get(pid, id, lv, "otp"); !ok {
			send(pid, lv)
		}
		body := fmt.Sprintf(`<p class="intro">%s</p>
<p>A one-time code is in your <a href="/inbox">inbox</a>. Redeem at POST <code>/lab/%s/redeem</code> (field <code>otp</code>). Redeeming it more than once is the goal.</p>
%s
<form method="post" action="/lab/%s/send"><button type="submit">Issue a fresh code</button></form>
%s`, E(labSummary(id)), id, LevelPicker(id, lv), id, resetBtn(id))
		Page(w, id, "L-13 Race Condition on OTP Verify", lv, body)
	})

	mux.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		send(pid, env.Level(pid, id))
		http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /redeem", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := env.Level(pid, id)
		stored, ok := env.Get(pid, id, lv, "otp")
		if !ok {
			stored = send(pid, lv)
		}
		if r.FormValue("otp") != stored {
			Page(w, id, "L-13 — Result", lv, `<p class="bad">Wrong code.</p>`)
			return
		}

		if lv == Impossible {
			mu := lockFor(pid)
			mu.Lock()
			defer mu.Unlock()
		}

		used, _ := env.Get(pid, id, lv, "used")
		if used == "1" {
			Page(w, id, "L-13 — Result", lv, `<p class="bad">Already redeemed.</p>`)
			return
		}
		// Non-atomic window between the check above and the write below.
		switch lv {
		case Low:
			time.Sleep(60 * time.Millisecond)
		case Medium:
			time.Sleep(25 * time.Millisecond)
		case High:
			time.Sleep(12 * time.Millisecond)
		}
		env.Set(pid, id, lv, "used", "1")
		rv, _ := env.Get(pid, id, lv, "redeems")
		n, _ := strconv.Atoi(rv)
		n++
		env.Set(pid, id, lv, "redeems", strconv.Itoa(n))

		if n >= 2 && lv != Impossible {
			Page(w, id, "L-13 — Result", lv, fmt.Sprintf(`<p class="good">Double-redeem — this code has now been redeemed %d times.</p>`, n)+flagBox(env.Flag(pid, id, lv)))
			return
		}
		Page(w, id, "L-13 — Result", lv, fmt.Sprintf(`<p class="good">Redeemed (count=%d).</p>`, n))
	})

	return mux
}
