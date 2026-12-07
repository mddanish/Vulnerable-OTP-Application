// Command vulnotp runs the Vulnerable OTP Application v2 — a deliberately
// insecure training platform for learning OTP and 2FA attack techniques.
//
// It binds to localhost by default. Do not expose it to untrusted networks.
package main

import (
	"flag"
	"log"
	"os"

	"vulnotp/internal/platform"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	dbPath := flag.String("db", "vulnotp.db", "path to the SQLite database file")
	seed := flag.Bool("seed", false, "insert demo players, invites and solves on startup")
	flag.Parse()

	if err := platform.Run(platform.Config{
		Addr:      *addr,
		DBPath:    *dbPath,
		AdminUser: os.Getenv("VULNOTP_ADMIN_USER"),
		AdminPass: os.Getenv("VULNOTP_ADMIN_PASS"),
		Secret:    os.Getenv("VULNOTP_FLAG_SECRET"),
		Seed:      *seed,
	}); err != nil {
		log.Fatal(err)
	}
}
