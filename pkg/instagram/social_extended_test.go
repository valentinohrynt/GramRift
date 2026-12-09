package instagram

import ("testing";"encoding/binary")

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

func TestCollectionNameAndCarouselContract(t *testing.T){
 for _,name:=range []string{""," x","x\n","x\x00"}{if validCollectionName(name){t.Fatal("invalid collection name accepted")}}
 if !validCollectionName("Inspirasi 🎨"){t.Fatal("valid collection name rejected")}
 children:=[]Object{{"upload_id":"1"},{"upload_id":"2"}}
 v:=carouselConfigure(children,"3","caption");rows:=v["children_metadata"].([]Object);if rows[0]["upload_id"]!="1"||rows[1]["upload_id"]!="2"||v["client_sidecar_id"]!="3"{t.Fatal(v)}
}
func TestStoryMP4Metadata(t *testing.T){
 box:=func(kind string,data []byte)[]byte{b:=make([]byte,8);binary.BigEndian.PutUint32(b,uint32(8+len(data)));copy(b[4:],kind);return append(b,data...)}
 mvhd:=make([]byte,20);binary.BigEndian.PutUint32(mvhd[12:],1000);binary.BigEndian.PutUint32(mvhd[16:],5000)
 tkhd:=make([]byte,84);binary.BigEndian.PutUint32(tkhd[76:],1080<<16);binary.BigEndian.PutUint32(tkhd[80:],1920<<16)
 hdlr:=make([]byte,12);copy(hdlr[8:],"vide")
 trak:=box("trak",append(box("tkhd",tkhd),box("mdia",box("hdlr",hdlr))...))
 ftyp:=box("ftyp",[]byte("mp42\x00\x00\x00\x00mp42"))
 data:=append(ftyp,box("moov",append(box("mvhd",mvhd),trak...))...)
 f,e:=parseStoryVideo(data);if e!=nil||f.Width!=1080||f.Height!=1920||f.DurationMS!=5000{t.Fatal(f,e)}
 if _,e=parseStoryVideo(data[:len(data)-1]);e==nil{t.Fatal("truncated MP4 accepted")}
 binary.BigEndian.PutUint32(mvhd[16:],61000);data=append(append([]byte{},ftyp...),box("moov",append(box("mvhd",mvhd),trak...))...)
 if _,e=parseStoryVideo(data);e==nil{t.Fatal("overlong video accepted")}
}
