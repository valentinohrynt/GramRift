package webhook

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestFormattedMessageIDsCompatibleWithKaratAndChiChi(t *testing.T) {
	f, err := NewFilter("message,message.read,comment.received", "false")
	if err != nil {
		t.Fatal(err)
	}
	rawID := "mid.$cAEAY8m5CvDeozz-6jAx5y4aQQd_a"
	rawReply := "mid.$cAEAY8m5CvDeozzq8f2infVwwS27z"
	body := `{"id":"123:message.received:` + rawID + `","event":"message.received","account_id":"123","timestamp":"2026-12-22T10:00:00Z","data":{` +
		`"schema_version":2,"message_id":"` + rawID + `","thread_fbid":"456","thread_id":"340282366841710301244259907563565384826","thread_key":"113557723363800","is_group":false,"thread_type":"dm",` +
		`"sender_id":"789","text":"hello","content_type":"SlideMessageText","type":"text","attachments":[],"links":[],` +
		`"reply_to":{"message_id":"` + rawReply + `","available":false}}}`
	out, ok, err := f.Format(body)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	var envelope struct {
		Event     string         `json:"event"`
		DeviceID  string         `json:"device_id"`
		SessionID string         `json:"session_id"`
		ProfileID string         `json:"profile_id"`
		Platform  string         `json:"platform"`
		Payload   map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(out), &envelope); err != nil {
		t.Fatal(err)
	}
	p := envelope.Payload
	karat := regexp.MustCompile(`^[A-Za-z0-9_:.\-]{1,191}$`)
	if envelope.Event != "message" || envelope.DeviceID != "123" || envelope.SessionID != "default" || envelope.ProfileID != "default" || envelope.Platform != "instagram" {
		t.Fatal(envelope)
	}
	id, _ := p["id"].(string)
	mid, _ := p["message_id"].(string)
	if id != mid || !karat.MatchString(mid) || !regexp.MustCompile(`^[!-~]{1,191}$`).MatchString(id) {
		t.Fatal(id, mid)
	}
	if instagram.CanonicalMessageID(mid) != rawID {
		t.Fatal("message id not reversible", mid)
	}
	if p["chat_id"] != "456" || p["from"] != "789" || p["is_from_me"] != false || p["body"] != "hello" || p["timestamp"] == "" {
		t.Fatal(p)
	}
	if p["thread_id"] != "340282366841710301244259907563565384826" || p["thread_key"] != "113557723363800" || p["is_group"] != false || p["thread_type"] != "dm" {
		t.Fatal(p)
	}
	reply, _ := p["reply_to"].(map[string]any)
	replyID, _ := reply["message_id"].(string)
	if !karat.MatchString(replyID) || instagram.CanonicalMessageID(replyID) != rawReply {
		t.Fatal(reply)
	}
	if url, _ := p["shared_context_url"].(string); url != "" {
		t.Fatal("unexpected shared context", url)
	}

	readBody := `{"id":"evt-read","event":"message.read","account_id":"123","timestamp":"2026-12-22T10:00:00Z","data":{"message_id":"` + rawID + `","sender_id":"789","thread_fbid":"456"}}`
	readOut, ok, err := f.Format(readBody)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	var readEnvelope struct {
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal([]byte(readOut), &readEnvelope); err != nil {
		t.Fatal(err)
	}
	if rid, _ := readEnvelope.Payload["message_id"].(string); !karat.MatchString(rid) || instagram.CanonicalMessageID(rid) != rawID {
		t.Fatal(readEnvelope.Payload)
	}
	if rid, _ := readEnvelope.Payload["id"].(string); rid == "" || instagram.CanonicalMessageID(rid) != rawID {
		t.Fatal(readEnvelope.Payload)
	}
}
