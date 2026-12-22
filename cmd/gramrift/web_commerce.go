package main
import("context";"crypto/sha256";"encoding/hex";"database/sql";"encoding/json";"errors";"net/http";"os";"path/filepath";"strconv";"strings";"time";"github.com/valentinohrynt/GramRift/internal/store";"github.com/valentinohrynt/GramRift/pkg/instagram")
type webWatchEntry struct{ID string `json:"id"`;Since int64 `json:"since"`;Next int64 `json:"next"`;Status string `json:"status"`;Failures int `json:"failures,omitempty"`}
type webWatchConfig struct{Account string `json:"account_id"`;Enabled bool `json:"enabled"`;Interval int `json:"interval_seconds"`;Posts []webWatchEntry `json:"posts"`}
func loadWebWatch(p *runtimeProfile)(webWatchConfig,error){
 c:=webWatchConfig{Interval:180,Posts:[]webWatchEntry{}};b,e:=os.ReadFile(filepath.Join(p.dir,"web-commerce.json"));if os.IsNotExist(e){return c,nil};if e!=nil{return c,e};if len(b)>65536{return c,errors.New("watch settings oversized")};if e=json.Unmarshal(b,&c);e!=nil{return c,e};if c.Interval<120||c.Interval>3600||len(c.Posts)>5{return c,errors.New("invalid watch settings")};for _,w:=range c.Posts{if !instagram.ValidThreadID(w.ID)||w.Failures<0{return c,errors.New("invalid watch settings")}};return c,nil
}
func saveWebWatch(p *runtimeProfile,c webWatchConfig)error{return atomicJSON(filepath.Join(p.dir,"web-commerce.json"),c)}
func normalizeWatch(old webWatchConfig,account string,enabled bool,interval int,links []string,now int64)(webWatchConfig,error){
 c:=webWatchConfig{Account:account,Enabled:enabled,Interval:interval,Posts:[]webWatchEntry{}}
 if !instagram.ValidThreadID(account)||interval<120||interval>3600||len(links)>5{return c,errors.New("connected account, interval 120–3600 seconds and max five posts required")}
 seen:=map[string]bool{};for _,link:=range links{if strings.TrimSpace(link)==""{continue};id,e:=instagram.SocialMediaID(strings.TrimSpace(link));if e!=nil{return c,e};id=strings.Split(id,"_")[0];if seen[id]{continue};seen[id]=true;w:=webWatchEntry{ID:id,Since:now,Next:now,Status:"pending"}
 if old.Account==account{for _,v:=range old.Posts{if v.ID==id{w.Since=v.Since;break}}};c.Posts=append(c.Posts,w)}
 if enabled&&len(c.Posts)==0{return c,errors.New("at least one own post required")};return c,nil
}
func ownWebPost(ctx context.Context,c *instagram.Client,account,id string)(instagram.Object,error){
 raw,e:=c.SocialRead(ctx,"media",id,"");if e!=nil{return nil,e};for _,v:=range instagram.SocialContent(raw,account){if strings.Split(instagram.Str(v["id"]),"_")[0]==id&&instagram.Str(v["user_id"])==account{return v,nil}};return nil,errors.New("post ownership not confirmed")
}
func webObservation(account,media string,comment instagram.Object,since,now int64)instagram.Object{
 id,author:=instagram.Str(comment["id"]),instagram.Str(comment["sender_id"]);timestamp,e:=strconv.ParseInt(instagram.Str(comment["timestamp"]),10,64)
 if e!=nil||timestamp<=since||timestamp>now+60||now-timestamp>=7*86400||!instagram.ValidThreadID(id)||!instagram.ValidThreadID(author)||author==account||instagram.Str(comment["text"])==""{return nil}
 if _,e=instagram.SocialUsername(instagram.Str(comment["username"]));e!=nil{return nil}
 return instagram.Object{"schema_version":2,"platform":"instagram","source":"experimental_web","comment_field":"comments","comment_id":id,"media_id":media,"sender_id":author,"username":comment["username"],"text":comment["text"],"parent_id":comment["parent_id"],"comment_created_at":timestamp,"context_url":"/social/web-commerce/comments/"+id,"dm_url":"/social/web-commerce/comments/"+id+"/dm","delivery_mode":"ordinary_dm_not_native_private_reply"}
}
func(s *socialService) scanWebWatch(ctx context.Context,p *runtimeProfile,cfg *webWatchConfig,index int)error{
 account:=cfg.Account;w:=&cfg.Posts[index];client,e:=p.g.Client();if e!=nil{return e};post,e:=ownWebPost(ctx,client,account,w.ID);if e!=nil{return e};if p.g.Account()!=account{return errors.New("account changed")}
 if e:=p.s.RegisterMessageMedia(ctx,account,post);e!=nil{return e};now:=time.Now().Unix()
 const maxWatchPages=2
 const maxWatchComments=200
 cursor:="";seenCursors:=map[string]bool{};commentsSeen:=0
 for page:=0;page<maxWatchPages&&commentsSeen<maxWatchComments;page++{
  raw,e:=client.SocialRead(ctx,"comments",w.ID,cursor);if e!=nil{return e}
  for _,comment:=range instagram.SocialComments(raw){if commentsSeen>=maxWatchComments{break};commentsSeen++;v:=webObservation(account,w.ID,comment,w.Since,now);if v==nil{continue};id:=instagram.Str(v["comment_id"]);hash:=sha256.Sum256([]byte(account+"\x00"+id));v["post"]=post;if e=p.s.Save(ctx,account,0,0,"web-comment:"+hex.EncodeToString(hash[:]),"comment.received",v,p.g.Target());e!=nil{return e}}
  next:=instagram.Str(raw["next_max_id"]);if next==""||len(next)>2048||next==cursor||seenCursors[next]{break};seenCursors[next]=true;cursor=next
 }
 w.Status="latest_page_checked";w.Failures=0;w.Next=now+int64(cfg.Interval);return nil
}
func markWatchFailure(w *webWatchEntry,cfg *webWatchConfig,e error,now int64){
 category:=instagram.SocialErrorCategory(e);w.Failures++
 if errors.Is(e,instagram.ErrAuth)||errors.Is(e,instagram.ErrRate)||w.Failures>=3{w.Status="paused:"+category;cfg.Enabled=false;return}
 delay:=int64(60)<<uint(min(w.Failures-1,3));if delay>int64(cfg.Interval){delay=int64(cfg.Interval)};if delay<60{delay=60}
 w.Status="retry:"+category;w.Next=now+delay
}
func(s *socialService) webWatchRun(ctx context.Context,profiles *profileManager){
 tick:=time.NewTicker(30*time.Second);defer tick.Stop()
 for{select{case <-ctx.Done():return;case <-tick.C:
 for _,row:=range profiles.list(){id,_:=row["id"].(string);p:=profiles.lookup(id);if p==nil||!s.lock(id){continue};func(){defer s.unlock(id);cfg,e:=loadWebWatch(p);if e!=nil||!cfg.Enabled||cfg.Account==""||cfg.Account!=p.g.Account(){return};if meta,e:=loadMeta(p.dir);e!=nil||meta.Enabled&&meta.AppSecret!=""{return};if _,e=p.g.Client();e!=nil{return}
 for i:=range cfg.Posts{w:=&cfg.Posts[i];if strings.HasPrefix(w.Status,"paused:")||time.Now().Unix()<w.Next{continue};q,cancel:=context.WithTimeout(ctx,45*time.Second);e=s.scanWebWatch(q,p,&cfg,i);cancel();if e!=nil{markWatchFailure(w,&cfg,e,time.Now().Unix())};if e=saveWebWatch(p,cfg);e!=nil{break};break}
 }()}
 }}
}
func(s *socialService) webCommerceContext(ctx context.Context,p *runtimeProfile,id string)(instagram.Object,error){
 account:=p.g.Account();v,e:=p.s.ObservedWebComment(ctx,account,id);if e!=nil{return nil,e};status,e:=p.s.PrivateReplyStatus(ctx,account,"web:"+account,id);if e!=nil{return nil,e};if status.MessageID!=""{status.MessageID=instagram.PublicMessageID(status.MessageID)}
 return instagram.Object{"comment":v,"post":v["post"],"post_status":"observed_snapshot","dm":status,"delivery_mode":"ordinary_dm_not_native_private_reply"},nil
}
type webCommentSender interface{SendNew(context.Context,string,string,string)(instagram.Object,error)}
func sendObservedCommentDM(ctx context.Context,db *store.Store,client webCommentSender,account,id,text string)(store.PrivateReply,error){
 var empty store.PrivateReply;v,e:=db.ObservedWebComment(ctx,account,id);if e!=nil{return empty,e};author:=instagram.Str(v["sender_id"]);name:=instagram.Str(v["username"]);timestamp,e:=strconv.ParseInt(instagram.Str(v["comment_created_at"]),10,64)
 if e!=nil||timestamp>time.Now().Unix()+60||time.Now().Unix()-timestamp>=7*86400||!instagram.ValidThreadID(author)||author==account{return empty,errors.New("comment not eligible")};if _,e=instagram.SocialUsername(name);e!=nil{return empty,e}
 namespace:="web:"+account;status,e:=db.PrivateReplyStatus(ctx,account,namespace,id);if e!=nil||status.State!="not_attempted"{return status,e};claimed,e:=db.ClaimPrivateReply(ctx,account,namespace,id);if e!=nil{return empty,e};if !claimed{return db.PrivateReplyStatus(ctx,account,namespace,id)}
 result,mid:="unknown","";raw,e:=client.SendNew(ctx,name,author,text);if e==nil{mid=instagram.Str(raw["message_id"]);if mid!=""&&len(mid)<=512{result="acknowledged"}}
 persist,cancel:=context.WithTimeout(context.Background(),3*time.Second);defer cancel();if e=db.CompletePrivateReply(persist,account,namespace,id,result,mid);e!=nil{return store.PrivateReply{State:"unknown"},e};return db.PrivateReplyStatus(persist,account,namespace,id)
}
// Pairing-only setup; reuses the existing bounded watcher. Never scans old comments.
func(s *socialService) webCommerceRoutes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile){
 mux.HandleFunc("POST /app/chatbot/watch",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  account:=p.g.Account();if !instagram.ValidThreadID(account){fail(w,409,"connect Instagram first");return}
  old,e:=loadWebWatch(p);if e!=nil{fail(w,500,"watch configuration unavailable");return}
  if meta,e:=loadMeta(p.dir);e!=nil||meta.Enabled&&meta.AppSecret!=""{fail(w,409,"existing Meta comment callback; watcher unchanged");return}
  if old.Account==account&&old.Enabled&&len(old.Posts)>0{write(w,200,old);return}
  if len(old.Posts)>0{write(w,200,old);return}
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session not connected");return}
  q,cancel:=context.WithTimeout(r.Context(),20*time.Second);defer cancel()
  raw,e:=c.SocialRead(q,"user-feed",account,"");if e!=nil{fail(w,502,"own post discovery unavailable");return}
  posts:=[]string{};seen:=map[string]bool{}
  for _,v:=range instagram.SocialContent(raw,account){
   id:=strings.Split(instagram.Str(v["id"]),"_")[0]
   if instagram.Str(v["user_id"])==account&&instagram.ValidThreadID(id)&&!seen[id]{posts=append(posts,id);seen[id]=true}
   if len(posts)==3{break}
  }
  if p.g.Account()!=account{fail(w,409,"account changed");return}
  if len(posts)==0{write(w,200,webWatchConfig{Account:account,Interval:180,Posts:[]webWatchEntry{}});return}
  next,e:=normalizeWatch(old,account,true,180,posts,time.Now().Unix());if e!=nil{fail(w,400,"invalid discovered posts");return}
  if e=saveWebWatch(p,next);e!=nil{fail(w,500,"cannot save watch settings");return};write(w,200,next)
 })
 mux.HandleFunc("GET /app/web-commerce/settings",func(w http.ResponseWriter,r *http.Request){p:=current(r);c,e:=loadWebWatch(p);if e!=nil{fail(w,500,"watch configuration unavailable");return};write(w,200,c)})
 mux.HandleFunc("PUT /app/web-commerce/settings",func(w http.ResponseWriter,r *http.Request){p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);var in struct{Enabled bool `json:"enabled"`;Interval int `json:"interval_seconds"`;Posts []string `json:"posts"`};if safeInput(r,&in)!=nil{fail(w,400,"invalid watch configuration");return};old,e:=loadWebWatch(p);if e!=nil{fail(w,500,"watch configuration unavailable");return};c,e:=normalizeWatch(old,p.g.Account(),in.Enabled,in.Interval,in.Posts,time.Now().Unix());if e!=nil{fail(w,400,e.Error());return};if c.Enabled{meta,e:=loadMeta(p.dir);if e!=nil||meta.Enabled&&meta.AppSecret!=""{fail(w,409,"disable the Meta comment callback before enabling web comment watch");return}};if e=saveWebWatch(p,c);e!=nil{fail(w,500,"cannot save watch settings");return};write(w,200,c)})
 mux.HandleFunc("GET /social/web-commerce/comments/{id}",func(w http.ResponseWriter,r *http.Request){p:=current(r);id:=r.PathValue("id");if !instagram.ValidThreadID(id){fail(w,400,"comment ID required");return};v,e:=s.webCommerceContext(r.Context(),p,id);if e==sql.ErrNoRows{fail(w,404,"comment not observed for this account");return};if e!=nil{fail(w,502,"comment context unavailable");return};write(w,200,v)})
 mux.HandleFunc("POST /social/web-commerce/comments/{id}/dm",func(w http.ResponseWriter,r *http.Request){p:=current(r);id:=r.PathValue("id");var in struct{Text string `json:"text"`;Confirm bool `json:"confirm"`;Requested bool `json:"customer_requested_dm"`};if safeInput(r,&in)!=nil||!in.Confirm||!in.Requested||!instagram.ValidThreadID(id)||strings.TrimSpace(in.Text)==""||len(in.Text)>1000{fail(w,400,"explicit confirmation, customer request for DM and text required");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);account:=p.g.Account();c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return};v,e:=sendObservedCommentDM(r.Context(),p.s,c,account,id,strings.TrimSpace(in.Text));if e==sql.ErrNoRows{fail(w,404,"comment not observed for this account");return};if e!=nil{fail(w,409,"DM not confirmed; inspect stored state");return};if v.MessageID!=""{v.MessageID=instagram.PublicMessageID(v.MessageID)};write(w,200,v)})
}
