package platform

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// makeFlag derives a per-player, per-lab, per-level flag. It is deterministic
// (so submission can be verified without storing every flag) but unguessable
// without the server secret, which stops players from sharing flags.
func makeFlag(secret []byte, pid int64, lab, level string) string {
	mac := hmac.New(sha256.New, secret)
	fmt.Fprintf(mac, "%d|%s|%s", pid, lab, level)
	return "FLAG{" + hex.EncodeToString(mac.Sum(nil))[:24] + "}"
}
