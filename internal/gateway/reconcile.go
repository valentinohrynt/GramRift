package gateway

import(
 "context"
 "errors"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
// ReconcileThread is a read-only, bounded comparison with the newest 20
// upstream messages. Missing IDs are candidates, not proof of lost events.
// It never replays old DMs, sends webhooks, or advances a stream cursor.
func(g *Gateway) ReconcileThread(ctx context.Context,key string,since time.Time)(map[string]any,error){
 c,e:=g.Client();if e!=nil{return nil,e};account:=g.Account();if account==""{return nil,errors.New("no account")}
 raw,e:=c.Thread(ctx,key,20);if e!=nil{return nil,e}
 if g.Account()!=account{return nil,errors.New("account changed")}
 conn:=instagram.Obj(raw["slide_messages"]);edges,ok:=conn["edges"].([]any);if !ok{return nil,instagram.ErrDrift}
 candidates:=[]map[string]any{};checked,observed,uncomparable:=0,0,0
 for _,edge:=range edges{
  n:=instagram.Obj(instagram.Obj(edge)["node"]);if n==nil{uncomparable++;continue}
  ms:=instagram.Int(n["timestamp_ms"]);id:=instagram.Str(n["message_id"]);if id==""{id=instagram.Str(n["id"])};item:=instagram.Str(n["item_id"])
  if ms<=0||(id==""&&item==""){uncomparable++;continue}
  if time.UnixMilli(ms).Before(since){continue};checked++
  found,e:=g.store.ObservedMessage(ctx,account,id,item);if e!=nil{return nil,e}
  if found{observed++;continue}
  candidates=append(candidates,map[string]any{"message_id":id,"item_id":item,"timestamp_ms":ms})
 }
 return map[string]any{"since":since.UTC(),"history_limit":20,"checked":checked,"observed":observed,"uncomparable":uncomparable,"not_observed":candidates,"warning":"Read-only comparison; historical messages and different transport IDs can produce false positives. No events were replayed."},nil
}
