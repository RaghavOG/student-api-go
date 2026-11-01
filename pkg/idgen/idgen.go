package idgen

import (
	"crypto/rand"
	"fmt"
	"io"
)

// NewUUID generates an RFC 4122 compliant Version 4 UUID using cryptographically secure random bytes.
func NewUUID() string {
	var uuid [16]byte
	_, err := io.ReadFull(rand.Reader, uuid[:])
	if err != nil {
		// Fallback should crypto/rand ever fail (rare system entropy failure)
		panic(fmt.Sprintf("failed to generate random bytes for UUID: %v", err))
	}

	// Set version 4 (bits 4-7 of time_hi_and_version to 0100)
	uuid[6] = (uuid[6] & 0x0f) | 0x40
	// Set variant 1 (bits 6-7 of clock_seq_hi_and_reserved to 10)
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4],
		uuid[4:6],
		uuid[6:8],
		uuid[8:10],
		uuid[10:16],
	)
}
