package instagram

import (
 "context"
 "fmt"
 "strings"
)

// Native sticker tray and send operation IDs observed in mautrix/meta's
// Instagram web client. This is not the existing cutout generic-share route.
var stickerTrayProfile=socialReadProfile{"27793508156903587","IGDComposerRichContentStickersV2Query","/api/graphql"}
var storeStickerProfile=socialReadProfile{"29499963042934119","IGDirectStoreStickerSendMutation","/api/graphql"}

func validStoreStickerID(id string)bool{return id!=""&&len(id)<=512&&strings.TrimSpace(id)==id&&!strings.ContainsAny(id,"\r\n\x00")}
func(c *Client) StickerTray(ctx context.Context,search string)(Object,error){
 if len([]rune(search))>100{return nil,fmt.Errorf("sticker search exceeds 100 characters")}
 raw,e:=c.socialQuery(ctx,stickerTrayProfile,Object{"search_query":search},InboxURL);if e!=nil{return nil,e}
 out,e:=decodeStickerTray(raw);c.observeReadDecode(stickerTrayProfile.Name,stickerTrayProfile.Path,e);return out,e
}
func decodeStickerTray(raw Object)(Object,error){
 root:=Obj(Obj(raw["data"])["xig_igd_stickers_query"])
 edges,ok:=Obj(root["sections"])["edges"].([]any);if !ok{return nil,fmt.Errorf("%w: sticker sections unavailable",ErrDrift)}
 packs:=[]Object{};seen:=map[string]bool{};total:=0
 for _,v:=range edges{
  n:=Obj(Obj(v)["node"]);id:=Str(n["id"])
  if Str(n["type"])!="FIRST_PARTY_STICKER"||!validStoreStickerID(id)||seen[id]{continue};seen[id]=true
  pack:=Object{"id":id,"title":Str(n["title"]),"stickers":[]Object{}}
  if u:=Str(Obj(n["icon_v2"])["light_selected"]);CDNURL(u){pack["icon_url"]=u}
  rows,ok:=Obj(n["stickers"])["edges"].([]any);if !ok{return nil,fmt.Errorf("%w: sticker pack items unavailable",ErrDrift)}
  stickers:=[]Object{};ids:=map[string]bool{}
  for _,row:=range rows{
   m:=Obj(Obj(row)["node"]);sid:=Str(m["id"]);if !validStoreStickerID(sid)||ids[sid]{continue};ids[sid]=true
   item:=Object{"id":sid,"alt_text":Str(m["alt_text"])}
   webp:=Obj(Obj(m["animated_info"])["webp"]);if u:=Str(webp["url"]);CDNURL(u){item["preview_url"]=u;item["width"]=Int(webp["width"]);item["height"]=Int(webp["height"])}
   stickers=append(stickers,item);total++;if total>=500{break}
  }
  pack["stickers"]=stickers;packs=append(packs,pack);if len(packs)>=100||total>=500{break}
 }
 return Object{"packs":packs},nil
}
func stickerSendVariables(thread,id,reply string)Object{
 var quote any;if reply!=""{quote=reply}
 return Object{"data":Object{"sticker_id":id},"send_data":Object{"thread_id":thread,"offline_threading_id":mediaContextID(),"reply_to_message_id":quote,"recipient_users":nil,"forwarded_from_thread_id":nil,"is_forwarded_from_own_message":nil}}
}
func(c *Client) SendStoreSticker(ctx context.Context,thread,pack,id,reply string)(Object,error){
 if !ValidThreadID(thread)||!validStoreStickerID(pack)||!validStoreStickerID(id)||reply!=""&&!validMessageID(reply){return nil,fmt.Errorf("valid thread IGID, pack, sticker and optional reply ID required")}
 tray,e:=c.StickerTray(ctx,"");if e!=nil{return nil,e}
 found:=false
 for _,p:=range tray["packs"].([]Object){if p["id"]!=pack{continue};for _,item:=range p["stickers"].([]Object){if item["id"]==id{found=true;break}}}
 if !found{return nil,&socialProtocolError{"STICKER_NOT_IN_ACCOUNT_TRAY"}}
 raw,e:=c.socialQuery(ctx,storeStickerProfile,stickerSendVariables(thread,id,reply),InboxURL)
 if e!=nil{return nil,mediaFailure("send","native sticker send not confirmed; inspect Instagram before retry",true,e)}
 m:=Obj(Obj(raw["data"])["direct_store_sticker_send_with_slide_response"])
 if Str(m["message_id"])==""{return nil,mediaFailure("send","native sticker acknowledgement missing",true,ErrDrift)}
 return Object{"status":"acknowledged","message_id":Str(m["message_id"]),"timestamp_ms":Str(m["timestamp_ms"])},nil
}
