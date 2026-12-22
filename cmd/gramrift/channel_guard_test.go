package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/valentinohrynt/GramRift/internal/gateway"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestGroupThreadRejectedByMessageSend(t *testing.T) {
	g := gateway.New(context.Background(), t.TempDir(), "", "", nil)
	g.ObserveThread(instagram.Object{"thread_fbid": "222", "thread_id": "333", "is_group": true})
	for _, thread := range []string{"222", "333"} {
		p := &runtimeProfile{id: "default", g: g}
		req := httptest.NewRequest(http.MethodPost, "/send/message", strings.NewReader(`{"chat_id":"`+thread+`","message":"hi"}`))
		w := httptest.NewRecorder()
		sendTextHandler(w, req, p)
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "group conversation") {
			t.Fatalf("thread %s: %d %s", thread, w.Code, w.Body.String())
		}
	}
}
