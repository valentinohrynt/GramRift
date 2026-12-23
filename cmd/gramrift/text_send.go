package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/valentinohrynt/GramRift/internal/store"
	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

const textSendFailure = "send failed or outcome unknown; check inbox before retrying"

var textKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._~-]{8,128}$`)

type textSendInput struct {
	Thread  string `json:"thread_fbid"`
	Chat    string `json:"chat_id"`
	Text    string `json:"text"`
	Message string `json:"message"`
	Reply   string `json:"reply_to_message_id"`
}

func sendTextHandler(w http.ResponseWriter, r *http.Request, profile *runtimeProfile) {
	var input textSendInput
	if safeInput(r, &input) != nil {
		fail(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if input.Thread == "" {
		input.Thread = input.Chat
	}
	if input.Text == "" {
		input.Text = input.Message
	}
	input.Reply = canonicalReplyID(input.Reply)
	if strings.TrimSpace(input.Thread) == "" || strings.TrimSpace(input.Text) == "" || len(input.Text) > 10000 {
		fail(w, http.StatusBadRequest, "valid chat_id and message required")
		return
	}
	if rejectGroupThread(w, profile.g, input.Thread) {
		return
	}
	keys := r.Header.Values("Idempotency-Key")
	if len(keys) == 0 {
		client, err := profile.g.Client()
		if err != nil {
			fail(w, http.StatusConflict, err.Error())
			return
		}
		result, err := client.SendText(r.Context(), input.Thread, input.Text, input.Reply)
		if err != nil {
			fail(w, http.StatusBadGateway, textSendFailure)
			return
		}
		write(w, http.StatusOK, publicMessageResponse(result))
		return
	}
	if len(keys) != 1 || !textKeyPattern.MatchString(keys[0]) {
		fail(w, http.StatusBadRequest, "Idempotency-Key must contain 8–128 letters, digits or . _ ~ -")
		return
	}
	account := textSendAccount(profile)
	client, session, err := profile.g.ClientSession()
	var submit func(context.Context, string) (instagram.Object, error)
	if err == nil && client.Session().AccountID == account {
		submit = func(ctx context.Context, contextID string) (instagram.Object, error) {
			return client.SendTextWithContextID(ctx, input.Thread, input.Text, input.Reply, contextID)
		}
	}
	sendTextOnce(w, r, profile.s, account, keys[0], input, session, submit)
}

func textSendAccount(profile *runtimeProfile) string {
	account := profile.g.Account()
	if account == "" {
		account, _ = profile.g.SessionInfo()["account_id"].(string)
	}
	return account
}

func textSendKeyHash(key string) string {
	digest := sha256.Sum256([]byte(key))
	return hex.EncodeToString(digest[:])
}

func textSendStatus(w http.ResponseWriter, r *http.Request, db *store.Store, account string) {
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
	record, err := db.FindTextSend(r.Context(), account, textSendKeyHash(keys[0]))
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

func sendTextOnce(w http.ResponseWriter, r *http.Request, db *store.Store, account, key string, input textSendInput,
	session context.Context, submit func(context.Context, string) (instagram.Object, error)) {
	if account == "" {
		fail(w, http.StatusConflict, "DM stream is not connected")
		return
	}
	keyHash := textSendKeyHash(key)
	body, _ := json.Marshal([3]string{input.Thread, input.Text, input.Reply})
	requestDigest := sha256.Sum256(body)
	requestHash := hex.EncodeToString(requestDigest[:])
	record, err := db.FindTextSend(r.Context(), account, keyHash)
	if err == nil {
		writeTextSend(w, record, requestHash)
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusServiceUnavailable, "send journal unavailable")
		return
	}
	if submit == nil || session == nil || session.Err() != nil {
		fail(w, http.StatusConflict, "DM stream is not connected")
		return
	}
	if r.Context().Err() != nil {
		return
	}
	contextID := instagram.NewTextContext()
	reserve, stop := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Second)
	won, err := db.ReserveTextSend(reserve, account, keyHash, requestHash, input.Thread, contextID)
	stop()
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "send journal unavailable")
		return
	}
	if won {
		// A lost HTTP connection must not interrupt journaling. Disconnecting
		// the Instagram session still cancels the upstream operation.
		ctx, cancel := context.WithTimeout(session, 40*time.Second)
		result, sendErr := submit(ctx, contextID)
		cancel()
		if sendErr != nil {
			reason := sendErr.Error()
			if len(reason) > 300 {
				reason = reason[:300]
			}
			log.Printf("text send failure stage=upstream reason=%q outcome_unknown=true", reason)
		}
		messageID := ""
		var response json.RawMessage
		if sendErr == nil {
			messageID = instagram.Str(result["message_id"])
			response, _ = json.Marshal(result)
		}
		ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := db.FinishTextSend(ctx, account, keyHash, messageID, response); err != nil {
			write(w, http.StatusServiceUnavailable, map[string]any{"error": "could not persist send outcome", "outcome_unknown": true})
			return
		}
		record, err = db.FindTextSend(ctx, account, keyHash)
	} else {
		record, err = db.FindTextSend(r.Context(), account, keyHash)
	}
	if err != nil {
		fail(w, http.StatusServiceUnavailable, "send journal unavailable")
		return
	}
	writeTextSend(w, record, requestHash)
}

func writeTextSend(w http.ResponseWriter, record store.TextSend, requestHash string) {
	if record.RequestHash != requestHash {
		fail(w, http.StatusConflict, "idempotency key was already used for a different message")
		return
	}
	switch record.State {
	case "acknowledged":
		write(w, http.StatusOK, publicMessageResponseJSON(record.Response))
	case "sending":
		write(w, http.StatusAccepted, map[string]string{"state": "sending"})
	default:
		write(w, http.StatusBadGateway, map[string]any{"error": textSendFailure, "outcome_unknown": true, "state": "unknown"})
	}
}
