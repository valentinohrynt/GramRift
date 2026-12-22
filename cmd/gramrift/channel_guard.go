package main

import (
	"net/http"

	"github.com/valentinohrynt/GramRift/internal/gateway"
)

func rejectGroupThread(w http.ResponseWriter, g *gateway.Gateway, thread string) bool {
	if g == nil {
		return false
	}
	if isGroup, known := g.ThreadIsGroup(thread); known && isGroup {
		fail(w, http.StatusConflict, "group conversations are not supported for this operation")
		return true
	}
	return false
}
