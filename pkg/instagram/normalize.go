package instagram

import (
 "crypto/sha256"
 "encoding/hex"
 "net/url"
 "regexp"
 "strings"
)

func messageString(v ...any) string {
 for _,x:=range v {if s:=Str(x);s!=""{return s}}
 return ""
}
func CDNURL(raw string) bool {
 u,e:=url.Parse(raw);if e!=nil||len(raw)>8192||u.Scheme!="https"||u.User!=nil||u.Fragment!=""||(u.Port()!=""&&u.Port()!="443"){return false}
 h:=strings.ToLower(u.Hostname())
 return strings.HasSuffix(h,".cdninstagram.com")||strings.HasSuffix(h,".fbcdn.net")
}
func normalizedType(raw string) string {
 s:=strings.ToLower(raw)
 switch {
 case strings.Contains(s,"raven")||strings.Contains(s,"ephemeral")||strings.Contains(s,"view_once"):return "ephemeral"
 case strings.Contains(s,"voice")||strings.Contains(s,"audio"):return "audio"
 case strings.Contains(s,"sticker"):return "sticker"
 case strings.Contains(s,"animated")||strings.Contains(s,"gif"):return "gif"
 case strings.Contains(s,"reel")||strings.Contains(s,"clip"):return "reel"
 case strings.Contains(s,"story"):return "story"
 case strings.Contains(s,"media_share")||strings.Contains(s,"post")||strings.Contains(s,"xma"):return "share"
 case strings.Contains(s,"video"):return "video"
 case strings.Contains(s,"photo")||strings.Contains(s,"image"):return "image"
 case strings.Contains(s,"link"):return "link"
 case strings.Contains(s,"text"):return "text"
 }
 return "unknown"
}
var httpLink=regexp.MustCompile("https?://[^\\s<>\"']+")
func validWebLink(raw string) bool {u,e:=url.Parse(raw);return e==nil&&len(raw)<=4096&&(u.Scheme=="https"||u.Scheme=="http")&&u.Hostname()!=""&&u.User==nil}
func messageLinks(text string) []string {
 out:=[]string{};seen:=map[string]bool{}
 for _,v:=range httpLink.FindAllString(text,32){v=strings.TrimRight(v,".,;!?)]}");if validWebLink(v)&&!seen[v]{out=append(out,v);seen[v]=true}}
 return out
}
func mediaRestricted(n Object) bool {
 for _,k:=range []string{"is_ephemeral","is_view_once","is_disappearing","is_vanish_mode"}{if n[k]==true{return true}}
 for _,k:=range []string{"view_mode","item_type","__typename"}{v:=strings.ToLower(Str(n[k]));if strings.Contains(v,"raven")||strings.Contains(v,"once")||strings.Contains(v,"ephemeral")||strings.Contains(v,"replay")||strings.Contains(v,"vanish"){return true}}
 if n["visual_media"]!=nil||n["raven_media"]!=nil||n["ephemeral_media"]!=nil{return true}
 if v:=Str(n["view_mode"]);v!=""&&v!="0"&&strings.ToLower(v)!="permanent"{return true}
 return false
}
func normalizedAttachments(n Object,kind string,account string) []map[string]any {
 out:=[]map[string]any{};seen:=map[string]bool{}
 if kind=="ephemeral"||mediaRestricted(n)||mediaRestricted(Obj(n["content"])){return out}
 var walk func(any,string,int)
 walk=func(value any,hint string,depth int){
  if depth>7||len(out)>=16{return}
  switch v:=value.(type){
  case []any:for _,x:=range v{walk(x,hint,depth+1)}
  case map[string]any:
   if mediaRestricted(v){return}
   t:=normalizedType(messageString(v["__typename"],v["item_type"],v["mime_type"]))
   if t=="unknown"||t=="share"||t=="reel"||t=="story"{t=hint}
   if t=="unknown"&&Int(v["media_type"])==1{t="image"};if t=="unknown"&&Int(v["media_type"])==2{t="video"}
   if v["video_versions"]!=nil{t="video"}
   if t=="unknown"&&v["image_versions2"]!=nil{t="image"}
   if t=="image"||t=="video"||t=="audio"||t=="gif"||t=="sticker"{
    raw:=messageString(v["attachment_cdn_url"],v["url"],v["video_url"],v["audio_src"],v["audio_url"])
    if CDNURL(raw)&&!seen[raw]{
     seen[raw]=true;sum:=sha256.Sum256([]byte(account+"\x00"+raw));id:=hex.EncodeToString(sum[:])
     a:=map[string]any{"id":id,"type":t,"source_url":raw,"download_url":"/media/"+id}
     if m:=Str(v["mime_type"]);len(m)<=100&&m!=""{a["mime_type"]=m}
     if id:=messageString(v["attachment_fbid"],v["id"]);id!=""{a["upstream_id"]=id}
     for _,k:=range []string{"width","height","duration_ms","file_size"}{if x:=Int(v[k]);x>0{a[k]=x}}
     out=append(out,a)
    }
   }
   // Only known attachment containers; never recurse into arbitrary URL fields or quotes.
   for _,k:=range []string{"content","attachment","attachments","animated_media","videos","audio_attachments","media","voice_media","audio","image_versions2","candidates","video_versions","carousel_media","sticker","sticker_media"}{
    next:=t
    switch k{case "video_versions","videos":next="video";case "audio","voice_media","audio_attachments":next="audio";case "image_versions2":if t=="video"{continue};next="image";case "animated_media":next="gif";case "sticker","sticker_media":next="sticker"}
    // Iris candidates are alternative renditions, not independent attachments.
    x:=v[k];if k=="candidates"||k=="video_versions"{if arr,ok:=x.([]any);ok&&len(arr)>0{x=arr[0]}}
    if x!=nil{walk(x,next,depth+1)}
   }
  }
 }
 walk(n,kind,0);return out
}
func shareMetadata(n Object,kind string) map[string]any {
 if kind!="share"&&kind!="story"&&kind!="reel"&&kind!="link"{return nil}
 out:=map[string]any{"kind":kind,"metadata_available":false}
 // XMA containers can contain arrays, nested cards, and target metadata.
 // Do not use a generic XMA attachment ID as a media ID or follow a redirect.
 visited:=0
 var walk func(any,int,bool)
 walk=func(x any,depth int,media bool){
  if depth>7||visited>=128{return};visited++
  switch v:=x.(type){
  case []any:for _,item:=range v{if visited>=128{break};walk(item,depth+1,media)}
  case map[string]any:
   if mediaRestricted(v){return}
   for _,field:=range []string{"media_id","target_media_id","media_pk","ig_media_id","story_media_id"}{if id:=Str(v[field]);ValidSocialID(id)&&out["media_id"]==nil{out["media_id"]=id}}
   if media&&out["media_id"]==nil{for _,field:=range []string{"pk","id"}{if id:=Str(v[field]);ValidSocialID(id){out["media_id"]=id;break}}}
   for _,field:=range []string{"shortcode","code"}{if code:=Str(v[field]);code!=""&&len(code)<=12&&out["shortcode"]==nil{if _,e:=shortcodeNumber(code);e==nil{out["shortcode"]=code}}}
   for _,field:=range []string{"url","link_url","target_url","canonical_url","permalink","xma_url","xma_target_url","media_url","action_url","web_url"}{
    if u:=Str(v[field]);u!=""&&len(u)<=4096{if _,e:=SocialMediaID(u);e==nil&&out["url"]==nil{out["url"]=u}else if kind=="link"&&validWebLink(u)&&out["url"]==nil{out["url"]=u}}
   }
   for _,pair:=range [][2]string{{"title","title"},{"xma_title","title"},{"description","description"},{"xma_description","description"},{"subtitle","description"},{"caption","description"}}{if s:=Str(v[pair[0]]);s!=""&&len(s)<=4096&&out[pair[1]]==nil{out[pair[1]]=s}}
   for _,field:=range []string{"preview_url","preview_image_url","thumbnail_url","image_url","xma_preview_url"}{if u:=Str(v[field]);CDNURL(u)&&out["preview_url"]==nil{out["preview_url"]=u}}
   for _,key:=range []string{"content","media_share","clip","clip_share","reel_share","story_share","xma","xma_content","xma_attachment","xma_attachments","xma_media","xma_items","share","link","link_preview","attachment","attachments","target","target_object","action","actions","cta","cta_button","media","reel","story","item","items","preview","preview_image","thumbnail"}{
    if child:=v[key];child!=nil{walk(child,depth+1,key=="media"||key=="reel"||key=="story"||key=="clip"||key=="media_share")}
   }
  }
 }
 walk(n,0,false)
 if len(out)>2{out["metadata_available"]=true}
 return out
}
// NormalizeMessage adds a versioned, bounded envelope to the existing transport fields.
func NormalizeMessage(data map[string]any,n Object,account string) {
 normalizeMessage(data,n,account,true)
}
func normalizeMessage(data map[string]any,n Object,account string,quote bool) {
 c:=Obj(n["content"]);raw:=messageString(data["content_type"],c["__typename"],n["item_type"],n["__typename"])
 kind:=normalizedType(raw)
 text:=messageString(data["text"],n["text_body"],c["text_body"],c["xma_text_body"],n["text"])
 if mediaRestricted(n)||mediaRestricted(c){kind="ephemeral"}
 attachments:=normalizedAttachments(n,kind,account)
 if (kind=="unknown"||kind=="text")&&len(attachments)>0{kind=Str(attachments[0]["type"])}
 if kind=="unknown"&&text!=""{kind="text"}
 if kind=="text"&&len(messageLinks(text))>0{kind="link"}
 data["schema_version"]=2;data["platform"]="instagram";data["type"]=kind;data["text"]=text;data["attachments"]=attachments;data["links"]=messageLinks(text);data["reply_to"]=nil
 if m:=shareMetadata(n,kind);m!=nil&&kind!="ephemeral"{data["share"]=m}
 if kind=="ephemeral"{data["media_unavailable_reason"]="ephemeral_or_view_once";return}
 if !quote{return}
 // Observed Iris client_context and DGW offline_threading_id are the same
 // logical send identifier. Conflicting values are not used as aliases.
 x,y:=Str(n["client_context"]),Str(n["offline_threading_id"])
 if (x==""||y==""||x==y){v:=messageString(x,y);if len(v)>0&&len(v)<=128&&!strings.ContainsAny(v,"\r\n\x00"){data["client_context"]=v}}
 var q Object
 for _,root:=range []Object{n,c}{for _,k:=range []string{"replied_to_message","reply_to_message","replied_to_item","quoted_message","reply_to"}{if q=Obj(root[k]);q!=nil{break}};if q!=nil{break}}
 id:=messageString(n["reply_to_message_id"],n["replied_to_message_id"],n["replied_to_item_id"],c["reply_to_message_id"],q["message_id"],q["item_id"],q["id"],n["reply_to_item_id"],c["replied_to_message_id"])
 if id==""{return}
 reply:=map[string]any{"message_id":id,"available":false}
 if q!=nil{normalizeMessage(reply,q,account,false);reply["body"]=reply["text"];reply["available"]=reply["text"]!=""||len(reply["attachments"].([]map[string]any))>0||reply["share"]!=nil;delete(reply,"reply_to")}
 data["reply_to"]=reply
}
