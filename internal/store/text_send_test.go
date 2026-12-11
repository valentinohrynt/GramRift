package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestInterruptedTextSendNeedsAnExactOutgoingEcho(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "gateway.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := db.ReserveTextSend(ctx, "123", "key", "request", "456", "context-1")
	if err != nil || !ok {
		t.Fatalf("reserve: %t %v", ok, err)
	}
	if err := db.DB.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()

	assertState := func(want string) TextSend {
		t.Helper()
		row, err := db.FindTextSend(ctx, "123", "key")
		if row.State != want || err != nil {
			t.Fatalf("state: %q, want %q (%v)", row.State, want, err)
		}
		return row
	}
	assertState("unknown")
	if _, err := db.FindTextSend(ctx, "999", "key"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("account isolation: %v", err)
	}
	if ok, err := db.ReserveTextSend(ctx, "123", "key", "request", "456", "context-2"); ok || err != nil {
		t.Fatalf("retry acquired a second reservation: %v %v", ok, err)
	}
	save := func(id, kind, sender, thread, contextID string) {
		t.Helper()
		data := map[string]any{"message_id": id, "sender_id": sender, "thread_fbid": thread, "client_context": contextID}
		if err := db.Save(ctx, "123", 0, 0, id, kind, data, ""); err != nil {
			t.Fatal(err)
		}
	}
	save("wrong-sender", "message.sent", "999", "456", "context-1")
	save("wrong-thread", "message.sent", "123", "777", "context-1")
	save("incoming", "message.received", "123", "456", "context-1")
	save("other-send", "message.sent", "123", "456", "context-2")
	assertState("unknown")
	save("match", "message.sent", "123", "456", "context-1")
	if got := string(assertState("acknowledged").Response); got != `{"message_id":"match"}` {
		t.Fatalf("echo result: %s", got)
	}
	if err := db.FinishTextSend(ctx, "123", "key", "", nil); err != nil {
		t.Fatal(err)
	}
	assertState("acknowledged")
}
