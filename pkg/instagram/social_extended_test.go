package instagram

import "testing"

func TestSavedCollectionsDecoder(t *testing.T){
 raw:=Object{"data":Object{"viewer":Object{"collections_unified_with_auto_collections":Object{"edges":[]any{Object{"node":Object{"collection_id":"123","collection_name":"Inspiration","__typename":"MediaCollection","collection_media_count":3}},Object{"node":Object{"collection_id":"123"}},Object{"node":Object{"collection_id":"bad"}}}}}}}
 v,e:=decodeSavedCollections(raw);if e!=nil{t.Fatal(e)}
 rows:=v["items"].([]Object);if len(rows)!=1||rows[0]["id"]!="123"||rows[0]["automatic"]!=false{t.Fatal(rows)}
 if _,e=decodeSavedCollections(Object{});e==nil{t.Fatal("missing response schema accepted")}
}
func TestStickerTrayDecoder(t *testing.T){
 sticker:=Object{"id":"opaqueSticker","alt_text":"Hello","animated_info":Object{"webp":Object{"url":"https://x.fbcdn.net/a.webp","width":48,"height":48}}}
 pack:=Object{"id":"pack123","type":"FIRST_PARTY_STICKER","title":"Test","stickers":Object{"edges":[]any{Object{"node":sticker}}}}
 raw:=Object{"data":Object{"xig_igd_stickers_query":Object{"sections":Object{"edges":[]any{Object{"node":pack}}}}}}
 v,e:=decodeStickerTray(raw);if e!=nil{t.Fatal(e)}
 packs:=v["packs"].([]Object);if len(packs)!=1{t.Fatal(v)}
 rows:=packs[0]["stickers"].([]Object);if len(rows)!=1||rows[0]["id"]!="opaqueSticker"||rows[0]["preview_url"]==nil{t.Fatal(rows)}
 sticker["animated_info"]=Object{"webp":Object{"url":"https://example.test/sticker.webp"}}
 v,e=decodeStickerTray(raw);if e!=nil{t.Fatal(e)};if v["packs"].([]Object)[0]["stickers"].([]Object)[0]["preview_url"]!=nil{t.Fatal("non-CDN preview exposed")}
 if _,e=decodeStickerTray(Object{});e==nil{t.Fatal("missing schema accepted")}
 vars:=stickerSendVariables("123","opaqueSticker","mid.quote");if Obj(vars["data"])["sticker_id"]!="opaqueSticker"||Obj(vars["send_data"])["thread_id"]!="123"||Obj(vars["send_data"])["reply_to_message_id"]!="mid.quote"{t.Fatal(vars)}
}
func TestWebPhotoPublishContract(t *testing.T){
 path,vars:=photoConfigure("feed","123","caption");if path!="/api/v1/media/configure/"||vars.Get("caption")!="caption"||vars.Get("upload_id")!="123"{t.Fatal(path,vars)}
 path,vars=photoConfigure("story","123","");if path!="/api/v1/media/configure_to_story/"||vars.Get("configure_mode")!="1"{t.Fatal(path,vars)}
 raw:=Object{"status":"ok","media":Object{"pk":"123","user":Object{"pk":"456"}}}
 out,e:=decodePhotoPublish(raw,"456");if e!=nil||out["status"]!="acknowledged"||out["verification_required"]!=true{t.Fatal(out,e)}
 for _,v:=range []Object{Object{"status":"ok"},raw,Object{"status":"fail","media":Object{"pk":"123"}}}{if _,e=decodePhotoPublish(v,"999");e==nil{t.Fatal("unconfirmed publish accepted",v)}}
}
