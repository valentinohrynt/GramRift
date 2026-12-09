package main

import (
 "context"
 "database/sql"
 "errors"
 "strings"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

type sharedHistoryReader interface{
 Thread(context.Context,string,int)(instagram.Object,error)
 History(context.Context,string,string,int)(instagram.Object,error)
}
var errSharedNotFound=errors.New("shared message not found in the selected conversation")
var errSharedThread=errors.New("selected conversation identity could not be confirmed")
func sharedNode(raw instagram.Object,id string)instagram.Object{
 edges,_:=instagram.Obj(raw["slide_messages"])["edges"].([]any)
 nodes:=[]instagram.Object{}
 for _,e:=range edges{nodes=append(nodes,instagram.Obj(instagram.Obj(e)["node"]))}
 if items,ok:=raw["items"].([]any);ok{for _,v:=range items{nodes=append(nodes,instagram.Obj(v))}}
 for _,n:=range nodes{for _,k:=range []string{"message_id","id","item_id"}{if instagram.Str(n[k])==id{return n}}}
 return nil
}
func sharedPageCursor(raw instagram.Object)string{
 p:=instagram.Obj(instagram.Obj(raw["slide_messages"])["page_info"]);if p["has_next_page"]!=true{return ""};s:=instagram.Str(p["end_cursor"]);if len(s)>4096{return ""};return s
}
func findSharedHistory(ctx context.Context,c sharedHistoryReader,key,fbid,cursor,id string)(instagram.Object,error){
 if !instagram.ValidThreadID(key)||len(id)==0||len(id)>512||len(cursor)>4096{return nil,errSharedThread}
 raw,e:=c.Thread(ctx,key,20);if e!=nil{return nil,e}
 // Derive the pagination thread ID from Instagram's selected-thread response.
 actual:=instagram.Str(raw["thread_fbid"]);if fbid!=""&&actual!=fbid{return nil,errSharedThread}
 if n:=sharedNode(raw,id);n!=nil{return n,nil}
 if !instagram.ValidThreadID(actual){return nil,errSharedThread}
 next:=cursor;if next==""{next=sharedPageCursor(raw)}
 seen:=map[string]bool{}
 for page:=0;page<3&&next!=""&&!seen[next];page++{
  seen[next]=true;raw,e=c.History(ctx,actual,next,20);if e!=nil{return nil,e}
  if returned:=instagram.Str(raw["thread_fbid"]);returned!=""&&returned!=actual{return nil,errSharedThread}
  if n:=sharedNode(raw,id);n!=nil{return n,nil};next=sharedPageCursor(raw)
 };return nil,errSharedNotFound
}
func sharedMediaID(data instagram.Object)string{
 if data["type"]=="ephemeral"{return ""}
 share:=instagram.Obj(data["share"])
 for _,k:=range []string{"media_id","id"}{if id:=instagram.Str(share[k]);instagram.ValidSocialID(id){return id}}
 for _,k:=range []string{"url","link_url","target_url","canonical_url","permalink"}{if id,e:=instagram.SocialMediaID(instagram.Str(share[k]));e==nil{return id}}
 if code:=instagram.Str(share["shortcode"]);code!=""{if id,e:=instagram.SocialMediaID("https://www.instagram.com/p/"+code+"/");e==nil{return id}}
 // A plain message containing exactly one distinct Instagram post/Reel link is also resolvable.
 var found string;var links []string;switch x:=data["links"].(type){case []string:links=x;case []any:for _,v:=range x{links=append(links,instagram.Str(v))}}
 for _,u:=range links{if id,e:=instagram.SocialMediaID(u);e==nil{if found!=""&&found!=id{return ""};found=id}};return found
}
func sharedPreview(data instagram.Object,accounts ...string)[]instagram.Object{
 if data["type"]=="ephemeral"{return nil}
 s:=instagram.Obj(data["share"]);if s==nil{return nil}
 preview:=instagram.Object{"type":"shared preview","id":instagram.Str(data["message_id"]),"caption":instagram.Str(s["title"]),"attachments":[]instagram.Object{}}
 if desc:=instagram.Str(s["description"]);desc!=""{preview["caption"]=strings.TrimSpace(instagram.Str(preview["caption"])+"\n"+desc)}
 for _,k:=range []string{"url","target_url","canonical_url","permalink","link_url"}{u:=instagram.Str(s[k]);if _,e:=instagram.SocialMediaID(u);e==nil{preview["permalink"]=u;break}}
 if u:=instagram.Str(s["preview_url"]);instagram.CDNURL(u){preview["attachments"]=[]instagram.Object{{"type":"image","source_url":u}};if len(accounts)>0{n:=instagram.Object{"item_type":"image","attachment":instagram.Object{"url":u,"item_type":"image"}};m:=instagram.Object{};instagram.NormalizeMessage(m,n,accounts[0]);preview["attachments"]=m["attachments"]}}
 if preview["caption"]==""&&preview["permalink"]==nil&&preview["attachments"]!=nil&&len(attachmentPreviewRows(preview["attachments"]))==0{return nil}
 return []instagram.Object{preview}
}
func selectedShare(data instagram.Object,quoted bool)instagram.Object{if data["type"]=="ephemeral"{return nil};if !quoted{return data};q:=instagram.Obj(data["reply_to"]);if q["available"]!=true{return nil};return q}
func(s *socialService) resolveShared(ctx context.Context,p *runtimeProfile,key,fbid,cursor,id string,quoted ...bool)(instagram.Object,error){
 account:=p.g.Account();if account==""{return nil,errors.New("account unavailable")}
 if id==""||len(id)>512{return nil,errSharedNotFound}
 var data instagram.Object
 v,e:=p.s.Message(ctx,account,id)
 if e==nil{data=instagram.Obj(v["data"])}else if e!=sql.ErrNoRows{return nil,e}
 if data["type"]=="ephemeral"{return nil,errors.New("ephemeral media is not available")}
 c,e:=p.g.Client();if e!=nil{return nil,errors.New("account not connected")}
 // Old or sparsely journaled messages can be resolved on demand from the
 // exact thread/page displayed in the inbox, not by scanning the inbox.
 wantQuote:=len(quoted)>0&&quoted[0];if key==""{key=instagram.Str(data["thread_key"])};if fbid==""{fbid=instagram.Str(data["thread_fbid"])}
 if sharedMediaID(selectedShare(data,wantQuote))==""&&key!=""{
  n,e:=findSharedHistory(ctx,c,key,fbid,cursor,id)
  if e!=nil&&data==nil{return nil,e}
  if n!=nil{data=instagram.Object{"message_id":id,"source":"history_lookup"};instagram.NormalizeMessage(data,n,account)}
 }
 if p.g.Account()!=account{return nil,errors.New("account changed")}
 if data==nil{return nil,errSharedNotFound}
 if wantQuote{data=selectedShare(data,true);if data==nil{return nil,errors.New("quoted message context unavailable")}}
 if data["type"]=="ephemeral"{return nil,errors.New("ephemeral media is not available")}
 mediaID:=sharedMediaID(data)
 preview:=sharedPreview(data,account);for _,item:=range preview{if e=p.s.RegisterMessageMedia(ctx,account,item);e!=nil{return nil,e}}
 if mediaID==""{if len(preview)>0{return instagram.Object{"items":preview,"source":"message_preview","notice":"Only share preview is available; Instagram did not expose a resolvable post or Reel ID."},nil};return nil,errors.New("shared media metadata unavailable in the selected message")}
 raw,e:=c.SocialRead(ctx,"media",mediaID,"")
 if p.g.Account()!=account{return nil,errors.New("account changed")}
 if e!=nil{if len(preview)>0{return instagram.Object{"items":preview,"source":"message_preview","notice":"Full media unavailable ("+instagram.SocialErrorCategory(e)+"); displaying the observed DM preview only."},nil};return nil,e}
 rows:=instagram.SocialContent(raw,account)
 if len(rows)==0{if len(preview)>0{return instagram.Object{"items":preview,"source":"message_preview","notice":"Full media schema unavailable; displaying the observed DM preview only."},nil};return nil,errors.New("Instagram did not return supported shared media")}
 for _,item:=range rows{if e=p.s.RegisterMessageMedia(ctx,account,item);e!=nil{return nil,e}}
 return instagram.Object{"items":rows,"source":"experimental_web"},nil
}

func attachmentPreviewRows(v any)[]any{switch x:=v.(type){case []any:return x;case []instagram.Object:r:=make([]any,len(x));for i,v:=range x{r[i]=v};return r};return nil}
