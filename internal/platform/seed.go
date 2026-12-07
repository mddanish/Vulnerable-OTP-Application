package platform

import (
	"log"

	"vulnotp/internal/labs"

	"golang.org/x/crypto/bcrypt"
)

// seedDemo populates the database with demo players, invite codes and solves so
// the scoreboard and admin views are not empty in a fresh instance. It is
// idempotent: if the first demo player already exists, it does nothing.
//
// All demo players share the password below. This is mock data for local demos
// and workshops only.
const demoPassword = "Passw0rd!"

type demoPlayer struct {
	name   string
	solves []demoSolve
	hints  int // number of hints "unlocked" (cost deducted)
}

type demoSolve struct {
	lab   string
	level string
}

func seedDemo(store *Store) {
	if _, _, err := store.PlayerByUsername("demo_alpha"); err == nil {
		log.Printf("seed: demo data already present, skipping")
		return
	}

	// Spare invite codes for walk-up registration during a demo.
	for i := 0; i < 10; i++ {
		code := randToken(5)
		store.CreateInvite(code, 0)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("seed: hash failed: %v", err)
		return
	}

	players := []demoPlayer{
		{name: "demo_alpha", hints: 1, solves: []demoSolve{
			{"01", labs.Low}, {"01", labs.Medium}, {"01", labs.High},
			{"02", labs.Low}, {"05", labs.Low}, {"05", labs.Medium},
			{"07", labs.Low}, {"09", labs.Low}, {"09", labs.Medium},
		}},
		{name: "demo_bravo", hints: 2, solves: []demoSolve{
			{"01", labs.Low}, {"02", labs.Low}, {"02", labs.Medium},
			{"03", labs.Low}, {"06", labs.Low}, {"06", labs.Medium},
			{"11", labs.Low},
		}},
		{name: "demo_charlie", hints: 0, solves: []demoSolve{
			{"01", labs.Low}, {"04", labs.Low}, {"08", labs.Low},
			{"12", labs.Low}, {"14", labs.Low},
		}},
		{name: "demo_delta", hints: 3, solves: []demoSolve{
			{"01", labs.Low}, {"01", labs.Medium}, {"02", labs.Low},
			{"03", labs.Low}, {"03", labs.Medium}, {"03", labs.High},
			{"10", labs.Low}, {"10", labs.Medium}, {"13", labs.Low},
			{"13", labs.Medium}, {"13", labs.High},
		}},
		{name: "demo_echo", hints: 0, solves: []demoSolve{
			{"01", labs.Low},
		}},
	}

	hintCost := func() int { return 25 }
	for _, p := range players {
		id, err := store.CreatePlayer(p.name, string(hash), false)
		if err != nil {
			log.Printf("seed: create %s failed: %v", p.name, err)
			continue
		}
		for _, s := range p.solves {
			store.RecordSolve(id, s.lab, s.level, labs.Points(s.level))
		}
		for i := 0; i < p.hints; i++ {
			// Charge a hint against a lab the player did not solve, so the cost
			// shows up on the scoreboard.
			store.UnlockHint(id, "14", labs.High, i, hintCost())
		}
	}

	log.Printf("seed: created %d demo players (password %q) and 10 invite codes", len(players), demoPassword)
}
