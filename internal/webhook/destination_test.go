package webhook

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/valentinohrynt/GramRift/internal/store"
)

func TestSlowReceiverDoesNotDelayAnotherReceiver(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	defer stop()
	slowEntered := make(chan struct{}, 1)
	fastReceived := make(chan bool, 1)
	secret := "local-fixture-signing-key-32-characters"
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case slowEntered <- struct{}{}:
		default:
		}
		<-ctx.Done()
	}))
	defer slow.Close()
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		valid := err == nil && r.Header.Get("X-Hub-Signature-256") == Signature(secret, string(body)) &&
			r.Header.Get("X-GramRift-Event-ID") == "fixture-event"
		select {
		case fastReceived <- valid:
		default:
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer fast.Close()
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	targets := slow.URL + "\n" + fast.URL
	if err := db.Save(ctx, "123", 1, 1, "fixture-event", "message.received", map[string]any{"message_id": "m1"}, targets); err != nil {
		t.Fatal(err)
	}
	filter, err := NewFilter("message", "false")
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		Run(ctx, db, targets, secret, filter)
	}()
	defer func() { stop(); <-finished }()
	select {
	case <-slowEntered:
	case <-ctx.Done():
		t.Fatal("slow receiver did not start")
	}
	select {
	case valid := <-fastReceived:
		if !valid {
			t.Fatal("signature or event ID changed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("healthy receiver was blocked by the slow receiver")
	}
}

func TestQueueDiagnosticsRemainAccountScoped(t *testing.T) {
	ctx := context.Background()
	db, err := store.Open(filepath.Join(t.TempDir(), "gateway.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()

	active := "https://active.example.test/webhook"
	removed := "https://removed.example.test/webhook"
	if err := db.Save(ctx, "123", 0, 0, "first-event", "message.deleted", nil, active+"\n"+removed); err != nil {
		t.Fatal(err)
	}
	if err := db.Save(ctx, "999", 0, 0, "other-event", "message.deleted", nil, active); err != nil {
		t.Fatal(err)
	}
	if err := db.SkipRemovedDue(ctx, nil); err != nil {
		t.Fatal(err)
	}
	queue, err := db.DeliveryQueue(ctx, "123")
	if err != nil || queue.Pending != 2 || queue.OldestPendingAt == nil {
		t.Fatalf("paused delivery must retain pending rows: %+v, %v", queue, err)
	}
	if err := db.SkipRemovedDue(ctx, []string{active}); err != nil {
		t.Fatal(err)
	}
	queue, err = db.DeliveryQueue(ctx, "123")
	if err != nil || queue.Pending != 1 || queue.Dead != 0 {
		t.Fatalf("removed URL must be skipped: %+v, %v", queue, err)
	}
	queue, err = db.DeliveryQueue(ctx, "999")
	if err != nil || queue.Pending != 1 || queue.Dead != 0 {
		t.Fatalf("other account must retain its own pending row: %+v, %v", queue, err)
	}
}
