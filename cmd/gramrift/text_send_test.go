package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/valentinohrynt/GramRift/internal/store"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestTextRetryUsesOneUpstreamSubmission(t *testing.T) {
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
	call := func(account, text string, send func(context.Context, string) (instagram.Object, error)) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/send/message", nil).WithContext(ctx)
		res := httptest.NewRecorder()
		sendTextOnce(res, req, db, account, "test-key-01", textSendInput{Thread: "456", Text: text}, ctx, send)
		return res
	}
	go func() {
		first <- call("123", "original", func(ctx context.Context, _ string) (instagram.Object, error) {
			close(started)
			select {
			case <-release:
				return instagram.Object{"message_id": "mid.123", "timestamp_ms": "1000"}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		})
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("request did not reach the upstream call")
	}
	if res := call("123", "original", nil); res.Code != http.StatusAccepted {
		t.Errorf("concurrent retry: %d %s", res.Code, res.Body)
	}
	if res := call("123", "changed", nil); res.Code != http.StatusConflict {
		t.Errorf("different payload: %d %s", res.Code, res.Body)
	}
	if res := call("999", "original", nil); res.Code != http.StatusConflict {
		t.Errorf("a different account read this result: %d %s", res.Code, res.Body)
	}
	close(release)
	var result *httptest.ResponseRecorder
	select {
	case result = <-first:
	case <-ctx.Done():
		t.Fatal("send did not complete")
	}
	replay := call("123", "original", nil)
	if result.Code != http.StatusOK || replay.Code != http.StatusOK || result.Body.String() != replay.Body.String() {
		t.Fatalf("first: %d %s, replay: %d %s", result.Code, result.Body, replay.Code, replay.Body)
	}
}

func TestTextSendStatusReadsOnlyMatchingAccountAndKey(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	ctx := context.Background()
	const key = "fixture-text-key"
	hash := textSendKeyHash(key)
	query := func(account, expected, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/send/message/status?account_id="+expected, nil)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		textSendStatus(w, r, db, account)
		return w
	}
	check := func(response *httptest.ResponseRecorder, expected int, body string) {
		t.Helper()
		if response.Code != expected || (body != "" && response.Body.String() != body+"\n") {
			t.Fatalf("status lookup: %d %s", response.Code, response.Body)
		}
	}
	check(query("123", "999", key), http.StatusConflict, "")
	check(query("123", "123", key), http.StatusNotFound, "")
	reserved, err := db.ReserveTextSend(ctx, "123", hash, "fixture-payload", "456", "fixture-context")
	if err != nil || !reserved {
		t.Fatalf("reservation: %v %v", reserved, err)
	}
	check(query("123", "123", key), http.StatusAccepted, `{"state":"sending"}`)
	if err := db.FinishTextSend(ctx, "123", hash, "mid.1", []byte(`{"message_id":"mid.1","timestamp_ms":"1000"}`)); err != nil {
		t.Fatal(err)
	}
	check(query("123", "123", key), http.StatusOK, `{"message_id":"mid.1","state":"acknowledged"}`)
	check(query("999", "999", key), http.StatusNotFound, "")
	request := httptest.NewRequest(http.MethodGet, "/send/message/status?account_id=123", nil)
	for _, scope := range []string{"send", "chatbot", "read", "comment", "social"} {
		if allowed := keyAllowed(appKey{Scope: scope}, request); allowed != (scope == "send" || scope == "chatbot") {
			t.Errorf("scope %q status access: %v", scope, allowed)
		}
	}
}
