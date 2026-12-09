package instagram

import "strings"

// A carousel is a sequence of children, not a collection of alternative
// renditions of its cover. Keep this adapter separate from DM normalization.
func socialCarouselAttachments(children []any,account string)[]map[string]any{
 out:=[]map[string]any{}
 for _,entry:=range children{
  if len(out)>=20{break}
  child:=Obj(entry);if child==nil||mediaRestricted(child){continue}
  kind:="image"
  if mediaTypeCode(child["media_type"])==2||child["video_versions"]!=nil{kind="video"}
  poster:=socialImageCandidate(child)
  var chosen Object
  if kind=="video"{
   versions,_:=child["video_versions"].([]any)
   for _,v:=range versions{
    m:=Obj(v);u:=Str(m["url"]);mime:=strings.ToLower(Str(m["mime_type"]))
    if CDNURL(u)&&(mime==""||strings.HasPrefix(mime,"video/mp4")){chosen=m;break}
   }
   if chosen==nil{if u:=Str(child["video_url"]);CDNURL(u){chosen=Object{"url":u}}}
  }else if poster!=""{chosen=Object{"url":poster}}
  if chosen==nil{continue}
  // Copy only selected attachment metadata. Never expose sibling URLs,
  // raw manifests, or restricted child media.
  value:=Object{"url":Str(chosen["url"]),"__typename":kind}
  for _,k:=range []string{"width","height","mime_type"}{if v:=chosen[k];v!=nil{value[k]=v}}
  rows:=normalizedAttachments(Object{"attachment":value},kind,account)
  if len(rows)==0{continue}
  r:=rows[0];if kind=="video"&&poster!=""{r["preview_url"]=poster}
  if id:=messageString(child["pk"],child["id"]);ValidSocialID(id){r["upstream_id"]=id}
  out=append(out,r)
 }
 return out
}
func socialImageCandidate(child Object)string{
 candidates,_:=Obj(child["image_versions2"])["candidates"].([]any)
 for _,v:=range candidates{if u:=Str(Obj(v)["url"]);CDNURL(u){return u}}
 if u:=Str(child["media_url"]);CDNURL(u){return u}
 return ""
}
