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
 c:=Obj(n["content"])
 for _,root:=range []Object{n,c}{
  for _,k:=range []string{"media_share","clip","clip_share","reel_share","story_share","xma","link","link_preview","share"}{
   v:=Obj(root[k]);if v==nil{continue}
   m:=map[string]any{"kind":k}
   for _,nested:=range []string{"media","clip","reel","story"}{if x:=Obj(v[nested]);x!=nil{for _,field:=range []string{"id","pk","media_id","code","shortcode"}{if value:=Str(x[field]);value!=""{if field=="id"||field=="pk"||field=="media_id"{m["media_id"]=value}else{m["shortcode"]=value}}}}}
   for _,field:=range []string{"id","media_id","shortcode","title","description","text","caption"}{if x:=Str(v[field]);x!=""&&len(x)<=4096{m[field]=x}}
   for _,field:=range []string{"url","link_url","target_url","canonical_url"}{if x:=Str(v[field]);validWebLink(x){m[field]=x}}
   return m
  }
 }
 if kind=="share"||kind=="story"||kind=="reel"||kind=="link"{return map[string]any{"kind":kind,"metadata_available":false}}
 return nil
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
 var q Object
 for _,root:=range []Object{n,c}{for _,k:=range []string{"replied_to_message","reply_to_message","replied_to_item","quoted_message","reply_to"}{if q=Obj(root[k]);q!=nil{break}};if q!=nil{break}}
 id:=messageString(n["reply_to_message_id"],n["replied_to_message_id"],n["replied_to_item_id"],c["reply_to_message_id"],q["message_id"],q["item_id"],q["id"],n["reply_to_item_id"],c["replied_to_message_id"])
 if id==""{return}
 reply:=map[string]any{"message_id":id,"available":false}
 if q!=nil{normalizeMessage(reply,q,account,false);reply["body"]=reply["text"];reply["available"]=reply["text"]!=""||len(reply["attachments"].([]map[string]any))>0||reply["share"]!=nil;delete(reply,"reply_to")}
 data["reply_to"]=reply
}
