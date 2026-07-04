package cardhash

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"unicode"
)

const cardHashV1Prefix = "v1:"

// Normalize returns the canonical form used only for hashing and matching.
// It intentionally preserves internal spacing and case because card secrets can
// be case-sensitive.
func Normalize(secret string) string {
	normalized := strings.ReplaceAll(secret, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	normalized = strings.TrimFunc(normalized, unicode.IsSpace)
	normalized = strings.TrimPrefix(normalized, "\ufeff")
	return normalized
}

// Generate returns a deterministic card hash for duplicate detection. Blank
// normalized secrets do not produce a hash.
func Generate(secret string) (string, bool) {
	normalized := Normalize(secret)
	if normalized == "" {
		return "", false
	}
	sum := sha256.Sum256([]byte("bigtools-card-secret-v1\x00" + normalized))
	return cardHashV1Prefix + hex.EncodeToString(sum[:]), true
}
