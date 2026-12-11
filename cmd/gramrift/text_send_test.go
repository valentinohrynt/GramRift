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
