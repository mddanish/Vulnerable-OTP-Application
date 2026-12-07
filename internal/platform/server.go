package platform

import (
	"context"
	"net/http"

	"vulnotp/internal/labs"
	"vulnotp/web"
)

type ctxKey int

const pidKey ctxKey = iota

// Server is the platform HTTP application. It also implements labs.Env.
type Server struct {
	store *Store
	rn    *renderer
}

func newServer(store *Store, rn *renderer) *Server {
	return &Server{store: store, rn: rn}
}

// ---- labs.Env implementation ----

func (s *Server) PlayerID(r *http.Request) int64 {
	if v, ok := r.Context().Value(pidKey).(int64); ok {
		return v
	}
	return 0
}

func (s *Server) Level(pid int64, lab string) string {
	if v, ok := s.store.SGet(pid, lab, "_", "__level"); ok {
		return v
	}
	return labs.Low
}

func (s *Server) SetLevel(pid int64, lab, level string) {
	s.store.SSet(pid, lab, "_", "__level", level)
}

func (s *Server) Get(pid int64, lab, level, key string) (string, bool) {
	return s.store.SGet(pid, lab, level, key)
}
func (s *Server) Set(pid int64, lab, level, key, value string) { s.store.SSet(pid, lab, level, key, value) }
func (s *Server) Del(pid int64, lab, level, key string)        { s.store.SDel(pid, lab, level, key) }
func (s *Server) ResetLab(pid int64, lab string)               { s.store.SResetLab(pid, lab) }

func (s *Server) Deliver(pid int64, channel, recipient, subject, body string) {
	s.store.Deliver(pid, channel, recipient, subject, body)
}

func (s *Server) Flag(pid int64, lab, level string) string {
	if level == labs.Impossible {
		return ""
	}
	return makeFlag(s.store.secret, pid, lab, level)
}

// ---- routing ----

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()

	// Static assets.
	if sfs, err := web.Static(); err == nil {
		mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sfs))))
	}

	// Public auth routes.
	mux.HandleFunc("GET /login", s.getLogin)
	mux.HandleFunc("POST /login", s.postLogin)
	mux.HandleFunc("GET /register", s.getRegister)
	mux.HandleFunc("POST /register", s.postRegister)
	mux.HandleFunc("GET /logout", s.logout)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
	})

	// Authenticated platform routes.
	mux.Handle("GET /dashboard", s.auth(http.HandlerFunc(s.dashboard)))
	mux.Handle("GET /scoreboard", s.auth(http.HandlerFunc(s.scoreboard)))
	mux.Handle("GET /inbox", s.auth(http.HandlerFunc(s.inbox)))
	mux.Handle("POST /inbox/clear", s.auth(http.HandlerFunc(s.inboxClear)))
	mux.Handle("POST /submit", s.auth(http.HandlerFunc(s.submitFlag)))
	mux.Handle("GET /source", s.auth(http.HandlerFunc(s.source)))
	mux.Handle("POST /hint", s.auth(http.HandlerFunc(s.hint)))

	// Admin routes.
	mux.Handle("GET /admin", s.admin(http.HandlerFunc(s.adminHome)))
	mux.Handle("POST /admin/invite", s.admin(http.HandlerFunc(s.adminInvite)))
	mux.Handle("POST /admin/ban", s.admin(http.HandlerFunc(s.adminBan)))
	mux.Handle("POST /admin/delete", s.admin(http.HandlerFunc(s.adminDelete)))
	mux.Handle("POST /admin/reset-scoreboard", s.admin(http.HandlerFunc(s.adminResetScore)))
	mux.Handle("POST /admin/hint-cost", s.admin(http.HandlerFunc(s.adminHintCost)))
	mux.Handle("GET /admin/export.csv", s.admin(http.HandlerFunc(s.adminExportCSV)))

	// Labs.
	for _, l := range labs.All() {
		prefix := "/lab/" + l.ID
		h := http.StripPrefix(prefix, l.New(s))
		mux.Handle(prefix+"/", s.auth(h))
		// Redirect the bare prefix to the trailing-slash form.
		id := l.ID
		mux.HandleFunc("GET /lab/"+id, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/lab/"+id+"/", http.StatusSeeOther)
		})
	}

	return mux
}

// auth loads the session player and injects the player ID into the context.
func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := s.currentPlayer(r)
		if p == nil || p.Banned {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), pidKey, p.ID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) admin(next http.Handler) http.Handler {
	return s.auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := s.currentPlayer(r)
		if p == nil || !p.IsAdmin {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (s *Server) currentPlayer(r *http.Request) *Player {
	c, err := r.Cookie("vsession")
	if err != nil {
		return nil
	}
	pid, ok := s.store.SessionPlayer(c.Value)
	if !ok {
		return nil
	}
	p, err := s.store.PlayerByID(pid)
	if err != nil {
		return nil
	}
	return p
}

func (s *Server) flash(r *http.Request) string { return r.URL.Query().Get("msg") }
