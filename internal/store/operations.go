package store
import("context";"database/sql";"os";"path/filepath";"time";"errors";"strings")
type DeliverySummary struct{
 Events int64 `json:"events"`
 Received int64 `json:"received"`
 Sent int64 `json:"sent"`
 Delivered int64 `json:"delivered"`
 Pending int64 `json:"pending"`
 Failed int64 `json:"failed"`
 Skipped int64 `json:"skipped"`
}
func(s *Store) Summary(ctx context.Context,account string,days int)(DeliverySummary,error){
 var v DeliverySummary;if account==""{return v,nil};if days<1||days>90{return v,errors.New("days must be 1–90")}
 cutoff:=time.Now().Add(-time.Duration(days)*24*time.Hour).UnixMilli()
 e:=s.DB.QueryRowContext(ctx,"SELECT COUNT(*),COALESCE(SUM(kind='message.received'),0),COALESCE(SUM(kind='message.sent'),0) FROM events WHERE account=? AND created>=?",account,cutoff).Scan(&v.Events,&v.Received,&v.Sent);if e!=nil{return v,e}
 e=s.DB.QueryRowContext(ctx,"SELECT COALESCE(SUM(d.delivered=1 AND d.skipped=0),0),COALESCE(SUM(d.delivered=0 AND d.dead=0 AND d.skipped=0),0),COALESCE(SUM(d.dead=1 AND d.skipped=0 AND d.delivered=0),0),COALESCE(SUM(d.skipped=1),0) FROM webhook_deliveries d JOIN events e ON e.id=d.event_id WHERE e.account=? AND e.created>=?",account,cutoff).Scan(&v.Delivered,&v.Pending,&v.Failed,&v.Skipped);return v,e
}

type DeliveryQueue struct {
 Pending int64 `json:"pending"`
 Dead int64 `json:"dead"`
 OldestPendingAt *time.Time `json:"oldest_pending_at,omitempty"`
}

func(s *Store) DeliveryQueue(ctx context.Context,account string)(DeliveryQueue,error){
 var queue DeliveryQueue
 if account==""{return queue,nil}
 var oldest sql.NullInt64
 err:=s.DB.QueryRowContext(ctx,`SELECT COALESCE(SUM(d.dead=0),0), COALESCE(SUM(d.dead=1),0),
  MIN(CASE WHEN d.dead=0 THEN e.created END) FROM webhook_deliveries d JOIN events e ON e.id=d.event_id
  WHERE e.account=? AND d.delivered=0 AND d.skipped=0`,account).Scan(&queue.Pending,&queue.Dead,&oldest)
 if oldest.Valid{value:=time.UnixMilli(oldest.Int64).UTC();queue.OldestPendingAt=&value}
 return queue,err
}
// Snapshot creates a consistent standalone SQLite file with VACUUM INTO.
// The caller owns the private temp directory and must remove it.
func(s *Store) Snapshot(ctx context.Context,dir string)(string,error){
 dest:=filepath.Join(dir,"gateway.db")
 if _,e:=os.Stat(dest);!os.IsNotExist(e){return "",errors.New("snapshot path already exists or unavailable")}
 quoted:="'"+strings.ReplaceAll(dest,"'","''")+"'"
 if _,e:=s.DB.ExecContext(ctx,"VACUUM INTO "+quoted);e!=nil{return "",e}
 if e:=os.Chmod(dest,0600);e!=nil{return "",e};return dest,nil
}
