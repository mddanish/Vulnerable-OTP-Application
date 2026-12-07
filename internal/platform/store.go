package platform

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
)

// Store wraps the database with typed helpers.
type Store struct {
	db     *sql.DB
	secret []byte
}

// Player is a platform account.
type Player struct {
	ID       int64
	Username string
	IsAdmin  bool
	Banned   bool
}

// ScoreRow is one scoreboard entry.
type ScoreRow struct {
	Rank     int
	Username string
	Score    int
	Solves   int
}

// Message is one fake-inbox delivery.
type Message struct {
	ID        int64
	Channel   string
	Recipient string
	Subject   string
	Body      string
	CreatedAt string
}

// Invite is an invite code row.
type Invite struct {
	Code   string
	UsedBy sql.NullInt64
	UsedAt sql.NullString
}

func randToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// ---- players ----

func (s *Store) CreatePlayer(username, hash string, admin bool) (int64, error) {
	a := 0
	if admin {
		a = 1
	}
	res, err := s.db.Exec(`INSERT INTO players(username,pass_hash,is_admin) VALUES(?,?,?)`, username, hash, a)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) playerRow(q string, arg any) (*Player, string, error) {
	var p Player
	var hash string
	var isAdmin, banned int
	err := s.db.QueryRow(q, arg).Scan(&p.ID, &p.Username, &hash, &isAdmin, &banned)
	if err != nil {
		return nil, "", err
	}
	p.IsAdmin = isAdmin == 1
	p.Banned = banned == 1
	return &p, hash, nil
}

func (s *Store) PlayerByUsername(u string) (*Player, string, error) {
	return s.playerRow(`SELECT id,username,pass_hash,is_admin,banned FROM players WHERE username=?`, u)
}

func (s *Store) PlayerByID(id int64) (*Player, error) {
	p, _, err := s.playerRow(`SELECT id,username,pass_hash,is_admin,banned FROM players WHERE id=?`, id)
	return p, err
}

func (s *Store) ListPlayers() ([]Player, error) {
	rows, err := s.db.Query(`SELECT id,username,is_admin,banned FROM players ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Player
	for rows.Next() {
		var p Player
		var a, b int
		if err := rows.Scan(&p.ID, &p.Username, &a, &b); err != nil {
			return nil, err
		}
		p.IsAdmin = a == 1
		p.Banned = b == 1
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) SetBanned(id int64, banned bool) error {
	b := 0
	if banned {
		b = 1
	}
	_, err := s.db.Exec(`UPDATE players SET banned=? WHERE id=? AND is_admin=0`, b, id)
	return err
}

func (s *Store) DeletePlayer(id int64) error {
	_, err := s.db.Exec(`DELETE FROM players WHERE id=? AND is_admin=0`, id)
	if err != nil {
		return err
	}
	for _, t := range []string{"sessions", "solves", "hint_unlocks", "lab_state", "messages"} {
		if _, err := s.db.Exec(`DELETE FROM `+t+` WHERE player_id=?`, id); err != nil {
			return err
		}
	}
	return nil
}

// ---- sessions ----

func (s *Store) CreateSession(pid int64) (string, error) {
	tok := randToken(32)
	_, err := s.db.Exec(`INSERT INTO sessions(token,player_id) VALUES(?,?)`, tok, pid)
	return tok, err
}

func (s *Store) SessionPlayer(tok string) (int64, bool) {
	var pid int64
	err := s.db.QueryRow(`SELECT player_id FROM sessions WHERE token=?`, tok).Scan(&pid)
	if err != nil {
		return 0, false
	}
	return pid, true
}

func (s *Store) DeleteSession(tok string) { s.db.Exec(`DELETE FROM sessions WHERE token=?`, tok) }

// ---- invites ----

func (s *Store) CreateInvite(code string, by int64) error {
	_, err := s.db.Exec(`INSERT INTO invites(code,created_by) VALUES(?,?)`, code, by)
	return err
}

// UseInvite consumes a code if it exists and is unused.
func (s *Store) UseInvite(code string, by int64) bool {
	res, err := s.db.Exec(`UPDATE invites SET used_by=?, used_at=datetime('now') WHERE code=? AND used_by IS NULL`, by, code)
	if err != nil {
		return false
	}
	n, _ := res.RowsAffected()
	return n == 1
}

func (s *Store) ListInvites() ([]Invite, error) {
	rows, err := s.db.Query(`SELECT code,used_by,used_at FROM invites ORDER BY rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invite
	for rows.Next() {
		var in Invite
		if err := rows.Scan(&in.Code, &in.UsedBy, &in.UsedAt); err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

// ---- solves ----

func (s *Store) RecordSolve(pid int64, lab, level string, points int) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO solves(player_id,lab,level,points) VALUES(?,?,?,?)`, pid, lab, level, points)
	return err
}

func (s *Store) HasSolve(pid int64, lab, level string) bool {
	var one int
	err := s.db.QueryRow(`SELECT 1 FROM solves WHERE player_id=? AND lab=? AND level=?`, pid, lab, level).Scan(&one)
	return err == nil
}

func (s *Store) Scoreboard() ([]ScoreRow, error) {
	rows, err := s.db.Query(`
SELECT p.username,
 COALESCE((SELECT SUM(points) FROM solves s WHERE s.player_id=p.id),0)
 - COALESCE((SELECT SUM(cost) FROM hint_unlocks h WHERE h.player_id=p.id),0) AS score,
 COALESCE((SELECT COUNT(*) FROM solves s WHERE s.player_id=p.id),0) AS solves
FROM players p WHERE p.is_admin=0
ORDER BY score DESC, solves DESC, p.username ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScoreRow
	i := 0
	for rows.Next() {
		i++
		var r ScoreRow
		if err := rows.Scan(&r.Username, &r.Score, &r.Solves); err != nil {
			return nil, err
		}
		r.Rank = i
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) ResetScoreboard() error {
	if _, err := s.db.Exec(`DELETE FROM solves`); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM hint_unlocks`)
	return err
}

// ---- hints ----

func (s *Store) UnlockHint(pid int64, lab, level string, idx, cost int) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO hint_unlocks(player_id,lab,level,idx,cost) VALUES(?,?,?,?,?)`, pid, lab, level, idx, cost)
	return err
}

func (s *Store) HintsUnlocked(pid int64, lab, level string) map[int]bool {
	out := map[int]bool{}
	rows, err := s.db.Query(`SELECT idx FROM hint_unlocks WHERE player_id=? AND lab=? AND level=?`, pid, lab, level)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var i int
		if rows.Scan(&i) == nil {
			out[i] = true
		}
	}
	return out
}

// ---- lab state ----

func (s *Store) SSet(pid int64, lab, level, key, val string) {
	s.db.Exec(`INSERT INTO lab_state(player_id,lab,level,key,value) VALUES(?,?,?,?,?)
ON CONFLICT(player_id,lab,level,key) DO UPDATE SET value=excluded.value`, pid, lab, level, key, val)
}

func (s *Store) SGet(pid int64, lab, level, key string) (string, bool) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM lab_state WHERE player_id=? AND lab=? AND level=? AND key=?`, pid, lab, level, key).Scan(&v)
	if err != nil {
		return "", false
	}
	return v, true
}

func (s *Store) SDel(pid int64, lab, level, key string) {
	s.db.Exec(`DELETE FROM lab_state WHERE player_id=? AND lab=? AND level=? AND key=?`, pid, lab, level, key)
}

func (s *Store) SResetLab(pid int64, lab string) {
	s.db.Exec(`DELETE FROM lab_state WHERE player_id=? AND lab=?`, pid, lab)
}

// ---- messages (fake inbox) ----

func (s *Store) Deliver(pid int64, channel, recipient, subject, body string) {
	s.db.Exec(`INSERT INTO messages(player_id,channel,recipient,subject,body) VALUES(?,?,?,?,?)`, pid, channel, recipient, subject, body)
}

func (s *Store) Messages(pid int64) ([]Message, error) {
	rows, err := s.db.Query(`SELECT id,channel,recipient,subject,body,created_at FROM messages WHERE player_id=? ORDER BY id DESC`, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Channel, &m.Recipient, &m.Subject, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) ClearMessages(pid int64) {
	s.db.Exec(`DELETE FROM messages WHERE player_id=?`, pid)
}

// ---- settings ----

func (s *Store) Setting(key, def string) string {
	var v string
	if err := s.db.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v); err != nil {
		return def
	}
	return v
}

func (s *Store) SetSetting(key, val string) {
	s.db.Exec(`INSERT INTO settings(key,value) VALUES(?,?)
ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, val)
}
