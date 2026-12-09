package main
import("context";"crypto/hmac";"crypto/sha256";"encoding/hex";"io";"net/http";"strings";"time";"github.com/valentinohrynt/GramRift/pkg/instagram";"github.com/valentinohrynt/GramRift/internal/webhook")
func(s *socialService) callback(w http.ResponseWriter,r *http.Request,profiles *profileManager){
 id:=strings.TrimPrefix(r.URL.Path,"/meta/webhook/");if id!="default"&&!profileID.MatchString(id){fail(w,404,"callback not found");return}
 p:=profiles.lookup(id);if p==nil{fail(w,404,"callback not found");return};c,e:=loadMeta(p.dir);if e!=nil||!c.Enabled||c.AppSecret==""||c.VerifyToken==""{fail(w,404,"callback not configured");return}
 if r.Method=="GET"{q:=r.URL.Query();if q.Get("hub.mode")!="subscribe"||!hmac.Equal([]byte(q.Get("hub.verify_token")),[]byte(c.VerifyToken))||len(q.Get("hub.challenge"))>512{fail(w,403,"verification failed");return};w.Header().Set("Content-Type","text/plain");_,_=io.WriteString(w,q.Get("hub.challenge"));return}
 if r.Method!="POST"{fail(w,405,"method not allowed");return}
 b,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,1<<20));if e!=nil{fail(w,400,"invalid callback");return}
 if !hmac.Equal([]byte(r.Header.Get("X-Hub-Signature-256")),[]byte(webhook.Signature(c.AppSecret,string(b)))){fail(w,403,"invalid signature");return}
 v,e:=instagram.Decode(b);if e!=nil||v["object"]!="instagram"{fail(w,400,"invalid Instagram callback");return}
 if c.WebAccount==""||p.g.Account()!=c.WebAccount{fail(w,409,"linked web account unavailable");return}
 entries,_:=v["entry"].([]any);for _,entry:=range entries{
  m:=instagram.Obj(entry);if instagram.Str(m["id"])!=c.UserID{continue}
  changes,_:=m["changes"].([]any);for _,change:=range changes{
   ch:=instagram.Obj(change);if ch["field"]!="comments"&&ch["field"]!="live_comments"{continue};val:=instagram.Obj(ch["value"]);comment:=instagram.Str(val["id"]);if !instagram.ValidThreadID(comment){continue}
   media:=instagram.Obj(val["media"]);from:=instagram.Obj(val["from"]);data:=map[string]any{"schema_version":2,"platform":"instagram","source":"meta_graph","professional_id":c.UserID,"comment_field":instagram.Str(ch["field"]),"media_product_type":instagram.Str(media["media_product_type"]),"comment_id":comment,"media_id":instagram.Str(media["id"]),"sender_id":instagram.Str(from["id"]),"username":instagram.Str(from["username"]),"text":instagram.Str(val["text"]),"parent_id":instagram.Str(val["parent_id"])}
   hash:=sha256.Sum256([]byte(c.UserID+"\x00"+comment));eventID:=c.WebAccount+":comment:"+hex.EncodeToString(hash[:]);data["context_url"]="/social/commerce/comments/"+comment;data["private_reply_url"]="/social/commerce/comments/"+comment+"/private-reply"
   ctx,cancel:=context.WithTimeout(r.Context(),3*time.Second);e=p.s.Save(ctx,c.WebAccount,0,0,eventID,"comment.received",data,p.g.Target());cancel();if e!=nil{fail(w,503,"comment journal unavailable");return}
  }
 };write(w,200,map[string]bool{"ok":true})
}
