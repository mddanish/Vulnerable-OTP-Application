// Package otp provides OTP and TOTP helpers used by the labs.
//
// Several functions here are deliberately weak (predictable seeds, short
// codes). They exist so the labs can demonstrate real OTP weaknesses. Do not
// copy them into production code.
package otp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"math/big"
	mrand "math/rand"
	"strings"
	"time"
)

// SecureNumeric returns a cryptographically random numeric OTP of n digits.
func SecureNumeric(n int) string {
	if n <= 0 {
		n = 6
	}
	max := big.NewInt(1)
	for i := 0; i < n; i++ {
		max.Mul(max, big.NewInt(10))
	}
	v, err := rand.Int(rand.Reader, max)
	if err != nil {
		// Fall back to a fixed value only if the OS RNG fails.
		return strings.Repeat("0", n)
	}
	return fmt.Sprintf("%0*d", n, v)
}

// WeakTimeSeeded returns a predictable OTP seeded from the current second.
// An attacker who knows the server clock can reproduce it. Used by L-06.
func WeakTimeSeeded(n int) string {
	if n <= 0 {
		n = 6
	}
	r := mrand.New(mrand.NewSource(time.Now().Unix()))
	mod := 1
	for i := 0; i < n; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", n, r.Intn(mod))
}

// RandomSecret returns a base32 TOTP secret of the given byte length.
func RandomSecret(bytes int) string {
	if bytes <= 0 {
		bytes = 20
	}
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "AAAAAAAAAAAAAAAA"
	}
	return strings.TrimRight(base32.StdEncoding.EncodeToString(b), "=")
}

// TOTP computes a 6-digit TOTP code for the given base32 secret and time,
// using a 30-second step (RFC 6238, SHA-1).
func TOTP(secret string, t time.Time) string {
	return TOTPStep(secret, uint64(t.Unix())/30)
}

// TOTPStep computes the code for an explicit time step counter.
func TOTPStep(secret string, counter uint64) string {
	key, err := base32.StdEncoding.DecodeString(padBase32(strings.ToUpper(secret)))
	if err != nil {
		return ""
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	return fmt.Sprintf("%06d", code%1000000)
}

// ValidTOTP reports whether code matches the secret within +/- one step.
func ValidTOTP(secret, code string, t time.Time) bool {
	step := uint64(t.Unix()) / 30
	for _, c := range []uint64{step - 1, step, step + 1} {
		if TOTPStep(secret, c) == code {
			return true
		}
	}
	return false
}

func padBase32(s string) string {
	if m := len(s) % 8; m != 0 {
		s += strings.Repeat("=", 8-m)
	}
	return s
}
