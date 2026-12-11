package store

import (
	"context"
	"database/sql"
	"encoding/json"
)

const textSendSchema = `CREATE TABLE IF NOT EXISTS text_sends (
	account TEXT NOT NULL, key_hash TEXT NOT NULL, request_hash TEXT NOT NULL,
	thread TEXT NOT NULL, client_context TEXT NOT NULL, state TEXT NOT NULL,
	response TEXT NOT NULL DEFAULT 'null', message_id TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (account, key_hash), UNIQUE (account, client_context)
)`

type TextSend struct {
	RequestHash string
	State       string
	MessageID   string
	Response    json.RawMessage
}

func (s *Store) FindTextSend(ctx context.Context, account, keyHash string) (TextSend, error) {
	var send TextSend
	var raw string
	err := s.DB.QueryRowContext(ctx, `SELECT request_hash,state,message_id,response FROM text_sends
		WHERE account=? AND key_hash=?`, account, keyHash).Scan(&send.RequestHash, &send.State, &send.MessageID, &raw)
	send.Response = json.RawMessage(raw)
	return send, err
}

func (s *Store) ReserveTextSend(ctx context.Context, account, keyHash, requestHash, thread, clientContext string) (bool, error) {
	result, err := s.DB.ExecContext(ctx, `INSERT INTO text_sends(account,key_hash,request_hash,thread,client_context,state)
		VALUES(?,?,?,?,?,'sending') ON CONFLICT(account,key_hash) DO NOTHING`, account, keyHash, requestHash, thread, clientContext)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

func (s *Store) FinishTextSend(ctx context.Context, account, keyHash, messageID string, response json.RawMessage) error {
	if messageID == "" {
		_, err := s.DB.ExecContext(ctx, `UPDATE text_sends SET state='unknown'
			WHERE account=? AND key_hash=? AND state='sending'`, account, keyHash)
		return err
	}
	// A matching echo can arrive before the HTTP response. Keep its state on a
	// later failure, and keep the full upstream response when both IDs agree.
	_, err := s.DB.ExecContext(ctx, `UPDATE text_sends SET state='acknowledged',message_id=?,response=?
		WHERE account=? AND key_hash=? AND (state='sending' OR (state='acknowledged' AND message_id=?))`,
		messageID, string(response), account, keyHash, messageID)
	return err
}

func acknowledgeTextEcho(ctx context.Context, tx *sql.Tx, account string, message map[string]any) error {
	sender, _ := message["sender_id"].(string)
	messageID, _ := message["message_id"].(string)
	clientContext, _ := message["client_context"].(string)
	thread, _ := message["thread_id"].(string)
	fbid, _ := message["thread_fbid"].(string)
	if account == "" || sender != account || messageID == "" || clientContext == "" || (thread == "" && fbid == "") {
		return nil
	}
	payload, err := json.Marshal(map[string]string{"message_id": messageID})
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE text_sends SET state='acknowledged',message_id=?,response=?
		WHERE account=? AND client_context=? AND state IN ('sending','unknown') AND thread IN (?,?)`,
		messageID, string(payload), account, clientContext, thread, fbid)
	return err
}
