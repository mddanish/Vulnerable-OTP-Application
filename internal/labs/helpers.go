package labs

import "net/http"

// mountLevel registers the POST /level route that sets the player's chosen
// difficulty for a lab, then redirects back to the lab home.
func mountLevel(mux *http.ServeMux, env Env, labID string) {
	mux.HandleFunc("POST /level", func(w http.ResponseWriter, r *http.Request) {
		pid := env.PlayerID(r)
		lv := r.FormValue("level")
		switch lv {
		case Low, Medium, High, Impossible:
			env.SetLevel(pid, labID, lv)
		}
		http.Redirect(w, r, "/lab/"+labID+"/", http.StatusSeeOther)
	})
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		env.ResetLab(env.PlayerID(r), labID)
		http.Redirect(w, r, "/lab/"+labID+"/", http.StatusSeeOther)
	})
}

// flagBox renders a short block telling the player the exploit worked and
// showing the flag to submit on the dashboard.
func flagBox(flag string) string {
	return `<div class="flag"><strong>Exploit succeeded.</strong><br>
Your flag: <code>` + E(flag) + `</code><br>
Submit it on the <a href="/dashboard">dashboard</a> to score.</div>`
}

// resetBtn renders the per-lab reset control.
func resetBtn(labID string) string {
	return `<form method="post" action="/lab/` + labID + `/reset" class="reset">` +
		`<button type="submit">Reset this lab</button></form>`
}
