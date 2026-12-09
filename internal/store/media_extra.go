package store
import("context";"encoding/json")
func(s *Store) MediaTotalUsage(ctx context.Context)(int64,error){var n int64;e:=s.DB.QueryRowContext(ctx,"SELECT COALESCE(SUM(length(bytes)),0) FROM media_blobs").Scan(&n);return n,e}
func(s *Store) RegisterMessageMedia(ctx context.Context,account string,data map[string]any)error{
 tx,e:=s.DB.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if e=resolveJournalReply(ctx,tx,account,data);e!=nil{return e}
 b,e:=json.Marshal(map[string]any{"data":data});if e!=nil{return e}
 if e=indexMedia(ctx,tx,account,string(b),false);e!=nil{return e};return tx.Commit()
}
