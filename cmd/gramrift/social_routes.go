package main
import("os";"errors";"net/http";"net/url";"strings";"github.com/valentinohrynt/GramRift/pkg/instagram")
func(s *socialService) routes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile){
 s.commerceRoutes(mux,current);s.webCommerceRoutes(mux,current);s.webPublishRoutes(mux,current);s.webScheduleRoutes(mux,current)
 mux.HandleFunc("GET /social/capabilities",func(w http.ResponseWriter,r *http.Request){p:=current(r);c,e:=loadMeta(p.dir);ready:=map[string]string{};if _,operator:=requestOperator(r);!operator{ready=instagram.OwnedDeleteCapabilities(p.dir,p.g.Account())};write(w,200,map[string]any{"native_delete_contracts":ready,"web_state":p.g.Status()["state"],"account_id":p.g.Account(),"meta_enabled":e==nil&&c.Enabled,"web_protocol":"experimental","story_batch":"experimental","story_batch_max_owners":instagram.MaxStoryBatch,"native_story_reply":"experimental_native_web_graphql","protocol_capture":os.Getenv("GRAMRIFT_PROTOCOL_CAPTURE")=="1"||os.Getenv("GRAMRIFT_STORY_BROWSER_DEBUG")=="1","native_share":"experimental","native_stickers":"experimental_tray_and_send","web_publishing":"experimental_photo_feed_story_carousel_mp4_story_and_reel","web_schedule":"experimental_local_queue","voice_video_call":"experimental_local_native_browser","instagram_notes":"experimental_read_create_delete","online_presence":"experimental_selected_thread_snapshot","meta_optional":true,"web_comment_watch":"experimental_opt_in","web_comment_dm":"ordinary_dm_with_explicit_customer_request","comment_private_reply":e==nil&&c.Enabled&&c.WebAccount!=""&&c.WebAccount==p.g.Account()&&c.AppSecret!="","public_story_comment":"observed_read_and_experimental_browser_submission","saved_collections":"experimental_read_create_delete_membership","explore":"unsupported","live":"unsupported"})})
 mux.HandleFunc("GET /app/social/settings",func(w http.ResponseWriter,r *http.Request){c,e:=loadMeta(current(r).dir);if e!=nil{fail(w,500,"Meta settings unavailable");return};write(w,200,publicMeta(c))})
 mux.HandleFunc("PUT /app/social/settings",func(w http.ResponseWriter,r *http.Request){p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);var in metaInput;if safeInput(r,&in)!=nil{fail(w,400,"invalid settings");return};old,e:=loadMeta(p.dir);if e!=nil{fail(w,500,"Meta settings unavailable");return};c:=in.metaConfig;if in.RemoveToken{c.Token="";c.Enabled=false}else if c.Token==""{c.Token=old.Token};if in.RemoveWebhook{c.AppSecret="";c.VerifyToken=""}else{if c.AppSecret==""{c.AppSecret=old.AppSecret};if c.VerifyToken==""{c.VerifyToken=old.VerifyToken}}
 c.WebAccount=p.g.Account()
 if !validMeta(c){fail(w,400,"valid Graph version, user ID, token and paired webhook credentials required");return}
 if c.Enabled{verified,e:=s.verifyMeta(r.Context(),c);if e!=nil{fail(w,409,e.Error());return};if c.WebAccount!=""{web,e:=p.g.Client();if e!=nil{fail(w,409,"connect linked web account to verify matching username");return};raw,e:=web.SocialRead(r.Context(),"profile",instagram.Str(verified["username"]),"");if e!=nil{fail(w,409,"linked web account verification unavailable");return};u:=instagram.Obj(instagram.Obj(raw["data"])["user"]);if u==nil{u=instagram.Obj(raw["user"])};uid:=instagram.Str(u["id"]);if uid==""{uid=instagram.Str(u["pk"])};if uid!=c.WebAccount{fail(w,409,"Meta token and connected web account do not match");return}}}
 if c.Enabled&&c.AppSecret!=""{watch,e:=loadWebWatch(p);if e!=nil||watch.Enabled{fail(w,409,"disable web comment watch before enabling Meta comment callback");return}};if e=saveMeta(p.dir,c);e!=nil{fail(w,500,"cannot save configuration");return};write(w,200,publicMeta(c))})
 mux.HandleFunc("GET /social/web/{kind}",func(w http.ResponseWriter,r *http.Request){
 p:=current(r);account:=p.g.Account();c,e:=p.g.Client();if e!=nil{fail(w,409,"web session not connected");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
 kind,id,cursor:=r.PathValue("kind"),strings.TrimSpace(r.URL.Query().Get("id")),r.URL.Query().Get("cursor");
 if kind=="presence"{
  if !instagram.ValidThreadID(id)||cursor!=""{fail(w,400,"valid existing conversation lookup key required");return}
  v,e:=c.ThreadPresence(r.Context(),id);if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{fail(w,502,"Instagram presence: "+instagram.SocialErrorCategory(e))};return}
  if account!=p.g.Account(){fail(w,409,"account changed");return};write(w,200,v);return
 }
 if kind=="notes"{
  if id!=""||cursor!=""{fail(w,400,"notes do not accept ID or cursor");return}
  v,e:=c.Notes(r.Context());if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{fail(w,502,"Instagram notes: "+instagram.SocialErrorCategory(e))};return}
  if account!=p.g.Account(){fail(w,409,"account changed");return};v["source"]="experimental_web";write(w,200,v);return
 }
 if kind=="stickers"{
  if len([]rune(id))>100||cursor!=""{fail(w,400,"invalid sticker search or cursor");return}
  v,e:=c.StickerTray(r.Context(),id);if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{fail(w,502,"Instagram sticker tray: "+instagram.SocialErrorCategory(e))};return}
  if account!=p.g.Account(){fail(w,409,"account changed");return};v["source"]="experimental_web";write(w,200,v);return
 }
 if kind=="saved-collections"||kind=="saved-posts"||kind=="story-comments"{
  var raw instagram.Object
  switch kind{
  case "saved-collections":if id!=""||cursor!=""{fail(w,400,"collections do not accept ID or cursor");return};raw,e=c.SavedCollections(r.Context())
  case "saved-posts":if len(cursor)>2048||(id!=""&&id!="all"&&!instagram.ValidThreadID(id)){fail(w,400,"invalid collection ID or cursor");return};raw,e=c.SavedPosts(r.Context(),id,cursor)
  case "story-comments":if cursor!=""||!instagram.ValidSocialID(id)||!strings.Contains(id,"_"){fail(w,400,"story media and owner ID required; no cursor");return};raw,e=c.ObservedStoryComments(r.Context(),id)
  }
  if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{fail(w,502,"Instagram "+kind+": "+instagram.SocialErrorCategory(e))};return}
  if account!=p.g.Account(){fail(w,409,"account changed");return}
  raw["source"]="experimental_web"
  if kind=="saved-posts"{items:=instagram.SocialContent(raw,account);for _,item:=range items{if item["attachments"]!=nil{if e=p.s.RegisterMessageMedia(r.Context(),account,item);e!=nil{fail(w,500,"media index unavailable");return}}};raw=instagram.Object{"source":"experimental_web","items":items,"cursor":instagram.Str(raw["next_max_id"])}}
  write(w,200,raw);return
 }
 if kind=="user-stories-batch"{
  ids:=strings.Split(id,",");seen:=map[string]bool{}
  if len(ids)>instagram.MaxStoryBatch||cursor!=""{fail(w,400,"provide up to 25 numeric owner IDs without a cursor");return}
  for _,owner:=range ids{if !instagram.ValidThreadID(owner)||seen[owner]{fail(w,400,"provide distinct numeric owner IDs");return};seen[owner]=true}
  groups,e:=c.StoryBatch(r.Context(),ids);if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{fail(w,502,"Instagram Story batch: "+instagram.SocialErrorCategory(e))};return}
  if account!=p.g.Account(){fail(w,409,"account changed");return}
  owners:=make([]map[string]any,0,len(ids))
  for _,owner:=range ids{
   items:=instagram.SocialContent(groups[owner],account)
   for _,item:=range items{item["context"]="story";if item["attachments"]!=nil{if e=p.s.RegisterMessageMedia(r.Context(),account,item);e!=nil{fail(w,500,"media index unavailable");return}}}
   owners=append(owners,map[string]any{"owner_id":owner,"items":items})
  }
  write(w,200,map[string]any{"source":"experimental_web","owners":owners});return
 }
 if (kind=="profile"||kind=="user-feed"||kind=="user-reels"||kind=="user-stories"||kind=="viewers")&&id==""{fail(w,400,"select a username or story first");return};if (kind=="media"||kind=="comments")&&!instagram.ValidSocialID(id){if _,e=instagram.SocialPostCode(id);e!=nil{fail(w,400,e.Error());return}}
 if kind=="viewers"{if !instagram.ValidSocialID(id){fail(w,400,"select an active story you own");return};own,e:=c.SocialRead(r.Context(),"user-stories",account,"");if e!=nil{fail(w,502,"own story ownership unavailable: "+instagram.SocialErrorCategory(e));return};found:=false;for _,item:=range instagram.SocialContent(own,account){if item["id"]==id{found=true}};if !found{fail(w,403,"only confirmed own story viewers");return}}
 raw,e:=c.SocialRead(r.Context(),kind,id,cursor);if e!=nil{if errors.Is(e,instagram.ErrRate){fail(w,429,"Instagram rate limited; stop requests")}else{detail:=instagram.GraphQLDiagnosticSummary(e);if detail!=""{detail=" · "+detail};fail(w,502,"Instagram "+kind+": "+instagram.SocialErrorCategory(e)+detail+"; no retry or alternate identity attempted")};return};if account!=p.g.Account(){fail(w,409,"account changed");return}
 out:=map[string]any{"source":"experimental_web","cursor":instagram.Str(raw["next_max_id"]),"items":[]instagram.Object{}}
 if kind=="user-reels"{out["notice"]=instagram.Str(raw["notice"])}
 switch kind{case "stories","viewers":out["users"]=instagram.SocialUsers(raw);if kind=="stories"{out["items"]=instagram.SocialContent(raw,account)}
 case "comments":out["items"]=instagram.SocialComments(raw)
 case "notifications":out["items"]=instagram.SocialNotifications(raw)
 case "profile":u:=instagram.Obj(instagram.Obj(raw["data"])["user"]);if u==nil{u=instagram.Obj(raw["user"])};if u==nil{fail(w,502,"profile response missing");return};out["user"]=map[string]any{"id":instagram.Str(u["id"]),"username":instagram.Str(u["username"]),"full_name":instagram.Str(u["full_name"]),"biography":instagram.Str(u["biography"]),"avatar":instagram.Str(u["profile_pic_url"])}
 default:out["items"]=instagram.SocialContent(raw,account)}
 if rows,ok:=out["items"].([]instagram.Object);ok{for _,item:=range rows{if kind=="stories"||kind=="user-stories"{item["context"]="story"};if item["attachments"]!=nil{if e=p.s.RegisterMessageMedia(r.Context(),account,item);e!=nil{fail(w,500,"media index unavailable");return}}}};write(w,200,out)
 })
 mux.HandleFunc("GET /social/shared/{id}",func(w http.ResponseWriter,r *http.Request){
 p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
 q:=r.URL.Query();v,e:=s.resolveShared(r.Context(),p,q.Get("thread_key"),q.Get("thread_fbid"),q.Get("cursor"),instagram.CanonicalMessageID(r.PathValue("id")),q.Get("quoted")=="true")
 if e!=nil{switch{case errors.Is(e,instagram.ErrRate):fail(w,429,"Instagram rate limited; stop requests");case errors.Is(e,errSharedNotFound):fail(w,404,"shared message not found in the selected conversation; reload the message");case errors.Is(e,errSharedThread):fail(w,400,e.Error());default:fail(w,502,"shared content unavailable or protocol incompatible")};return};write(w,200,v)
 })
 mux.HandleFunc("POST /social/web/note-action",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  var in struct{Action string `json:"action"`;Text string `json:"text"`;ID string `json:"note_id"`;Account string `json:"account_id"`;Audience int `json:"audience"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||in.Account==""||in.Account!=p.g.Account()||(in.Action!="create"&&in.Action!="delete"){fail(w,400,"confirmed action and matching connected account required");return}
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return}
  var out instagram.Object
  if in.Action=="create"{out,e=c.CreateNote(r.Context(),strings.TrimSpace(in.Text),in.Audience)}else{out,e=c.DeleteNote(r.Context(),in.ID)}
  if e!=nil{status:=502;if errors.Is(e,instagram.ErrRate){status=429};_,reason,unknown:=instagram.ExplainMediaError(e);if !unknown{reason=instagram.SocialErrorCategory(e)};write(w,status,map[string]any{"error":reason,"outcome_unknown":unknown});return};write(w,200,out)
 })
 mux.HandleFunc("POST /social/web/collection-action",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  var in struct{Action string `json:"action"`;Name string `json:"name"`;ID string `json:"collection_id"`;Media string `json:"media_id"`;Experimental bool `json:"experimental"`;Account string `json:"account_id"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||in.Account==""||in.Account!=p.g.Account()||(in.Action!="create"&&in.Action!="delete"&&in.Action!="add-media"&&in.Action!="remove-media")||((in.Action=="add-media"||in.Action=="remove-media")&&!in.Experimental){fail(w,400,"confirmed action and matching connected account required");return}
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return}
  var out instagram.Object
  if in.Action=="create"{out,e=c.CreateSavedCollection(r.Context(),strings.TrimSpace(in.Name))}else if in.Action=="delete"{out,e=c.DeleteSavedCollection(r.Context(),in.ID)}else{media,parseErr:=instagram.SocialMediaID(strings.TrimSpace(in.Media));if parseErr!=nil{fail(w,400,"valid saved post ID or Instagram link required");return};out,e=c.ChangeSavedMembership(r.Context(),in.ID,media,in.Action=="add-media")}
  if e!=nil{status:=502;if errors.Is(e,instagram.ErrRate){status=429};_,_,unknown:=instagram.ExplainMediaError(e);write(w,status,map[string]any{"error":instagram.SocialErrorCategory(e),"outcome_unknown":unknown});return};write(w,200,out)
 })
 mux.HandleFunc("POST /social/web/sticker-send",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  var in struct{Thread string `json:"thread_id"`;Pack string `json:"pack_id"`;Sticker string `json:"sticker_id"`;Reply string `json:"reply_to_message_id"`;Confirm bool `json:"confirm"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.Thread)||in.Pack==""||in.Sticker==""{fail(w,400,"thread IGID, pack, sticker and explicit confirmation required");return};in.Reply=canonicalReplyID(in.Reply)
  c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return}
  out,e:=c.SendStoreSticker(r.Context(),in.Thread,in.Pack,in.Sticker,in.Reply);if e!=nil{status:=502;if errors.Is(e,instagram.ErrRate){status=429};_,_,unknown:=instagram.ExplainMediaError(e);write(w,status,map[string]any{"error":instagram.SocialErrorCategory(e),"outcome_unknown":unknown});return};write(w,200,out)
 })
 mux.HandleFunc("POST /social/web/call-browser",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  var in struct{Thread string `json:"thread_key"`;Account string `json:"account_id"`;Mode string `json:"mode"`;Confirm bool `json:"confirm"`;Experimental bool `json:"experimental"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Experimental||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||!instagram.ValidThreadID(in.Thread)||(in.Mode!="voice"&&in.Mode!="video"){fail(w,400,"matching account, thread, call mode, explicit confirmation and experimental opt-in required");return}
  out,e:=p.g.StartBrowserCall(r.Context(),in.Account,in.Thread,in.Mode);if e!=nil{stage,reason,unknown:=instagram.ExplainMediaError(e);if stage==""{reason=instagram.SocialErrorCategory(e)};write(w,502,map[string]any{"error":reason,"outcome_unknown":unknown});return};write(w,202,out)
 })
 mux.HandleFunc("GET /social/web/call-browser",func(w http.ResponseWriter,r *http.Request){p:=current(r);write(w,200,p.g.BrowserCallStatus(p.g.Account()))})
 mux.HandleFunc("POST /social/web/call-browser/stop",func(w http.ResponseWriter,r *http.Request){p:=current(r);var in struct{ID string `json:"call_id"`;Account string `json:"account_id"`;Confirm bool `json:"confirm"`};if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||in.ID==""{fail(w,400,"matching account and confirmation required");return};if e:=p.g.StopBrowserCall(in.Account,in.ID);e!=nil{fail(w,409,e.Error());return};write(w,202,map[string]string{"status":"closing_browser"})})
 mux.HandleFunc("POST /social/web/owned-media-delete",func(w http.ResponseWriter,r *http.Request){
  if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return}
  p:=current(r);var in struct{Account string `json:"account_id"`;Media string `json:"media_id"`;Kind string `json:"kind"`;Confirm bool `json:"confirm"`;Experimental bool `json:"experimental"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Experimental||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||!instagram.ValidSocialID(in.Media){fail(w,400,"explicit confirmation of exact owned media required");return}
  if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"connected account required");return}
  evidence,ok:=instagram.OwnedDeleteCapabilities(p.dir,in.Account)[in.Kind]
  if !ok||evidence==""{write(w,409,map[string]any{"error":"Native delete contract awaiting exact matching local capture; no deletion submitted","outcome_unknown":false});return}
  journal,e:=beginOwnedDelete(p.dir,in.Account,in.Media,in.Kind)
  if e!=nil{status:=500;reason:="Cannot persist deletion attempt; no deletion submitted";if errors.Is(e,os.ErrExist){status=409;reason="Previous deletion attempt is unresolved. Check visibility and inspect Instagram before resolving."};write(w,status,map[string]any{"error":reason,"outcome_unknown":errors.Is(e,os.ErrExist)});return}
  out,e:=c.DeleteOwnedPost(r.Context(),in.Account,in.Kind,in.Media,evidence)
  if e!=nil{status:=502;if errors.Is(e,instagram.ErrRate){status=429};stage,reason,unknown:=instagram.ExplainMediaError(e);if stage=="preparation"{reason=instagram.SocialErrorCategory(e)};if !unknown{if removeErr:=os.Remove(journal);removeErr!=nil{write(w,500,map[string]any{"error":"Deletion not submitted; journal cleanup failed","outcome_unknown":true});return}};write(w,status,map[string]any{"error":reason,"outcome_unknown":unknown});return}
  if p.g.Account()!=in.Account{write(w,409,map[string]any{"error":"account changed; inspect Instagram","outcome_unknown":true});return};write(w,200,out)
 })
 mux.HandleFunc("POST /social/web/owned-media-delete-resolve",func(w http.ResponseWriter,r *http.Request){
  if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return}
  p:=current(r);var in struct{Account string `json:"account_id"`;Media string `json:"media_id"`;Kind string `json:"kind"`;Confirm bool `json:"confirm"`;Checked bool `json:"checked_instagram"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Checked||in.Account!=p.g.Account(){fail(w,400,"explicit Instagram inspection and matching account required");return}
  if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  path,e:=ownedDeleteJournalPath(p.dir,in.Account,in.Media,in.Kind);if e!=nil{fail(w,400,"invalid own media");return}
  if e=validateOwnedDeleteJournal(path,in.Account,in.Media,in.Kind);e!=nil{fail(w,409,"matching unresolved deletion journal unavailable");return}
  c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"connected matching account required");return}
  out,e:=c.CheckOwnedProfileMedia(r.Context(),in.Account,in.Media,in.Kind)
  if e!=nil{status:=502;if errors.Is(e,instagram.ErrRate){status=429};fail(w,status,instagram.SocialErrorCategory(e));return}
  if p.g.Account()!=in.Account||out["status"]!="visible"{fail(w,409,"Exact owned media still not confirmed visible; journal retained");return}
  if e=os.Remove(path);e!=nil{fail(w,500,"journal cleanup failed");return}
  write(w,200,map[string]any{"status":"cleared_for_explicit_retry","mutation_submitted":false})
 })
 mux.HandleFunc("POST /social/web/story-delete",func(w http.ResponseWriter,r *http.Request){
  if _,ok:=requestOperator(r);ok{fail(w,403,"administrator required");return}
  p:=current(r);var in struct{Account string `json:"account_id"`;Media string `json:"media_id"`;Confirm bool `json:"confirm"`;Experimental bool `json:"experimental"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Experimental||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||!instagram.ValidSocialID(in.Media){fail(w,400,"explicit confirmation of experimental own Story deletion required");return}
  c,e:=p.g.Client();if e!=nil||c.Session().AccountID!=in.Account{fail(w,409,"connected matching account required");return}
  if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  out,e:=c.DeleteOwnedStory(r.Context(),in.Account,in.Media)
  if e!=nil{status:=502;if errors.Is(e,instagram.ErrRate){status=429};stage,reason,unknown:=instagram.ExplainMediaError(e);if stage==""{reason=instagram.SocialErrorCategory(e)};write(w,status,map[string]any{"error":reason,"outcome_unknown":unknown});return}
  if p.g.Account()!=in.Account{write(w,409,map[string]any{"error":"account changed; inspect Instagram","outcome_unknown":true});return};write(w,200,out)
 })
 mux.HandleFunc("POST /social/web/story-browser-action",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id)
  var in struct{Action string `json:"action"`;Media string `json:"media_id"`;Text string `json:"text"`;Account string `json:"account_id"`;Confirm bool `json:"confirm"`;Experimental bool `json:"experimental"`}
  if safeInput(r,&in)!=nil||!in.Confirm||!in.Experimental||!instagram.ValidThreadID(in.Account)||in.Account!=p.g.Account()||(in.Action!="story-reply"&&in.Action!="story-comment"){fail(w,400,"matching account, explicit confirmation and experimental opt-in required");return}
  var out instagram.Object;var e error;code:=202
  if in.Action=="story-reply"&&os.Getenv("GRAMRIFT_PROTOCOL_CAPTURE")!="1"&&os.Getenv("GRAMRIFT_STORY_BROWSER_DEBUG")!="1"{
   c,err:=p.g.Client();if err!=nil{fail(w,409,"web session unavailable");return};out,e=c.SendStoryReply(r.Context(),in.Account,in.Media,strings.TrimSpace(in.Text));code=200
  }else{out,e=p.g.BrowserStory(r.Context(),in.Account,in.Media,in.Action,strings.TrimSpace(in.Text))}
  if e!=nil{stage,reason,unknown:=instagram.ExplainMediaError(e);if stage==""{reason=instagram.SocialErrorCategory(e)};status:=502;if errors.Is(e,instagram.ErrRate){status=429};write(w,status,map[string]any{"error":reason,"stage":stage,"outcome_unknown":unknown});return}
  write(w,code,out)
 })
 mux.HandleFunc("POST /social/web/action",func(w http.ResponseWriter,r *http.Request){p:=current(r);var in struct{instagram.SocialAction;Confirm bool `json:"confirm"`};if safeInput(r,&in)!=nil||!in.Confirm{fail(w,400,"explicit confirmation required");return};c,e:=p.g.Client();if e!=nil{fail(w,409,"web session unavailable");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);out,e:=c.SocialMutate(r.Context(),in.SocialAction);if e!=nil{fail(w,502,"Instagram "+in.Action+": "+instagram.SocialErrorCategory(e)+"; check Instagram before retry");return};write(w,200,out)})
 mux.HandleFunc("GET /social/meta/{kind}",func(w http.ResponseWriter,r *http.Request){p:=current(r);c,e:=loadMeta(p.dir);if e!=nil||!c.Enabled||(c.WebAccount!=""&&p.g.Account()!=c.WebAccount){fail(w,409,"Meta adapter disabled or linked web account changed");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);kind:=r.PathValue("kind");cursor:=r.URL.Query().Get("cursor");id:=r.URL.Query().Get("id");if kind=="media"||kind=="stories"{v,e:=s.graphList(r.Context(),c,kind,cursor);if e!=nil{fail(w,502,e.Error());return};write(w,200,v);return};if kind=="account"{v,e:=s.verifyMeta(r.Context(),c);if e!=nil{fail(w,502,e.Error());return};write(w,200,v);return}
 if kind!="comments"||!instagram.ValidThreadID(id)||len(cursor)>2048{fail(w,400,"invalid Meta request");return};q:=url.Values{"fields":{"id,text,username,timestamp"},"limit":{"20"}};if cursor!=""{q.Set("after",cursor)};v,e:=s.graph(r.Context(),c,"GET",id+"/comments",q);if e!=nil{fail(w,502,e.Error());return};next:="";if instagram.Obj(v["paging"])["next"]!=nil{next=instagram.Str(instagram.Obj(instagram.Obj(v["paging"])["cursors"])["after"])};write(w,200,map[string]any{"items":instagram.SocialComments(v),"cursor":next,"source":"meta_graph"})
 })
 mux.HandleFunc("POST /social/meta/comment",func(w http.ResponseWriter,r *http.Request){p:=current(r);var in struct{ID string `json:"id"`;Action string `json:"action"`;Text string `json:"text"`;Confirm bool `json:"confirm"`};if safeInput(r,&in)!=nil||!in.Confirm||!instagram.ValidThreadID(in.ID)||len(in.Text)>2200{fail(w,400,"comment ID and explicit confirmation required");return};if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);c,e:=loadMeta(p.dir);if e!=nil||!c.Enabled||(c.WebAccount!=""&&p.g.Account()!=c.WebAccount){fail(w,409,"Meta adapter disabled or linked web account changed");return};method,path,params:="POST",in.ID,url.Values{};switch in.Action{case "reply":if strings.TrimSpace(in.Text)==""{fail(w,400,"text required");return};path+="/replies";params.Set("message",in.Text);case "hide":params.Set("hide","true");case "unhide":params.Set("hide","false");case "delete":method="DELETE";default:fail(w,400,"unsupported action");return};v,e:=s.graph(r.Context(),c,method,path,params);if e!=nil{fail(w,502,e.Error());return};write(w,200,map[string]any{"id":instagram.Str(v["id"]),"success":v["success"],"verification_required":true})})
 mux.HandleFunc("GET /social/publisher/jobs",func(w http.ResponseWriter,r *http.Request){p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);v,e:=loadJobs(p);if e!=nil{fail(w,500,"publisher unavailable");return};write(w,200,v)})
 mux.HandleFunc("POST /social/publisher/jobs",func(w http.ResponseWriter,r *http.Request){p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);c,e:=loadMeta(p.dir);if e!=nil||!c.Enabled||(c.WebAccount!=""&&p.g.Account()!=c.WebAccount){fail(w,409,"configure matching Meta adapter first");return};var in publishInput;if safeInput(r,&in)!=nil{fail(w,400,"invalid publishing input");return};v,e:=s.createJob(p,c,in);if e!=nil{fail(w,400,e.Error());return};write(w,201,v)})
 mux.HandleFunc("POST /social/publisher/jobs/{id}/action",func(w http.ResponseWriter,r *http.Request){p:=current(r);if !s.lock(p.id){fail(w,409,"social worker busy");return};defer s.unlock(p.id);var in struct{Action string `json:"action"`;Confirm bool `json:"confirm"`};if safeInput(r,&in)!=nil||!in.Confirm{fail(w,400,"explicit confirmation required");return};rows,e:=loadJobs(p);if e!=nil{fail(w,500,"publisher unavailable");return};for i:=range rows{j:=&rows[i];if j.ID!=r.PathValue("id"){continue};switch in.Action{case "approve":if j.State!="draft"{fail(w,409,"only draft can be approved");return};j.State="queued";case "cancel":if j.State!="draft"&&j.State!="queued"&&j.State!="processing"{fail(w,409,"cannot cancel");return};j.State="cancelled";case "delete":if !terminalJob(j.State)&&j.State!="draft"{fail(w,409,"cancel active job first");return};rows=append(rows[:i],rows[i+1:]...);default:fail(w,400,"unsupported action");return};if e=saveJobs(p,rows);e!=nil{fail(w,500,"publisher save failed");return};write(w,200,rows);return};fail(w,404,"job not found")})
}
