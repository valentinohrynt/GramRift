package instagram

import "strings"

// SocialContent normalizes explicit media fields; it never exposes private raw
// responses, tracking data, account tokens or unrecognized media URLs.
func SocialContent(raw Object,account string)[]Object{
 out:=[]Object{};seen:=map[string]bool{}
 var walk func(any,int)
 walk=func(x any,depth int){
  if depth>8||len(out)>=100{return}
  switch v:=x.(type){
  case []any:for _,item:=range v{walk(item,depth+1)}
  case map[string]any:
   id:=messageString(v["pk"],v["id"]);code:=messageString(v["code"],v["shortcode"])
   hasMedia:=v["image_versions2"]!=nil||v["video_versions"]!=nil||v["carousel_media"]!=nil||v["media_type"]!=nil||v["media_url"]!=nil
   if mediaRestricted(v){return}
   if ValidSocialID(id)&&hasMedia&&!seen[id]{
    seen[id]=true;kind:="unknown";switch mediaTypeCode(v["media_type"]){case 1:kind="image";case 2:kind="video";case 8:kind="share"}
    if v["video_versions"]!=nil{kind="video"};if kind=="unknown"&&v["image_versions2"]!=nil{kind="image"}
    if kind=="unknown"{kind=normalizedType(Str(v["media_type"]))}
    n:=Object{"item_type":kind,"media":v}
    if u:=Str(v["media_url"]);CDNURL(u){n["attachment"]=Object{"url":u,"__typename":kind}}
    data:=Object{"message_id":id,"text":messageString(Obj(v["caption"])["text"],v["caption"]),"content_type":kind}
    NormalizeMessage(data,n,account)
    if data["type"]=="ephemeral"{return}
    if children,ok:=v["carousel_media"].([]any);ok&&len(children)>0{data["attachments"]=socialCarouselAttachments(children,account)}
    user:=Obj(v["user"]);if user==nil{user=Obj(v["owner"])}
    item:=Object{"id":id,"shortcode":code,"type":data["type"],"caption":data["text"],"attachments":data["attachments"],"username":messageString(user["username"],v["username"]),"user_id":messageString(user["pk"],user["id"]),"product_type":messageString(v["product_type"],v["media_product_type"])}
    if kind=="video"{
     candidates,_:=Obj(v["image_versions2"])["candidates"].([]any)
     for _,candidate:=range candidates{if u:=Str(Obj(candidate)["url"]);CDNURL(u){item["preview_url"]=u;break}}
    }
    if liked,ok:=v["has_liked"].(bool);ok{item["has_liked"]=liked};if saved,ok:=postActionState(v,"save");ok{item["has_saved"]=saved}
    for _,k:=range []string{"can_comment","can_reply","comments_disabled"}{if b,ok:=v[k].(bool);ok{item[k]=b}}
    if comments,ok:=v["story_comments"].([]any);ok{item["story_comments"]=SocialComments(Object{"comments":comments})}
    if ValidThreadID(strings.Split(id,"_")[0])&&ValidThreadID(Str(item["user_id"])){if parts:=strings.Split(id,"_");len(parts)==1||parts[1]==item["user_id"]{item["story_action_id"]=parts[0]+"_"+Str(item["user_id"])}}
    if identity,e:=mediaIdentity(v);e==nil{
     item["media_pk"]=identity.PK;item["upstream_media_id"]=identity.ID;item["media_kind"]=identity.Kind
     if link:=identity.permalink();link!=""{item["permalink"]=link}
    }
    for _,k:=range []string{"like_count","comment_count","taken_at","timestamp"}{if value,ok:=v[k];ok{item[k]=value}}
    out=append(out,item);return
   }
   for _,k:=range []string{"items","feed_items","media_or_ad","media","reel","reels_media","tray","reels","data","node","edges","children"}{if v[k]!=nil{if k=="reels"{if m:=Obj(v[k]);m!=nil{for _,x:=range m{walk(x,depth+1)};continue}};walk(v[k],depth+1)}}
  }
 }
 walk(raw,0);return out
}
func SocialComments(raw Object)[]Object{
 rows,_:=raw["comments"].([]any);if rows==nil{rows,_=raw["data"].([]any)}
 out:=[]Object{};for _,v:=range rows{if len(out)>=100{break};m:=Obj(v);id:=messageString(m["pk"],m["id"]);if !ValidSocialID(id){continue};out=append(out,Object{"id":id,"text":Str(m["text"]),"username":messageString(Obj(m["user"])["username"],m["username"]),"sender_id":messageString(Obj(m["user"])["pk"],Obj(m["user"])["id"],m["user_id"]),"parent_id":messageString(m["parent_comment_id"],m["parent_id"]),"timestamp":messageString(m["created_at"],m["timestamp"])})};return out
}
func SocialUsers(raw Object)[]Object{
 rows,_:=raw["users"].([]any);if rows==nil{rows,_=raw["tray"].([]any)}
 out:=[]Object{};for _,v:=range rows{if len(out)>=100{break};m:=Obj(v);if u:=Obj(m["user"]);u!=nil{m=u};id:=messageString(m["pk"],m["id"]);if !ValidSocialID(id){continue};row:=Object{"id":id,"username":Str(m["username"]),"full_name":Str(m["full_name"])};if u:=Str(m["profile_pic_url"]);CDNURL(u){row["avatar"]=u};out=append(out,row)};return out
}
func SocialNotifications(raw Object)[]Object{
 out:=[]Object{};for _,key:=range []string{"new_stories","old_stories"}{rows,_:=raw[key].([]any);for _,v:=range rows{if len(out)>=100{return out};m:=Obj(v);a:=Obj(m["args"]);out=append(out,Object{"type":Str(m["story_type"]),"text":Str(a["text"]),"timestamp":Str(a["timestamp"])})}};return out
}
