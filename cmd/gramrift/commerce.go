package main
import("bytes";"context";"database/sql";"encoding/json";"errors";"io";"net/http";"net/url";"strings";"time";"github.com/valentinohrynt/GramRift/pkg/instagram";"github.com/valentinohrynt/GramRift/internal/store")
func commerceConfig(p *runtimeProfile)(metaConfig,error){
 c,e:=loadMeta(p.dir);if e!=nil||!c.Enabled||c.WebAccount==""||p.g.Account()!=c.WebAccount{return c,errors.New("matching professional Meta account and webhook required")};return c,nil
}
func(s *socialService) commentContext(ctx context.Context,p *runtimeProfile,c metaConfig,id string)(instagram.Object,error){
 observed,e:=p.s.ObservedComment(ctx,c.WebAccount,c.UserID,id);if e!=nil{return nil,e}
 out:=instagram.Object{"comment":observed,"post":nil,"post_status":"unavailable","parent_comment":nil,"parent_status":"not_requested"}
 mid:=instagram.Str(observed["media_id"])
 if instagram.ValidThreadID(mid){
  v,e:=s.graph(ctx,c,"GET",mid,url.Values{"fields":{graphMediaFields}})
  if e==nil&&instagram.Str(v["id"])==mid{
   item:=instagram.Object{"id":mid,"caption":instagram.Str(v["caption"]),"type":instagram.Str(v["media_type"]),"product_type":instagram.Str(v["media_product_type"]),"timestamp":instagram.Str(v["timestamp"]),"username":instagram.Str(v["username"])}
   if u:=instagram.Str(v["permalink"]);strings.HasPrefix(u,"https://www.instagram.com/"){item["permalink"]=u}
   attachments:=[]map[string]any{};add:=func(x instagram.Object){u:=instagram.Str(x["media_url"]);kind:=strings.ToLower(instagram.Str(x["media_type"]));if instagram.CDNURL(u)&&(kind=="image"||kind=="video"){n:=instagram.Object{"item_type":kind,"attachment":instagram.Object{"url":u,"item_type":kind}};data:=instagram.Object{};instagram.NormalizeMessage(data,n,c.WebAccount);if rows,ok:=data["attachments"].([]map[string]any);ok{attachments=append(attachments,rows...)}}}
   add(v);if rows,ok:=instagram.Obj(v["children"])["data"].([]any);ok{for _,x:=range rows{if len(attachments)>=16{break};add(instagram.Obj(x))}}
   item["attachments"]=attachments;if e=p.s.RegisterMessageMedia(ctx,c.WebAccount,item);e!=nil{return nil,e};out["post"]=item;out["post_status"]="available"
  }
 }
 if parent:=instagram.Str(observed["parent_id"]);instagram.ValidThreadID(parent){out["parent_status"]="unavailable";if v,e:=p.s.ObservedComment(ctx,c.WebAccount,c.UserID,parent);e==nil&&v["media_id"]==observed["media_id"]{out["parent_comment"]=v;out["parent_status"]="available"}}
 status,e:=p.s.PrivateReplyStatus(ctx,c.WebAccount,c.UserID,id);if e!=nil{return nil,e};out["private_reply"]=status;return out,nil
}
// Only one explicit private reply per observed comment. Never replay a mutation
// when a response or durable final state is missing.
func(s *socialService) privateReply(ctx context.Context,db *store.Store,c metaConfig,id,text string)(store.PrivateReply,error){
 var empty store.PrivateReply
 observed,e:=db.ObservedComment(ctx,c.WebAccount,c.UserID,id);if e!=nil{return empty,e}
 if observed["comment_field"]!="comments"||!instagram.ValidThreadID(instagram.Str(observed["media_id"]))||instagram.Str(observed["sender_id"])==""||instagram.Str(observed["sender_id"])==c.UserID{return empty,errors.New("not an eligible observed feed/Reel comment")}
 state,e:=db.PrivateReplyStatus(ctx,c.WebAccount,c.UserID,id);if e!=nil||state.State!="not_attempted"{return state,e}
 // Check the actual comment creation time rather than webhook receipt time.
 v,e:=s.graph(ctx,c,"GET",id,url.Values{"fields":{"id,timestamp"}});if e!=nil{return empty,e}
 created,e:=time.Parse(time.RFC3339,instagram.Str(v["timestamp"]));if e!=nil{created,e=time.Parse("2006-01-02T15:04:05-0700",instagram.Str(v["timestamp"]))}
 now:=time.Now();if e!=nil||instagram.Str(v["id"])!=id||created.After(now.Add(time.Minute))||now.Sub(created)>=7*24*time.Hour{return empty,errors.New("comment timestamp unavailable or outside private reply window")}
 claimed,e:=db.ClaimPrivateReply(ctx,c.WebAccount,c.UserID,id);if e!=nil{return empty,e};if !claimed{return db.PrivateReplyStatus(ctx,c.WebAccount,c.UserID,id)}
 payload,_:=json.Marshal(map[string]any{"recipient":map[string]string{"comment_id":id},"message":map[string]string{"text":text}})
 req,e:=http.NewRequestWithContext(ctx,"POST","https://graph.instagram.com/"+c.Version+"/"+c.UserID+"/messages",bytes.NewReader(payload))
 result,mid:="unknown",""
 if e==nil{
  req.Header.Set("Authorization","Bearer "+c.Token);req.Header.Set("Content-Type","application/json")
  res,e:=s.client.Do(req);if e==nil{defer res.Body.Close();b,e:=io.ReadAll(io.LimitReader(res.Body,1<<20+1));if e==nil&&len(b)<=1<<20{raw,e:=instagram.Decode(b);if e==nil&&res.StatusCode>=200&&res.StatusCode<300&&raw["error"]==nil{mid=instagram.Str(raw["message_id"]);if mid!=""&&len(mid)<=512{result="acknowledged"}}}}
 }
 persist,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel()
 if e=db.CompletePrivateReply(persist,c.WebAccount,c.UserID,id,result,mid);e!=nil{return store.PrivateReply{State:"unknown"},e}
 return db.PrivateReplyStatus(persist,c.WebAccount,c.UserID,id)
}
func(s *socialService) commerceRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile){
 mux.HandleFunc("GET /social/commerce/comments/{id}",func(w http.ResponseWriter,r *http.Request){p:=current(r);c,e:=commerceConfig(p);if e!=nil{fail(w,409,e.Error());return};id:=r.PathValue("id");if !instagram.ValidThreadID(id){fail(w,400,"comment ID required");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);v,e:=s.commentContext(r.Context(),p,c,id);if e==sql.ErrNoRows{fail(w,404,"comment not observed for this account");return};if e!=nil{fail(w,502,"comment context unavailable");return};write(w,200,v)})
 mux.HandleFunc("POST /social/commerce/comments/{id}/private-reply",func(w http.ResponseWriter,r *http.Request){p:=current(r);c,e:=commerceConfig(p);if e!=nil{fail(w,409,e.Error());return};id:=r.PathValue("id");var in struct{Text string `json:"text"`;Confirm bool `json:"confirm"`};if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(id)||strings.TrimSpace(in.Text)==""||len(in.Text)>1000{fail(w,400,"explicit confirmation and text (max 1000 bytes) required");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);v,e:=s.privateReply(r.Context(),p.s,c,id,strings.TrimSpace(in.Text));if e==sql.ErrNoRows{fail(w,404,"comment not observed for this account");return};if e!=nil{fail(w,409,"private reply not confirmed; check eligibility and existing status before retry");return};write(w,200,v)})
}
