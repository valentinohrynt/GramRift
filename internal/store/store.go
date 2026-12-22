package store

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "os"
 "strings"
 "time"
 _ "modernc.org/sqlite"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)
type Store struct{DB *sql.DB}
// Targets accepts comma/newline-separated destinations; repeated URLs are deduplicated.
func Targets(raw string)[]string{
 seen:=map[string]bool{};out:=[]string{}
 for _,v:=range strings.FieldsFunc(raw,func(r rune)bool{return r==','||r=='\n'||r=='\r'}){v=strings.TrimSpace(v);if v!=""&&!seen[v]{seen[v]=true;out=append(out,v)}}
 return out
}
func ContainsTarget(raw,target string)bool{for _,v:=range Targets(raw){if v==target{return true}};return false}

func Open(path string)(*Store,error){
 db,e:=sql.Open("sqlite",path);if e!=nil{return nil,e};db.SetMaxOpenConns(1)
 for _,q:=range []string{
 "PRAGMA journal_mode=WAL","PRAGMA busy_timeout=5000",
 autopilot.Schema,autopilot.GlobalSchema,autopilot.DoctorSchema,
 "CREATE TABLE IF NOT EXISTS private_replies(account TEXT NOT NULL,professional TEXT NOT NULL,comment TEXT NOT NULL,state TEXT NOT NULL,message_id TEXT NOT NULL DEFAULT '',updated INTEGER NOT NULL,PRIMARY KEY(account,professional,comment))",
 "CREATE TABLE IF NOT EXISTS cursors(account TEXT PRIMARY KEY, seq INTEGER NOT NULL, snapshot INTEGER NOT NULL)",
 "CREATE TABLE IF NOT EXISTS events(id TEXT PRIMARY KEY, account TEXT NOT NULL, kind TEXT NOT NULL, created INTEGER NOT NULL, body TEXT NOT NULL, target TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, next INTEGER NOT NULL DEFAULT 0, delivered INTEGER NOT NULL DEFAULT 0, dead INTEGER NOT NULL DEFAULT 0)",
 "CREATE INDEX IF NOT EXISTS events_comment_lookup ON events(account,json_extract(body,'$.data.comment_id')) WHERE kind='comment.received'",
 "CREATE TABLE IF NOT EXISTS media_refs(account TEXT NOT NULL,id TEXT NOT NULL,kind TEXT NOT NULL,url TEXT NOT NULL,created INTEGER NOT NULL,incoming INTEGER NOT NULL,attempted INTEGER NOT NULL DEFAULT 0,hash TEXT NOT NULL DEFAULT '',PRIMARY KEY(account,id))",
 "CREATE TABLE IF NOT EXISTS media_blobs(account TEXT NOT NULL,hash TEXT NOT NULL,mime TEXT NOT NULL,bytes BLOB NOT NULL,created INTEGER NOT NULL,PRIMARY KEY(account,hash))",
 "CREATE INDEX IF NOT EXISTS media_pending ON media_refs(account,incoming,attempted,created)",
 "CREATE INDEX IF NOT EXISTS events_delivery ON events(delivered,dead,next,created)",
 "CREATE INDEX IF NOT EXISTS events_message_alias ON events(account,json_extract(body,'$.data.message_id')) WHERE kind IN ('message.received','message.sent')",
 "CREATE INDEX IF NOT EXISTS events_item_alias ON events(account,json_extract(body,'$.data.item_id')) WHERE kind IN ('message.received','message.sent')",
 "CREATE TABLE IF NOT EXISTS message_aliases(account TEXT NOT NULL, alias TEXT NOT NULL, event_id TEXT NOT NULL, PRIMARY KEY(account,alias))",
 "CREATE INDEX IF NOT EXISTS message_alias_event ON message_aliases(event_id)",
 "DELETE FROM message_aliases WHERE NOT EXISTS(SELECT 1 FROM events WHERE events.id=message_aliases.event_id AND events.account=message_aliases.account)",
 "CREATE TABLE IF NOT EXISTS webhook_deliveries(event_id TEXT NOT NULL, target TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, next INTEGER NOT NULL DEFAULT 0, delivered INTEGER NOT NULL DEFAULT 0, dead INTEGER NOT NULL DEFAULT 0, skipped INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(event_id,target))",
 "CREATE INDEX IF NOT EXISTS webhook_deliveries_due ON webhook_deliveries(delivered,dead,skipped,next)",
 "CREATE INDEX IF NOT EXISTS webhook_deliveries_by_target ON webhook_deliveries(target,next) WHERE delivered=0 AND dead=0 AND skipped=0",
 textSendSchema,
 mediaSendSchema,
 "UPDATE text_sends SET state='unknown' WHERE state='sending'",
 "UPDATE media_sends SET state='unknown' WHERE state='sending'",
 "INSERT OR IGNORE INTO webhook_deliveries(event_id,target,attempts,next,delivered,dead) SELECT id,target,attempts,next,delivered,dead FROM events WHERE target<>\x27\x27",
 }{if _,e=db.Exec(q);e!=nil{db.Close();return nil,e}}
 _=os.Chmod(path,0600)
 return &Store{db},nil
}
func (s *Store) Cursor(ctx context.Context,account string)(seq,snapshot int64,e error){
 e=s.DB.QueryRowContext(ctx,"SELECT seq,snapshot FROM cursors WHERE account=?",account).Scan(&seq,&snapshot)
 if e==sql.ErrNoRows{e=nil};return
}
// Context aliases require exact explicit thread and sender IDs; never use text or timing.
func logicalMessageAliases(m map[string]any)[]string{
 out:=[]string{};seen:=map[string]bool{}
 for _,key:=range []string{"message_id","item_id"}{
  a,_:=m[key].(string);if a==""||len(a)>512||strings.HasPrefix(a,"context:")||seen[a]{continue};seen[a]=true;out=append(out,a)
 }
 thread,_:=m["thread_fbid"].(string);sender,_:=m["sender_id"].(string);ctx,_:=m["client_context"].(string)
 numeric:=func(v string)bool{if len(v)==0||len(v)>80{return false};for _,r:=range v{if r<'0'||r>'9'{return false}};return true}
 if numeric(thread)&&numeric(sender)&&len(ctx)>0&&len(ctx)<=128&&!strings.ContainsAny(ctx,"\r\n\x00"){out=append(out,"context:"+thread+":"+sender+":"+ctx)}
 return out
}
func (s *Store) Save(ctx context.Context,account string,seq,snapshot int64,id,kind string,data any,target string)error{
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if kind=="message.sent"{if message,ok:=data.(map[string]any);ok{if e=acknowledgeTextEcho(ctx,tx,account,message);e!=nil{return e}}}
 var aliases []string
 canonical:="";conflict:=false
 if id!=""&&(kind=="message.received"||kind=="message.sent"){
  if m,ok:=data.(map[string]any);ok{
   for _,alias:=range logicalMessageAliases(m){
    aliases=append(aliases,alias)
    var found string
    e=tx.QueryRowContext(ctx,"SELECT e.id FROM message_aliases a JOIN events e ON e.id=a.event_id AND e.account=a.account WHERE a.account=? AND a.alias=?",account,alias).Scan(&found)
    if e==sql.ErrNoRows&&!strings.HasPrefix(alias,"context:"){
     e=tx.QueryRowContext(ctx,"SELECT id FROM events WHERE account=? AND kind IN ('message.received','message.sent') AND (json_extract(body,'$.data.message_id')=? OR json_extract(body,'$.data.item_id')=?) ORDER BY created,id LIMIT 1",account,alias,alias).Scan(&found)
    }
    if e!=nil&&e!=sql.ErrNoRows{return e}
    if found!=""{if canonical!=""&&canonical!=found{conflict=true};canonical=found}
   }
  }
  if canonical!=""{id=""}
 }
 if id!=""{
  if m,ok:=data.(map[string]any);ok&&(kind=="message.received"||kind=="message.sent"){if e=resolveJournalReply(ctx,tx,account,m);e!=nil{return e}}
  b,e:=json.Marshal(map[string]any{"id":id,"event":kind,"account_id":account,"timestamp":time.Now().UTC().Format(time.RFC3339Nano),"data":data});if e!=nil{return e}
  res,e:=tx.ExecContext(ctx,"INSERT OR IGNORE INTO events(id,account,kind,created,body,target,next) VALUES(?,?,?,?,?,?,?)",id,account,kind,time.Now().UnixMilli(),string(b),"",time.Now().Unix());if e!=nil{return e}
  inserted,e:=res.RowsAffected();if e!=nil{return e}
  if inserted==1&&len(aliases)>0{canonical=id}
  // Only snapshot destinations on the first observation of an event.
  if inserted==1{if kind=="message.received"||kind=="message.sent"{if e=indexMedia(ctx,tx,account,string(b),kind=="message.received");e!=nil{return e}};for _,url:=range Targets(target){if _,e=tx.ExecContext(ctx,"INSERT INTO webhook_deliveries(event_id,target,next) VALUES(?,?,?)",id,url,time.Now().Unix());e!=nil{return e}}}
 }
 // Preserve a newly observed exact alias from a duplicate transport event.
 // Never change prior webhook bodies, and never merge two already distinct roots.
 if canonical!=""&&!conflict{
  for _,alias:=range aliases{
   if _,e=tx.ExecContext(ctx,"INSERT INTO message_aliases(account,alias,event_id) VALUES(?,?,?) ON CONFLICT(account,alias) DO UPDATE SET event_id=excluded.event_id WHERE NOT EXISTS(SELECT 1 FROM events WHERE id=message_aliases.event_id AND account=message_aliases.account)",account,alias,canonical);e!=nil{return e}
  }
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
 e:=s.DB.QueryRowContext(ctx,"SELECT e.id,e.body,d.target,d.attempts FROM webhook_deliveries d JOIN events e ON e.id=d.event_id WHERE d.delivered=0 AND d.dead=0 AND d.skipped=0 AND d.next<=? ORDER BY d.next,e.created,d.target LIMIT 1",time.Now().Unix()).Scan(&d.ID,&d.Body,&d.Target,&d.Attempts);return d,e
}
func (s *Store) DueForTarget(ctx context.Context,target string)(Delivery,error){
 var d Delivery
 e:=s.DB.QueryRowContext(ctx,"SELECT e.id,e.body,d.target,d.attempts FROM webhook_deliveries d JOIN events e ON e.id=d.event_id WHERE d.target=? AND d.delivered=0 AND d.dead=0 AND d.skipped=0 AND d.next<=? ORDER BY d.next,e.created LIMIT 1",target,time.Now().Unix()).Scan(&d.ID,&d.Body,&d.Target,&d.Attempts)
 return d,e
}

// A blank configuration pauses delivery. When delivery is enabled, retire due
// rows for removed destinations without redirecting them to an active URL.
func (s *Store) SkipRemovedDue(ctx context.Context,targets []string)error{
 if len(targets)==0{return nil}
 args:=[]any{time.Now().Unix()}
 for _,target:=range targets{args=append(args,target)}
 placeholders:=strings.Repeat("?,",len(targets)-1)+"?"
 _,e:=s.DB.ExecContext(ctx,"UPDATE webhook_deliveries SET skipped=1 WHERE delivered=0 AND dead=0 AND skipped=0 AND next<=? AND target NOT IN ("+placeholders+")",args...)
 return e
}
func (s *Store) Complete(ctx context.Context,d Delivery,ok bool)error{
 n:=d.Attempts+1;dead:=n>=10&&!ok;wait:=int64(1<<min(n,10))*5
 _,e:=s.DB.ExecContext(ctx,"UPDATE webhook_deliveries SET attempts=?,delivered=?,dead=?,next=? WHERE event_id=? AND target=?",n,ok,dead,time.Now().Unix()+wait,d.ID,d.Target);return e
}
func (s *Store) SkipDelivery(ctx context.Context,d Delivery)error{
 _,e:=s.DB.ExecContext(ctx,"UPDATE webhook_deliveries SET skipped=1 WHERE event_id=? AND target=?",d.ID,d.Target);return e
}
func (s *Store) Recent(ctx context.Context,account string)([]map[string]any,error){
 rows,e:=s.DB.QueryContext(ctx,"SELECT body,(SELECT json_group_array(json_object('target',target,'attempts',attempts,'delivered',delivered,'dead',dead,'skipped',skipped)) FROM webhook_deliveries WHERE event_id=events.id) FROM events WHERE account=? ORDER BY created DESC LIMIT 100",account);if e!=nil{return nil,e};defer rows.Close()
 out:=[]map[string]any{}
 for rows.Next(){
  var b,delivery string;if e=rows.Scan(&b,&delivery);e!=nil{return nil,e}
  var m map[string]any;if e=json.Unmarshal([]byte(b),&m);e!=nil{return nil,e}
  var ds []map[string]any;if e=json.Unmarshal([]byte(delivery),&ds);e!=nil{return nil,e}
  attempts,active,done,dead:=0,0,0,0
  for _,d:=range ds{n,_:=d["attempts"].(float64);attempts+=int(n);if d["skipped"]==float64(1){continue};active++;if d["delivered"]==float64(1){done++};if d["dead"]==float64(1){dead++}}
  m["delivery"]=map[string]any{"attempts":attempts,"delivered":active>0&&done==active,"dead":dead>0,"configured":active>0,"total":active,"completed":done,"destinations":ds};out=append(out,m)
 }
 return out,rows.Err()
}
func (s *Store) RetryDead(ctx context.Context,account,id,target string)error{
 if account==""||len(Targets(target))==0{return errors.New("account and target required")}
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback();var total int64
 for _,url:=range Targets(target){
  r,e:=tx.ExecContext(ctx,"UPDATE webhook_deliveries SET attempts=0,dead=0,next=? WHERE event_id=? AND target=? AND dead=1 AND delivered=0 AND skipped=0 AND EXISTS (SELECT 1 FROM events WHERE id=? AND account=?)",time.Now().Unix(),id,url,id,account);if e!=nil{return e}
  n,e:=r.RowsAffected();if e!=nil{return e};total+=n
 }
 if total==0{return errors.New("failed event not found")};return tx.Commit()
}

type StreamEvent struct{Cursor int64;Body json.RawMessage}
func(s *Store) LatestCursor(ctx context.Context,account string)(int64,error){
 var n int64;e:=s.DB.QueryRowContext(ctx,"SELECT COALESCE(MAX(rowid),0) FROM events WHERE account=?",account).Scan(&n);return n,e
}
func(s *Store) After(ctx context.Context,account string,cursor int64)([]StreamEvent,error){
 rows,e:=s.DB.QueryContext(ctx,"SELECT rowid,body FROM events WHERE account=? AND rowid>? ORDER BY rowid LIMIT 100",account,cursor);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StreamEvent{};for rows.Next(){var v StreamEvent;var b string;if e=rows.Scan(&v.Cursor,&b);e!=nil{return nil,e};v.Body=json.RawMessage(b);out=append(out,v)};return out,rows.Err()
}

func(s *Store) ObservedMessage(ctx context.Context,account string,ids ...string)(bool,error){
 for _,id:=range ids{if id==""{continue};var found int
  e:=s.DB.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM events WHERE account=? AND kind IN ('message.received','message.sent') AND (id=? OR id=? OR json_extract(body,'$.data.message_id')=? OR json_extract(body,'$.data.item_id')=?))",account,account+":message.received:"+id,account+":message.sent:"+id,id,id).Scan(&found)
  if e!=nil{return false,e};if found==1{return true,nil}
 }
 return false,nil
}
