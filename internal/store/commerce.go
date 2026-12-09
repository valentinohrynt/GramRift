package store
import("context";"database/sql";"encoding/json";"time")
type PrivateReply struct{
 State string `json:"state"`
 MessageID string `json:"message_id,omitempty"`
 Updated int64 `json:"updated_at_unix"`
}
func(s *Store) ObservedComment(ctx context.Context,account,professional,id string)(map[string]any,error){
 var b string;e:=s.DB.QueryRowContext(ctx,"SELECT body FROM events WHERE account=? AND kind='comment.received' AND json_extract(body,'$.data.comment_id')=? AND json_extract(body,'$.data.professional_id')=? ORDER BY created DESC LIMIT 1",account,id,professional).Scan(&b)
 if e!=nil{return nil,e};var v struct{Data map[string]any `json:"data"`};e=json.Unmarshal([]byte(b),&v);return v.Data,e
}
func(s *Store) PrivateReplyStatus(ctx context.Context,account,professional,id string)(PrivateReply,error){
 var v PrivateReply;e:=s.DB.QueryRowContext(ctx,"SELECT state,message_id,updated FROM private_replies WHERE account=? AND professional=? AND comment=?",account,professional,id).Scan(&v.State,&v.MessageID,&v.Updated)
 if e==sql.ErrNoRows{return PrivateReply{State:"not_attempted"},nil};if v.State=="sending"{v.State="unknown"};return v,e
}
func(s *Store) ClaimPrivateReply(ctx context.Context,account,professional,id string)(bool,error){
 r,e:=s.DB.ExecContext(ctx,"INSERT OR IGNORE INTO private_replies(account,professional,comment,state,updated) VALUES(?,?,?,'sending',?)",account,professional,id,time.Now().Unix());if e!=nil{return false,e};n,e:=r.RowsAffected();return n==1,e
}
func(s *Store) CompletePrivateReply(ctx context.Context,account,professional,id,state,mid string)error{
 _,e:=s.DB.ExecContext(ctx,"UPDATE private_replies SET state=?,message_id=?,updated=? WHERE account=? AND professional=? AND comment=? AND state='sending'",state,mid,time.Now().Unix(),account,professional,id);return e
}

func(s *Store) ObservedWebComment(ctx context.Context,account,id string)(map[string]any,error){var b string;e:=s.DB.QueryRowContext(ctx,"SELECT body FROM events WHERE account=? AND kind='comment.received' AND json_extract(body,'$.data.comment_id')=? AND json_extract(body,'$.data.source')='experimental_web' ORDER BY created DESC LIMIT 1",account,id).Scan(&b);if e!=nil{return nil,e};var v struct{Data map[string]any `json:"data"`};e=json.Unmarshal([]byte(b),&v);return v.Data,e}
