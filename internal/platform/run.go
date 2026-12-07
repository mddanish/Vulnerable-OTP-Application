package platform

import (
	"log"
	"net/http"
	"strings"
	"time"

	// Labs register themselves via their init functions.
	_ "vulnotp/internal/labs"

	"golang.org/x/crypto/bcrypt"
)

// Config holds runtime options for the server.
type Config struct {
	Addr      string
	DBPath    string
	AdminUser string
	AdminPass string
	Secret    string
	Seed      bool // insert demo players, invites and solves on startup
}

// Run opens the database, seeds the admin and an initial invite, and serves.
func Run(cfg Config) error {
	db, err := openDB(cfg.DBPath)
	if err != nil {
		return err
	}
	store := &Store{db: db}

	// Stable flag secret: use the configured one, else reuse a stored one,
	// else generate and persist a new one.
	secret := cfg.Secret
	if secret == "" {
		secret = store.Setting("flag_secret", "")
		if secret == "" {
			secret = randToken(32)
			store.SetSetting("flag_secret", secret)
		}
	}
	store.secret = []byte(secret)

	if cfg.AdminUser == "" {
		cfg.AdminUser = "admin"
	}
	seedAdmin(store, cfg.AdminUser, cfg.AdminPass)
	ensureInitialInvite(store)
	if cfg.Seed {
		seedDemo(store)
	}

	rn, err := newRenderer()
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           newServer(store, rn).handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	if !isLocal(cfg.Addr) {
		log.Printf("WARNING: binding to %q exposes an intentionally vulnerable app beyond localhost. Use only on a trusted, isolated network.", cfg.Addr)
	}
	log.Printf("Vulnerable OTP v2 listening on http://%s", cfg.Addr)
	return srv.ListenAndServe()
}

func seedAdmin(store *Store, user, pass string) {
	if _, _, err := store.PlayerByUsername(user); err == nil {
		return // already exists
	}
	if pass == "" {
		pass = randToken(6)
		log.Printf("Generated admin account %q with password: %s", user, pass)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("cannot hash admin password: %v", err)
	}
	if _, err := store.CreatePlayer(user, string(hash), true); err != nil {
		log.Fatalf("cannot create admin: %v", err)
	}
}

func ensureInitialInvite(store *Store) {
	invites, _ := store.ListInvites()
	if len(invites) > 0 {
		return
	}
	code := randToken(5)
	store.CreateInvite(code, 0)
	log.Printf("Initial invite code (share with a player to register): %s", code)
}

func isLocal(addr string) bool {
	host := addr
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		host = addr[:i]
	}
	host = strings.Trim(host, "[]")
	return host == "" || host == "127.0.0.1" || host == "localhost" || host == "::1"
}
