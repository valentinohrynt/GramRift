package store
import("context";"database/sql";"testing";"path/filepath";"strings";"time")
func TestMediaIndexReplyAndCache(t *testing.T){
 ctx:=context.Background();s,e:=Open(filepath.Join(t.TempDir(),"media.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close()
 a:=strings.Repeat("a",64);b:=strings.Repeat("b",64);hash:=strings.Repeat("c",64)
 msg:=map[string]any{"message_id":"mid.1","thread_fbid":"1","type":"image","text":"hello","attachments":[]map[string]any{{"id":a,"type":"image","source_url":"https://x.fbcdn.net/photo"}}}
 if e=s.Save(ctx,"acct",0,0,"evt1","message.received",msg,"");e!=nil{t.Fatal(e)}
 quote:=map[string]any{"message_id":"mid.1","available":false}
 if e=s.Save(ctx,"acct",0,0,"evt2","message.received",map[string]any{"message_id":"mid.2","thread_fbid":"1","reply_to":quote},"");e!=nil{t.Fatal(e)}
 if quote["available"]!=true||quote["body"]!="hello"{t.Fatalf("quote %#v",quote)}
 if _,e=s.MediaRef(ctx,"other",a);e!=sql.ErrNoRows{t.Fatal("cross account reference",e)}
 if v,e:=s.PendingMedia(ctx,"acct",[]string{"image"},0);e!=nil||v.ID!=a||v.Attempted!=0{t.Fatalf("pending media: %+v %v",v,e)}
 if e=s.CacheMedia(ctx,"acct",a,hash,"image/jpeg",[]byte("test"),4);e!=nil{t.Fatal(e)}
 if v,e:=s.MediaRef(ctx,"acct",a);e!=nil||v.Hash!=hash||v.Attempted!=1{t.Fatalf("cached media: %+v %v",v,e)}
 msg["message_id"]="mid.3";msg["attachments"]=[]map[string]any{{"id":b,"type":"image","source_url":"https://x.fbcdn.net/other"}}
 if e=s.Save(ctx,"acct",0,0,"evt3","message.received",msg,"");e!=nil{t.Fatal(e)}
 if e=s.CacheMedia(ctx,"acct",b,hash,"image/jpeg",[]byte("test"),4);e!=nil{t.Fatal("duplicate quota",e)}
 if usage,e:=s.MediaTotalUsage(ctx);e!=nil||usage!=4{t.Fatal(usage,e)}
 if e=s.PurgeMedia(ctx,time.Now().Unix()+1);e!=nil{t.Fatal(e)}
 if usage,e:=s.MediaTotalUsage(ctx);e!=nil||usage!=0{t.Fatal(usage,e)}
 if _,_,e=s.MediaBytes(ctx,"acct",hash);e!=sql.ErrNoRows{t.Fatal("cache not purged",e)}
}
