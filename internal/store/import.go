package store

import(
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
)
// ImportHistory copies only journal records and historical delivery outcomes into
// a fresh database. Never executes source schema/DDL or restores a live cursor.
// Pending source deliveries are skipped, preventing accidental webhook replay.
func(s *Store) ImportHistory(ctx context.Context,source string)(int,error){
 src,e:=sql.Open("sqlite",source);if e!=nil{return 0,e};defer src.Close();src.SetMaxOpenConns(1)
 for _,q:=range []string{"PRAGMA query_only=ON","PRAGMA trusted_schema=OFF"}{if _,e=src.ExecContext(ctx,q);e!=nil{return 0,e}}
 for _,table:=range []string{"events","webhook_deliveries"}{var typ string;if e=src.QueryRowContext(ctx,"SELECT type FROM sqlite_master WHERE name=?",table).Scan(&typ);e!=nil||typ!="table"{return 0,errors.New("not a supported GramRift snapshot")}}
 var check string;if e=src.QueryRowContext(ctx,"PRAGMA quick_check(1)").Scan(&check);e!=nil||check!="ok"{return 0,errors.New("snapshot integrity check failed")}
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 var existing int;if e=tx.QueryRowContext(ctx,"SELECT COUNT(*) FROM events").Scan(&existing);e!=nil||existing!=0{return 0,errors.New("restore requires an empty destination")}
 rows,e:=src.QueryContext(ctx,"SELECT id,account,kind,created,body FROM events LIMIT 100001");if e!=nil{return 0,e};defer rows.Close()
 n:=0
 for rows.Next(){
  var id,account,kind,body string;var created int64
  if e=rows.Scan(&id,&account,&kind,&created,&body);e!=nil{return 0,e};n++
  if n>100000||len(id)>2048||len(account)>128||len(kind)>100||len(body)>2<<20||id==""||account==""||!json.Valid([]byte(body)){return 0,errors.New("unsupported or oversized journal record")}
  var event map[string]any;if e=json.Unmarshal([]byte(body),&event);e!=nil||event["id"]!=id||event["account_id"]!=account||event["event"]!=kind{return 0,errors.New("journal metadata mismatch")}
  if _,e=tx.ExecContext(ctx,"INSERT INTO events(id,account,kind,created,body,target) VALUES(?,?,?,?,?,'')",id,account,kind,created,body);e!=nil{return 0,e}
 }
 if e=rows.Err();e!=nil{return 0,e};rows.Close()
 d,e:=src.QueryContext(ctx,"SELECT event_id,target,attempts,delivered,dead,skipped FROM webhook_deliveries LIMIT 800001");if e!=nil{return 0,e};defer d.Close();count:=0
 for d.Next(){
  var id,target string;var attempts,delivered,dead,skipped int64;if e=d.Scan(&id,&target,&attempts,&delivered,&dead,&skipped);e!=nil{return 0,e};count++
  if count>800000||len(target)>4096||attempts<0||attempts>100000||delivered<0||delivered>1||dead<0||dead>1||skipped<0||skipped>1{return 0,errors.New("invalid historical delivery record")}
  if delivered==0&&dead==0{skipped=1}
  if _,e=tx.ExecContext(ctx,"INSERT INTO webhook_deliveries(event_id,target,attempts,delivered,dead,skipped) SELECT ?,?,?,?,?,? WHERE EXISTS(SELECT 1 FROM events WHERE id=?)",id,target,attempts,delivered,dead,skipped,id);e!=nil{return 0,fmt.Errorf("delivery import failed: %w",e)}
 }
 if e=d.Err();e!=nil{return 0,e};d.Close()
 return n,tx.Commit()
}
