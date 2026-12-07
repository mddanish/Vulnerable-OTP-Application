package platform

import (
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *Server) getLogin(w http.ResponseWriter, r *http.Request) {
	s.rn.render(w, "login", view{Title: "Sign in", Flash: s.flash(r)})
}

func (s *Server) getRegister(w http.ResponseWriter, r *http.Request) {
	s.rn.render(w, "register", view{Title: "Register", Flash: s.flash(r)})
}

func (s *Server) postLogin(w http.ResponseWriter, r *http.Request) {
	u := strings.TrimSpace(r.FormValue("username"))
	p, hash, err := s.store.PlayerByUsername(u)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.FormValue("password"))) != nil {
		http.Redirect(w, r, "/login?msg=Invalid+credentials", http.StatusSeeOther)
		return
	}
	if p.Banned {
		http.Redirect(w, r, "/login?msg=Account+banned", http.StatusSeeOther)
		return
	}
	s.startSession(w, p.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (s *Server) postRegister(w http.ResponseWriter, r *http.Request) {
	invite := strings.TrimSpace(r.FormValue("invite"))
	u := strings.TrimSpace(r.FormValue("username"))
	pw := r.FormValue("password")

	switch {
	case u == "" || len(u) > 32:
		s.redirErr(w, r, "/register", "Username must be 1–32 characters")
		return
	case len(pw) < 6:
		s.redirErr(w, r, "/register", "Password must be at least 6 characters")
		return
	}
	if _, _, err := s.store.PlayerByUsername(u); err == nil {
		s.redirErr(w, r, "/register", "Username taken")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		s.redirErr(w, r, "/register", "Server error")
		return
	}
	// Create the player, then consume the invite. If the invite is invalid,
	// roll back by deleting the just-created player.
	id, err := s.store.CreatePlayer(u, string(hash), false)
	if err != nil {
		s.redirErr(w, r, "/register", "Username taken")
		return
	}
	if !s.store.UseInvite(invite, id) {
		s.store.DeletePlayer(id)
		s.redirErr(w, r, "/register", "Invalid or used invite code")
		return
	}
	s.startSession(w, id)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("vsession"); err == nil {
		s.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "vsession", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) startSession(w http.ResponseWriter, pid int64) {
	tok, err := s.store.CreateSession(pid)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "vsession", Value: tok, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) redirErr(w http.ResponseWriter, r *http.Request, to, msg string) {
	http.Redirect(w, r, to+"?msg="+urlEscape(msg), http.StatusSeeOther)
}
