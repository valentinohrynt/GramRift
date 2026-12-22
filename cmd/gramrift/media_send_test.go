package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/valentinohrynt/GramRift/internal/store"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestMediaIdempotencyReplayConflictAndStatus(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	input := mediaSendInput{Thread: "456", Name: "photo.jpg", Data: []byte("fixture-image"), Voice: false, Reply: "mid.inbound"}
	calls := 0
	submit := func(context.Context, string, string, []byte, bool, string) (instagram.Object, error) {
		calls++
		return instagram.Object{"message_id": "mid.media1"}, nil
	}
	post := func(key string, in mediaSendInput) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/send/media", nil).WithContext(context.Background())
		w := httptest.NewRecorder()
		sendMediaOnce(w, r, db, "123", key, in, submit, nil)
		return w
	}
	first := post("media-key-01", input)
	if first.Code != http.StatusOK || calls != 1 || !strings.Contains(first.Body.String(), "mid.media1") {
		t.Fatal(first.Code, first.Body.String(), calls)
	}
	replay := post("media-key-01", input)
	if replay.Code != http.StatusOK || replay.Body.String() != first.Body.String() || calls != 1 {
		t.Fatal("replay", replay.Code, replay.Body.String(), calls)
	}
	changed := input
	changed.Data = []byte("different-image")
	if w := post("media-key-01", changed); w.Code != http.StatusConflict || calls != 1 {
		t.Fatal("conflict", w.Code, w.Body.String(), calls)
	}
	status := func(account, expected, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/send/media/status?account_id="+expected, nil)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		mediaSendStatus(w, r, db, account)
		return w
	}
	if w := status("123", "123", "media-key-01"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"state":"acknowledged"`) || !strings.Contains(w.Body.String(), `"message_id":"mid.media1"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := status("123", "999", "media-key-01"); w.Code != http.StatusConflict {
		t.Fatal(w.Code)
	}
	if w := status("123", "123", "media-key-missing"); w.Code != http.StatusNotFound {
		t.Fatal(w.Code)
	}
	if w := status("123", "123", "bad"); w.Code != http.StatusBadRequest {
		t.Fatal(w.Code)
	}
}

func TestMediaIdempotencyUnknownAndKnownFailure(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	input := mediaSendInput{Thread: "456", Name: "photo.jpg", Data: []byte("fixture-image")}
	calls := 0
	unknown := func(context.Context, string, string, []byte, bool, string) (instagram.Object, error) {
		calls++
		return nil, &instagram.MediaError{Stage: "send", Reason: "upstream timeout", OutcomeUnknown: true}
	}
	post := func(key string, submit mediaSendFunc) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/send/media", nil)
		w := httptest.NewRecorder()
		sendMediaOnce(w, r, db, "123", key, input, submit, nil)
		return w
	}
	first := post("media-key-02", unknown)
	if first.Code != http.StatusBadGateway || calls != 1 || !strings.Contains(first.Body.String(), `"outcome_unknown":true`) || !strings.Contains(first.Body.String(), `"state":"unknown"`) {
		t.Fatal(first.Code, first.Body.String(), calls)
	}
	replay := post("media-key-02", unknown)
	if replay.Code != http.StatusBadGateway || calls != 1 || !strings.Contains(replay.Body.String(), `"outcome_unknown":true`) {
		t.Fatal("unknown replay", replay.Code, replay.Body.String(), calls)
	}
	record, err := db.FindMediaSend(context.Background(), "123", textSendKeyHash("media-key-02"))
	if err != nil || record.State != "unknown" {
		t.Fatal(record, err)
	}
	known := func(context.Context, string, string, []byte, bool, string) (instagram.Object, error) {
		calls++
		return nil, &instagram.MediaError{Stage: "upload", Reason: "rejected before DM", OutcomeUnknown: false}
	}
	if w := post("media-key-03", known); w.Code != http.StatusBadGateway || calls != 2 || !strings.Contains(w.Body.String(), `"outcome_unknown":false`) {
		t.Fatal(w.Code, w.Body.String(), calls)
	}
	succeed := func(context.Context, string, string, []byte, bool, string) (instagram.Object, error) {
		calls++
		return instagram.Object{"message_id": "mid.media3"}, nil
	}
	if w := post("media-key-03", succeed); w.Code != http.StatusOK || calls != 3 || !strings.Contains(w.Body.String(), "mid.media3") {
		t.Fatal("retry after known pre-send failure", w.Code, w.Body.String(), calls)
	}
}

func TestMediaIdempotencyConcurrentSending(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	first := make(chan *httptest.ResponseRecorder, 1)
	input := mediaSendInput{Thread: "456", Name: "photo.jpg", Data: []byte("fixture-image")}
	go func() {
		r := httptest.NewRequest(http.MethodPost, "/send/media", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		sendMediaOnce(w, r, db, "123", "media-key-04", input, func(ctx context.Context, _ string, _ string, _ []byte, _ bool, _ string) (instagram.Object, error) {
			close(started)
			select {
			case <-release:
				return instagram.Object{"message_id": "mid.media4"}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}, nil)
		first <- w
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("request did not reach upstream")
	}
	r := httptest.NewRequest(http.MethodPost, "/send/media", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	sendMediaOnce(w, r, db, "123", "media-key-04", input, nil, nil)
	if w.Code != http.StatusAccepted || !strings.Contains(w.Body.String(), `"state":"sending"`) {
		t.Fatal("concurrent", w.Code, w.Body.String())
	}
	close(release)
	select {
	case result := <-first:
		if result.Code != http.StatusOK {
			t.Fatal(result.Code, result.Body.String())
		}
	case <-ctx.Done():
		t.Fatal("first request did not finish")
	}
}
