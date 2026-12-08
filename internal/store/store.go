package store

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "os"
 "time"
 _ "modernc.org/sqlite"
)
type Store struct{DB *sql.DB}
func Open(path string)(*Store,error){
 db,e:=sql.Open("sqlite",path);if e!=nil{return nil,e};db.SetMaxOpenConns(1)
 for _,q:=range []string{
 "PRAGMA journal_mode=WAL","PRAGMA busy_timeout=5000",
 "CREATE TABLE IF NOT EXISTS cursors(account TEXT PRIMARY KEY, seq INTEGER NOT NULL, snapshot INTEGER NOT NULL)",
 "CREATE TABLE IF NOT EXISTS events(id TEXT PRIMARY KEY, account TEXT NOT NULL, kind TEXT NOT NULL, created INTEGER NOT NULL, body TEXT NOT NULL, target TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, next INTEGER NOT NULL DEFAULT 0, delivered INTEGER NOT NULL DEFAULT 0, dead INTEGER NOT NULL DEFAULT 0)",
 "CREATE INDEX IF NOT EXISTS events_delivery ON events(delivered,dead,next,created)",
 }{if _,e=db.Exec(q);e!=nil{db.Close();return nil,e}}
 _=os.Chmod(path,0600)
 return &Store{db},nil
}
func (s *Store) Cursor(ctx context.Context,account string)(seq,snapshot int64,e error){
 e=s.DB.QueryRowContext(ctx,"SELECT seq,snapshot FROM cursors WHERE account=?",account).Scan(&seq,&snapshot)
 if e==sql.ErrNoRows{e=nil};return
}
func (s *Store) Save(ctx context.Context,account string,seq,snapshot int64,id,kind string,data any,target string)error{
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if id!=""{
  b,e:=json.Marshal(map[string]any{"id":id,"event":kind,"account_id":account,"timestamp":time.Now().UTC().Format(time.RFC3339Nano),"data":data});if e!=nil{return e}
  _,e=tx.ExecContext(ctx,"INSERT OR IGNORE INTO events(id,account,kind,created,body,target,next) VALUES(?,?,?,?,?,?,?)",id,account,kind,time.Now().UnixMilli(),string(b),target,time.Now().Unix());if e!=nil{return e}
 }
 if seq>0{_,e=tx.ExecContext(ctx,"INSERT INTO cursors(account,seq,snapshot) VALUES(?,?,?) ON CONFLICT(account) DO UPDATE SET seq=excluded.seq,snapshot=excluded.snapshot WHERE excluded.seq>=cursors.seq",account,seq,snapshot);if e!=nil{return e}}
 return tx.Commit()
}
func (s *Store) ResetCursor(ctx context.Context,account string,seq,snapshot int64)error{
 _,e:=s.DB.ExecContext(ctx,"INSERT INTO cursors(account,seq,snapshot) VALUES(?,?,?) ON CONFLICT(account) DO UPDATE SET seq=excluded.seq,snapshot=excluded.snapshot",account,seq,snapshot);return e
}
type Delivery struct{ID,Body,Target string;Attempts int}
func (s *Store) Due(ctx context.Context)(Delivery,error){
 var d Delivery
 e:=s.DB.QueryRowContext(ctx,"SELECT id,body,target,attempts FROM events WHERE target<>'' AND delivered=0 AND dead=0 AND next<=? ORDER BY created LIMIT 1",time.Now().Unix()).Scan(&d.ID,&d.Body,&d.Target,&d.Attempts);return d,e
}
func (s *Store) Complete(ctx context.Context,d Delivery,ok bool)error{
 n:=d.Attempts+1;dead:=n>=10&&!ok;wait:=int64(1<<min(n,10))*5
 _,e:=s.DB.ExecContext(ctx,"UPDATE events SET attempts=?,delivered=?,dead=?,next=? WHERE id=?",n,ok,dead,time.Now().Unix()+wait,d.ID);return e
}
func (s *Store) Skip(ctx context.Context,id string)error{
 _,e:=s.DB.ExecContext(ctx,"UPDATE events SET target='' WHERE id=?",id);return e
}
func (s *Store) Recent(ctx context.Context,account string)([]map[string]any,error){
 rows,e:=s.DB.QueryContext(ctx,"SELECT body,attempts,delivered,dead,target FROM events WHERE account=? ORDER BY created DESC LIMIT 100",account);if e!=nil{return nil,e};defer rows.Close()
 out:=[]map[string]any{}
 for rows.Next(){var b,target string;var n,delivered,dead int;if e=rows.Scan(&b,&n,&delivered,&dead,&target);e!=nil{return nil,e};var m map[string]any;if e=json.Unmarshal([]byte(b),&m);e!=nil{return nil,e};m["delivery"]=map[string]any{"attempts":n,"delivered":delivered==1,"dead":dead==1,"configured":target!=""};out=append(out,m)}
 return out,rows.Err()
}

func (s *Store) RetryDead(ctx context.Context,account,id,target string)error{
 if account==""||target==""{return errors.New("account and target required")}
 r,e:=s.DB.ExecContext(ctx,"UPDATE events SET attempts=0,dead=0,next=? WHERE id=? AND account=? AND target=? AND dead=1 AND delivered=0",time.Now().Unix(),id,account,target);if e!=nil{return e}
 n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return errors.New("failed event not found")};return nil
}

type StreamEvent struct{Cursor int64;Body json.RawMessage}
func(s *Store) LatestCursor(ctx context.Context,account string)(int64,error){
 var n int64;e:=s.DB.QueryRowContext(ctx,"SELECT COALESCE(MAX(rowid),0) FROM events WHERE account=?",account).Scan(&n);return n,e
}
func(s *Store) After(ctx context.Context,account string,cursor int64)([]StreamEvent,error){
 rows,e:=s.DB.QueryContext(ctx,"SELECT rowid,body FROM events WHERE account=? AND rowid>? ORDER BY rowid LIMIT 100",account,cursor);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StreamEvent{};for rows.Next(){var v StreamEvent;var b string;if e=rows.Scan(&v.Cursor,&b);e!=nil{return nil,e};v.Body=json.RawMessage(b);out=append(out,v)};return out,rows.Err()
}
