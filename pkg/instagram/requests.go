package instagram

import("context";"errors";"fmt";"net/url";"strings")
func(c *Client) webDirect(ctx context.Context,method,path string,form url.Values)(Object,error){
 c.mu.Lock();defer c.mu.Unlock()
 h:=map[string]string{"Accept":"application/json","X-IG-App-ID":c.p.AppID,"X-CSRFToken":c.sessionLocked().Cookies["csrftoken"],"Referer":InboxURL,"X-Requested-With":"XMLHttpRequest"}
 if method=="POST"{h["Content-Type"]="application/x-www-form-urlencoded";h["Origin"]=Origin}
 b,e:=c.request(ctx,method,path,form,h);if e!=nil{return nil,e};v,e:=Decode(b);if e!=nil{return nil,e}
 if Str(v["status"])!="ok"{return nil,fmt.Errorf("%w: web direct operation not confirmed",ErrDrift)}
 return v,nil
}
func(c *Client) PendingRequests(ctx context.Context,cursor string)(Object,error){
 if len(cursor)>4096{return nil,errors.New("cursor too long")}
 q:=url.Values{"persistentBadging":{"true"},"limit":{"20"}};if cursor!=""{q.Set("cursor",cursor)}
 raw,e:=c.webDirect(ctx,"GET","/api/v1/direct_v2/pending_inbox/?"+q.Encode(),nil);if e!=nil{return nil,e}
 inbox:=Obj(raw["inbox"]);items,ok:=inbox["threads"].([]any);if !ok{return nil,ErrDrift}
 return Object{"threads":items,"cursor":Str(inbox["oldest_cursor"]),"has_older":inbox["has_older"]==true},nil
}
func(c *Client) ApproveRequest(ctx context.Context,thread string)error{
 if !ValidThreadID(thread){return errors.New("invalid thread ID")}
 // Uses the existing authorized web session; no alternate device or authentication retry.
 _,e:=c.webDirect(ctx,"POST","/api/v1/direct_v2/threads/"+thread+"/approve/",url.Values{"filter":{"DEFAULT"}})
 return e
}
func parseReceipts(raw Object)(Object,error){
 t:=Obj(raw["thread"]);seen:=Obj(t["last_seen_at"]);if seen==nil{return nil,fmt.Errorf("%w: receipt map unavailable",ErrDrift)}
 result:=Object{}
 for uid,value:=range seen{
  if !ValidThreadID(uid){continue};v:=Obj(value);item:=Str(v["item_id"])
  if strings.TrimSpace(item)==""{continue}
  result[uid]=Object{"item_id":item,"timestamp":Str(v["timestamp"])}
 }
 return result,nil
}
func(c *Client) ReadReceipts(ctx context.Context,thread string)(Object,error){
 if !ValidThreadID(thread){return nil,errors.New("invalid thread ID")}
 raw,e:=c.webDirect(ctx,"GET","/api/v1/direct_v2/threads/"+thread+"/?limit=1",nil);if e!=nil{return nil,e};return parseReceipts(raw)
}
