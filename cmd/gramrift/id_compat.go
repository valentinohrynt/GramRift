package main

import (
	"encoding/json"
	"strings"

	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

// publicMessageResponse returns a response copy with message_id expressed in
// the shared Karat/ChiChi-compatible public identifier format.
func publicMessageResponse(v any) any {
	out, ok := v.(map[string]any)
	if !ok {
		return v
	}
	copy := make(map[string]any, len(out))
	for k, val := range out {
		copy[k] = val
	}
	if id := instagram.Str(copy["message_id"]); id != "" {
		copy["message_id"] = instagram.PublicMessageID(id)
	}
	return copy
}

func publicMessageResponseJSON(raw json.RawMessage) json.RawMessage {
	var m map[string]any
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if len(raw) == 0 || dec.Decode(&m) != nil {
		return raw
	}
	if id := instagram.Str(m["message_id"]); id != "" {
		m["message_id"] = instagram.PublicMessageID(id)
	}
	b, err := json.Marshal(m)
	if err != nil {
		return raw
	}
	return b
}

// transformNestedMessageIDs maps message_id fields in API responses to the
// public identifier format without touching attachment, comment or thread IDs.
func transformNestedMessageIDs(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if k == "message_id" {
				if id := instagram.Str(val); id != "" {
					x[k] = instagram.PublicMessageID(id)
				}
				continue
			}
			transformNestedMessageIDs(val)
		}
	case []any:
		for _, item := range x {
			transformNestedMessageIDs(item)
		}
	}
}

func canonicalReplyID(id string) string {
	return instagram.CanonicalMessageID(id)
}
