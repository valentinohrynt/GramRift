package instagram

import (
	"encoding/base64"
	"strings"
)

const publicMessagePrefix = "mid.grt1."

// karatSafeMessageID mirrors the legacy validator used by Karat and similar
// consumers. Upstream Instagram web message IDs may contain '$' (for example
// mid.$cAE...), which that validator rejects.
func karatSafeMessageID(id string) bool {
	if len(id) == 0 || len(id) > 191 {
		return false
	}
	for _, r := range id {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			continue
		}
		switch r {
		case '_', ':', '.', '-':
			continue
		}
		return false
	}
	return true
}

// PublicMessageID returns a stable, reversible, upstream-derived message ID
// that remains within the legacy Karat validator and ChiChi's identifier
// limits. IDs that are already compatible are returned unchanged.
func PublicMessageID(id string) string {
	if id == "" || karatSafeMessageID(id) || len(id) > 135 {
		return id
	}
	encoded := publicMessagePrefix + base64.RawURLEncoding.EncodeToString([]byte(id))
	if len(encoded) > 191 || !karatSafeMessageID(encoded) {
		return id
	}
	return encoded
}

// CanonicalMessageID restores an upstream message ID from a PublicMessageID
// alias. Unrecognized or malformed values are returned unchanged.
func CanonicalMessageID(id string) string {
	if !strings.HasPrefix(id, publicMessagePrefix) {
		return id
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(id, publicMessagePrefix))
	if err != nil || len(raw) == 0 || len(raw) > 512 {
		return id
	}
	canonical := string(raw)
	if !strings.HasPrefix(canonical, "mid.") || !opaqueMessageID(canonical) {
		return id
	}
	return canonical
}

func opaqueMessageID(s string) bool {
	if len(s) > 512 {
		return false
	}
	for _, r := range s {
		if r <= 0x20 || r > 0x7e {
			return false
		}
	}
	return true
}
