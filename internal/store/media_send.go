package store

import (
	"context"
	"encoding/json"
)

const mediaSendSchema = `CREATE TABLE IF NOT EXISTS media_sends (
	account TEXT NOT NULL, key_hash TEXT NOT NULL, request_hash TEXT NOT NULL,
	thread TEXT NOT NULL, state TEXT NOT NULL, response TEXT NOT NULL DEFAULT 'null',
	message_id TEXT NOT NULL DEFAULT '', PRIMARY KEY (account, key_hash)
)`

type MediaSend struct {
	RequestHash string
	State       string
	MessageID   string
	Response    json.RawMessage
}

func (s *Store) FindMediaSend(ctx context.Context, account, keyHash string) (MediaSend, error) {
	var send MediaSend
	var raw string
	err := s.DB.QueryRowContext(ctx, `SELECT request_hash,state,message_id,response FROM media_sends
		WHERE account=? AND key_hash=?`, account, keyHash).Scan(&send.RequestHash, &send.State, &send.MessageID, &raw)
	send.Response = json.RawMessage(raw)
	return send, err
}

func (s *Store) ReserveMediaSend(ctx context.Context, account, keyHash, requestHash, thread string) (bool, error) {
	result, err := s.DB.ExecContext(ctx, `INSERT INTO media_sends(account,key_hash,request_hash,thread,state)
		VALUES(?,?,?,?,'sending') ON CONFLICT(account,key_hash) DO NOTHING`, account, keyHash, requestHash, thread)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

func (s *Store) FinishMediaSend(ctx context.Context, account, keyHash, messageID string, response json.RawMessage) error {
	if messageID == "" {
		_, err := s.DB.ExecContext(ctx, `UPDATE media_sends SET state='unknown',response=?
			WHERE account=? AND key_hash=? AND state='sending'`, string(response), account, keyHash)
		return err
	}
	_, err := s.DB.ExecContext(ctx, `UPDATE media_sends SET state='acknowledged',message_id=?,response=?
		WHERE account=? AND key_hash=? AND state='sending'`, messageID, string(response), account, keyHash)
	return err
}

// ReleaseMediaSend removes an unambiguous pre-send failure so the same key may
// be retried. It never removes a record after an upstream mutation attempt.
func (s *Store) ReleaseMediaSend(ctx context.Context, account, keyHash string) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM media_sends
		WHERE account=? AND key_hash=? AND state='sending'`, account, keyHash)
	return err
}
