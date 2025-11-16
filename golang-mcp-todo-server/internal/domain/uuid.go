package domain

import (
	"crypto/rand"
	"fmt"
)

// GenerateUUID generates a simple UUID v4
func GenerateUUID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		// Fallback to a pseudo-random UUID if crypto/rand fails
		return fmt.Sprintf("task-%d", randomInt())
	}

	// Set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// randomInt returns a simple random integer (fallback)
func randomInt() int64 {
	b := make([]byte, 8)
	rand.Read(b)
	var n int64
	for i, v := range b {
		n |= int64(v) << uint(8*i)
	}
	if n < 0 {
		n = -n
	}
	return n
}
