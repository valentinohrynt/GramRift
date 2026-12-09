package store
import("context";"database/sql";"encoding/json";"errors";"time")
func resolveJournalReply(ctx context.Context,tx *sql.Tx,account string,m map[string]any)error{
 q,ok:=m["reply_to"].(map[string]any);if !ok||q["available"]==true||q["type"]=="ephemeral"{return nil}
 id,_:=q["message_id"].(string);thread,_:=m["thread_fbid"].(string);if id==""||thread==""{return nil}
 var body string
 e:=tx.QueryRowContext(ctx,"SELECT body FROM events WHERE account=? AND kind IN ('message.received','message.sent') AND json_extract(body,'$.data.thread_fbid')=? AND (json_extract(body,'$.data.message_id')=? OR json_extract(body,'$.data.item_id')=?) ORDER BY created DESC LIMIT 1",account,thread,id,id).Scan(&body)
 if e==sql.ErrNoRows{return nil};if e!=nil{return e}
 var raw struct{Data map[string]any `json:"data"`};if e=json.Unmarshal([]byte(body),&raw);e!=nil{return e}
 if raw.Data["type"]=="ephemeral"{return nil}
 for _,k:=range []string{"type","text","attachments","links","share","content_type"}{if v,ok:=raw.Data[k];ok{q[k]=v}}
 q["body"]=raw.Data["text"];q["available"]=true;q["source"]="journal";return nil
}
func indexMedia(ctx context.Context,tx *sql.Tx,account,body string,incoming bool)error{
 for _,path:=range []string{"$.data.attachments","$.data.reply_to.attachments"}{
 _,e:=tx.ExecContext(ctx,"INSERT INTO media_refs(account,id,kind,url,created,incoming) SELECT ?,json_extract(value,'$.id'),json_extract(value,'$.type'),json_extract(value,'$.source_url'),?,? FROM json_each(?,?) WHERE length(json_extract(value,'$.id'))=64 AND json_extract(value,'$.source_url') IS NOT NULL ON CONFLICT(account,id) DO UPDATE SET incoming=MAX(media_refs.incoming,excluded.incoming)",account,time.Now().Unix(),incoming,body,path);if e!=nil{return e}
 };return nil
}
type MediaRef struct{ID,Kind,URL,Hash string;Created int64;Attempted int}
func(s *Store) MediaRef(ctx context.Context,account,id string)(MediaRef,error){
 var v MediaRef;e:=s.DB.QueryRowContext(ctx,"SELECT id,kind,url,hash,created,attempted FROM media_refs WHERE account=? AND id=?",account,id).Scan(&v.ID,&v.Kind,&v.URL,&v.Hash,&v.Created,&v.Attempted);return v,e
}
func(s *Store) PendingMedia(ctx context.Context,account string,kinds []string,since int64)(MediaRef,error){
 var v MediaRef;b,_:=json.Marshal(kinds);e:=s.DB.QueryRowContext(ctx,"SELECT id,kind,url,hash,created,attempted FROM media_refs WHERE account=? AND incoming=1 AND attempted=0 AND hash='' AND created>=? AND kind IN (SELECT value FROM json_each(?)) ORDER BY created,id LIMIT 1",account,since,string(b)).Scan(&v.ID,&v.Kind,&v.URL,&v.Hash,&v.Created,&v.Attempted);return v,e
}
func(s *Store) MarkMediaAttempt(ctx context.Context,account,id string)error{_,e:=s.DB.ExecContext(ctx,"UPDATE media_refs SET attempted=1 WHERE account=? AND id=?",account,id);return e}
func(s *Store) MediaBytes(ctx context.Context,account,hash string)(string,[]byte,error){var mime string;var b []byte;e:=s.DB.QueryRowContext(ctx,"SELECT mime,bytes FROM media_blobs WHERE account=? AND hash=?",account,hash).Scan(&mime,&b);return mime,b,e}
func(s *Store) MediaUsage(ctx context.Context,account string)(int64,error){var n int64;e:=s.DB.QueryRowContext(ctx,"SELECT COALESCE(SUM(length(bytes)),0) FROM media_blobs WHERE account=?",account).Scan(&n);return n,e}
func(s *Store) CacheMedia(ctx context.Context,account,id,hash,mime string,b []byte,quota int64)error{
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var usage int64;var exists int
 if e=tx.QueryRowContext(ctx,"SELECT COALESCE(SUM(length(bytes)),0) FROM media_blobs").Scan(&usage);e!=nil{return e}
 if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM media_blobs WHERE account=? AND hash=?)",account,hash).Scan(&exists);e!=nil{return e}
 if exists==0&&usage+int64(len(b))>quota{return errors.New("media cache quota reached")}
 if _,e=tx.ExecContext(ctx,"INSERT OR IGNORE INTO media_blobs(account,hash,mime,bytes,created) VALUES(?,?,?,?,?)",account,hash,mime,b,time.Now().Unix());e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE media_refs SET hash=?,attempted=1 WHERE account=? AND id=?",hash,account,id);e!=nil{return e};return tx.Commit()
}
func(s *Store) PurgeMedia(ctx context.Context,before int64)error{
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"UPDATE media_refs SET hash='',attempted=1 WHERE EXISTS (SELECT 1 FROM media_blobs b WHERE b.account=media_refs.account AND b.hash=media_refs.hash AND b.created<?)",before);e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"DELETE FROM media_blobs WHERE created<?",before);e!=nil{return e};return tx.Commit()
}
func(s *Store) Message(ctx context.Context,account,id string)(map[string]any,error){
 var b string;e:=s.DB.QueryRowContext(ctx,"SELECT body FROM events WHERE account=? AND kind IN ('message.received','message.sent') AND (json_extract(body,'$.data.message_id')=? OR json_extract(body,'$.data.item_id')=?) ORDER BY created DESC LIMIT 1",account,id,id).Scan(&b);if e!=nil{return nil,e}
 var m map[string]any;d:=json.Unmarshal([]byte(b),&m);return m,d
}

func(s *Store) MediaCounts(ctx context.Context,account string)(map[string]int64,error){
 var total,cached,attempted int64;e:=s.DB.QueryRowContext(ctx,"SELECT COUNT(*),COALESCE(SUM(CASE WHEN hash<>'' THEN 1 ELSE 0 END),0),COALESCE(SUM(CASE WHEN hash='' AND attempted=1 THEN 1 ELSE 0 END),0) FROM media_refs WHERE account=?",account).Scan(&total,&cached,&attempted);return map[string]int64{"total":total,"cached":cached,"attempted_or_cleared":attempted,"not_attempted":total-cached-attempted},e
}
