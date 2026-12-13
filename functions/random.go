package oauthdebugger

import (
	"crypto/rand"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-"

// letterIdxMask keeps the low 6 bits of a random byte, enough to index letterBytes.
const letterIdxMask = 1<<6 - 1

// RandomString gives a cryptographically secure random string of n runes
func RandomString(n int) string {
	b := make([]byte, n)
	buf := make([]byte, n)
	for i := 0; i < n; {
		if _, err := rand.Read(buf); err != nil {
			panic("crypto/rand failed: " + err.Error())
		}
		for _, r := range buf {
			// Rejection sampling avoids biasing toward any character.
			if idx := int(r & letterIdxMask); idx < len(letterBytes) {
				b[i] = letterBytes[idx]
				i++
				if i == n {
					break
				}
			}
		}
	}

	return string(b)
}
