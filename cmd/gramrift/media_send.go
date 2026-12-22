package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/valentinohrynt/GramRift/internal/store"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

const mediaSendFailure = "media send failed or outcome unknown; check inbox before retrying"

type mediaSendInput struct {
	Thread string
	Name   string
	Data   []byte
	Voice  bool
	Reply  string
}

type mediaSendFunc func(context.Context, string, string, []byte, bool, string) (instagram.Object, error)
type mediaFailureRecorder func(stage, reason string, unknown bool)

func mediaRequestHash(input mediaSendInput) string {
	sum := sha256.Sum256(input.Data)
	body, _ := json.Marshal([5]string{
		input.Thread, input.Reply, strconv.FormatBool(input.Voice),
		hex.EncodeToString(sum[:]), strconv.Itoa(len(input.Data)),
	})
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:])
}

func mediaSendStatus(w http.ResponseWriter, r *http.Request, db *store.Store, account string) {
	keys := r.Header.Values("Idempotency-Key")
	if len(keys) != 1 || !textKeyPattern.MatchString(keys[0]) {
		fail(w, http.StatusBadRequest, "valid Idempotency-Key required")
		return
	}
	expected := r.URL.Query().Get("account_id")
	if expected == "" {
		fail(w, http.StatusBadRequest, "account_id required")
		return
	}
	if account != expected {
		fail(w, http.StatusConflict, "Instagram account does not match this profile")
		return
	}
	record, err := db.FindMediaSend(r.Context(), account, textSendKeyHash(keys[0]))
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusNotFound, "send not found")
		return
	}
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "send journal unavailable")
		return
	}
	result := map[string]string{"state": record.State}
	if record.State == "sending" {
		write(w, http.StatusAccepted, result)
		return
	}
	if record.State == "acknowledged" {
		result["message_id"] = instagram.PublicMessageID(record.MessageID)
	}
	write(w, http.StatusOK, result)
}

func sendMediaOnce(w http.ResponseWriter, r *http.Request, db *store.Store, account, key string, input mediaSendInput, submit mediaSendFunc, record mediaFailureRecorder) {
	input.Reply = canonicalReplyID(input.Reply)
	requestHash := mediaRequestHash(input)
	if key == "" {
		if submit == nil {
			fail(w, http.StatusConflict, "DM stream is not connected")
			return
		}
		out, err := submit(r.Context(), input.Thread, input.Name, input.Data, input.Voice, input.Reply)
		if err != nil {
			stage, reason, unknown := instagram.ExplainMediaError(err)
			if record != nil {
				record(stage, reason, unknown)
			}
			write(w, http.StatusBadGateway, map[string]any{
				"error": "Media " + stage + ": " + reason, "stage": stage, "outcome_unknown": unknown,
			})
			return
		}
		write(w, http.StatusOK, publicMessageResponse(out))
		return
	}
	if db == nil {
		fail(w, http.StatusServiceUnavailable, "send journal unavailable")
		return
	}
	if account == "" {
		fail(w, http.StatusConflict, "DM stream is not connected")
		return
	}
	keyHash := textSendKeyHash(key)
	findExisting := func() bool {
		record, err := db.FindMediaSend(r.Context(), account, keyHash)
		if errors.Is(err, sql.ErrNoRows) {
			return false
		}
		if err != nil {
			fail(w, http.StatusServiceUnavailable, "send journal unavailable")
			return true
		}
		writeMediaSend(w, record, requestHash)
		return true
	}
	if findExisting() {
		return
	}
	if submit == nil {
		fail(w, http.StatusConflict, "DM stream is not connected")
		return
	}
	if r.Context().Err() != nil {
		return
	}
	reserveCtx, reserveCancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
	won, err := db.ReserveMediaSend(reserveCtx, account, keyHash, requestHash, input.Thread)
	reserveCancel()
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "send journal unavailable")
		return
	}
	if !won {
		findExisting()
		return
	}
	// Keep the upstream operation alive if the HTTP client disconnects so the
	// durable journal can record the confirmed or unknown outcome.
	sendCtx, sendCancel := context.WithTimeout(context.WithoutCancel(r.Context()), 40*time.Second)
	out, sendErr := submit(sendCtx, input.Thread, input.Name, input.Data, input.Voice, input.Reply)
	sendCancel()
	if sendErr == nil && instagram.Str(out["message_id"]) == "" {
		sendErr = &instagram.MediaError{Stage: "send", Reason: "Instagram did not return a message ID", OutcomeUnknown: true}
	}
	persistCtx, persistCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer persistCancel()
	if sendErr == nil {
		response, _ := json.Marshal(out)
		if err := db.FinishMediaSend(persistCtx, account, keyHash, instagram.Str(out["message_id"]), response); err != nil {
			write(w, http.StatusServiceUnavailable, map[string]any{"error": "could not persist send outcome", "outcome_unknown": true})
			return
		}
		write(w, http.StatusOK, publicMessageResponse(out))
		return
	}
	stage, reason, unknown := instagram.ExplainMediaError(sendErr)
	if record != nil {
		record(stage, reason, unknown)
	}
	if !unknown {
		// The send mutation was not attempted; allow the same key to retry.
		if err := db.ReleaseMediaSend(persistCtx, account, keyHash); err != nil {
			write(w, http.StatusServiceUnavailable, map[string]any{"error": "could not persist send outcome", "outcome_unknown": true})
			return
		}
		write(w, http.StatusBadGateway, map[string]any{
			"error": "Media " + stage + ": " + reason, "stage": stage, "outcome_unknown": false,
		})
		return
	}
	payload := map[string]any{
		"error": "Media " + stage + ": " + reason, "stage": stage,
		"outcome_unknown": true, "state": "unknown",
	}
	if err := db.FinishMediaSend(persistCtx, account, keyHash, "", json.RawMessage(mustJSON(payload))); err != nil {
		write(w, http.StatusServiceUnavailable, map[string]any{"error": "could not persist send outcome", "outcome_unknown": true})
		return
	}
	write(w, http.StatusBadGateway, payload)
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func writeMediaSend(w http.ResponseWriter, record store.MediaSend, requestHash string) {
	if record.RequestHash != requestHash {
		fail(w, http.StatusConflict, "idempotency key was already used for a different media message")
		return
	}
	switch record.State {
	case "acknowledged":
		write(w, http.StatusOK, publicMessageResponseJSON(record.Response))
	case "sending":
		write(w, http.StatusAccepted, map[string]string{"state": "sending"})
	default:
		var payload map[string]any
		if len(record.Response) > 0 && json.Unmarshal(record.Response, &payload) == nil {
			payload["outcome_unknown"] = true
			if payload["state"] == nil {
				payload["state"] = "unknown"
			}
			write(w, http.StatusBadGateway, payload)
			return
		}
		write(w, http.StatusBadGateway, map[string]any{"error": mediaSendFailure, "outcome_unknown": true, "state": "unknown"})
	}
}
