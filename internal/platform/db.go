package platform

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS players (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	username   TEXT UNIQUE NOT NULL,
	pass_hash  TEXT NOT NULL,
	is_admin   INTEGER NOT NULL DEFAULT 0,
	banned     INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS invites (
	code       TEXT PRIMARY KEY,
	created_by INTEGER,
	used_by    INTEGER,
	used_at    TEXT
);

CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	player_id  INTEGER NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS solves (
	player_id INTEGER NOT NULL,
	lab       TEXT NOT NULL,
	level     TEXT NOT NULL,
	points    INTEGER NOT NULL,
	solved_at TEXT NOT NULL DEFAULT (datetime('now')),
	PRIMARY KEY (player_id, lab, level)
);

CREATE TABLE IF NOT EXISTS hint_unlocks (
	player_id INTEGER NOT NULL,
	lab       TEXT NOT NULL,
	level     TEXT NOT NULL,
	idx       INTEGER NOT NULL,
	cost      INTEGER NOT NULL,
	PRIMARY KEY (player_id, lab, level, idx)
);

CREATE TABLE IF NOT EXISTS lab_state (
	player_id INTEGER NOT NULL,
	lab       TEXT NOT NULL,
	level     TEXT NOT NULL,
	key       TEXT NOT NULL,
	value     TEXT NOT NULL,
	PRIMARY KEY (player_id, lab, level, key)
);

CREATE TABLE IF NOT EXISTS messages (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	player_id  INTEGER NOT NULL,
	channel    TEXT NOT NULL,
	recipient  TEXT NOT NULL,
	subject    TEXT NOT NULL,
	body       TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(0)")
	if err != nil {
		return nil, err
	}
	// SQLite allows a single writer; keep one connection to serialise writes
	// and avoid "database is locked" under concurrent lab traffic.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return db, nil
}

func mustExec(db *sql.DB, q string, args ...any) {
	if _, err := db.Exec(q, args...); err != nil {
		log.Fatalf("db exec failed: %v (query: %s)", err, q)
	}
}
