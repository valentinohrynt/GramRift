package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/valentinohrynt/GramRift/internal/store"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestPublicMessageIDAliasesForKaratAndChiChi(t *testing.T) {
	raw := "mid.$cAEAY8m5CvDeozz-6jAx5y4aQQd_a"
	public := instagram.PublicMessageID(raw)
	if public == raw || instagram.CanonicalMessageID(public) != raw {
		t.Fatal(public)
	}
	response := publicMessageResponse(instagram.Object{"message_id": raw, "timestamp_ms": "1000"})
	body, _ := json.Marshal(response)
	if strings.Contains(string(body), "$") || !strings.Contains(string(body), public) {
		t.Fatal(string(body))
	}
	if canonicalReplyID(public) != raw || canonicalReplyID(raw) != raw {
		t.Fatal("canonicalization failed")
	}
	record := store.MediaSend{RequestHash: "fixture", State: "acknowledged", MessageID: raw, Response: json.RawMessage(`{"message_id":"` + raw + `"}`)}
	w := httptest.NewRecorder()
	writeMediaSend(w, record, "fixture")
	var out map[string]any
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &out) != nil || out["message_id"] != public {
		t.Fatal(w.Code, w.Body.String(), out)
	}
}

func TestTextJournalReturnsCompatiblePublicMessageID(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	ctx := context.Background()
	raw := "mid.$cAEAY8m5CvDeozz-6jAx5y4aQQd_a"
	key := "compat-key-01"
	input := textSendInput{Thread: "456", Text: "hello", Reply: "mid.grt1.invalid"}
	input.Reply = canonicalReplyID(input.Reply)
	submit := func(context.Context, string) (instagram.Object, error) {
		return instagram.Object{"message_id": raw, "timestamp_ms": "1000"}, nil
	}
	r := httptest.NewRequest(http.MethodPost, "/send/message", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	sendTextOnce(w, r, db, "123", key, input, ctx, submit)
	if w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}
	var response map[string]any
	if json.Unmarshal(w.Body.Bytes(), &response) != nil || response["message_id"] != instagram.PublicMessageID(raw) {
		t.Fatal(w.Body.String())
	}
	record, err := db.FindTextSend(ctx, "123", textSendKeyHash(key))
	if err != nil || record.MessageID != raw {
		t.Fatal("journal should retain canonical upstream ID", record, err)
	}
	req := httptest.NewRequest(http.MethodGet, "/send/message/status?account_id=123", nil)
	req.Header.Set("Idempotency-Key", key)
	status := httptest.NewRecorder()
	textSendStatus(status, req, db, "123")
	var st map[string]any
	if status.Code != http.StatusOK || json.Unmarshal(status.Body.Bytes(), &st) != nil || st["message_id"] != instagram.PublicMessageID(raw) {
		t.Fatal(status.Code, status.Body.String())
	}
}
