package main
import("context";"errors";"testing";"github.com/valentinohrynt/GramRift/pkg/instagram")
type sharedHistoryFixture struct{raw instagram.Object;pages map[string]instagram.Object;calls []string}
func(f *sharedHistoryFixture) Thread(_ context.Context,key string,limit int)(instagram.Object,error){f.calls=append(f.calls,"thread:"+key);return f.raw,nil}
func(f *sharedHistoryFixture) History(_ context.Context,id,cursor string,limit int)(instagram.Object,error){f.calls=append(f.calls,id+":"+cursor);if p:=f.pages[cursor];p!=nil{return p,nil};return nil,errors.New("unexpected page")}
func TestSharedOlderMessage(t *testing.T){
 f:=&sharedHistoryFixture{raw:instagram.Object{"thread_fbid":"99","slide_messages":instagram.Object{"page_info":instagram.Object{"has_next_page":true,"end_cursor":"first"}}},pages:map[string]instagram.Object{"older":{"thread_fbid":"99","slide_messages":instagram.Object{"edges":[]any{instagram.Object{"node":instagram.Object{"message_id":"mid.old","content":instagram.Object{"__typename":"SlideMessageXMAContent","xma_url":"https://www.instagram.com/reel/B/"}}}}}}}}
 n,e:=findSharedHistory(context.Background(),f,"12","99","older","mid.old");if e!=nil||len(f.calls)!=2{t.Fatal(n,e,f.calls)}
 data:=instagram.Object{"message_id":"mid.old"};instagram.NormalizeMessage(data,n,"account");if sharedMediaID(data)!="1"{t.Fatalf("missing XMA media ID: %#v",data)}
 if _,e=findSharedHistory(context.Background(),f,"12","98","older","mid.old");!errors.Is(e,errSharedThread){t.Fatal("mismatched thread accepted",e)}
}
func TestSharedPreviewNotFullMedia(t *testing.T){data:=instagram.Object{};instagram.NormalizeMessage(data,instagram.Object{"content":instagram.Object{"__typename":"SlideMessageXMAContent","xma_title":"Shared post","xma_preview_url":"https://scontent.fbcdn.net/preview.jpg","id":"123"}},"account");if sharedMediaID(data)!=""||len(sharedPreview(data))!=1{t.Fatal(data)}}
