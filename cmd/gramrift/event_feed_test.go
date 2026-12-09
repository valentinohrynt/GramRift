package main
import("context";"encoding/json";"net/http/httptest";"path/filepath";"testing";"strconv";"github.com/valentinohrynt/GramRift/internal/store")
func TestCursorFeedPaginationIsolation(t *testing.T){
 s,e:=store.Open(filepath.Join(t.TempDir(),"events.db"));if e!=nil{t.Fatal(e)};defer s.DB.Close()
 ctx:=context.Background()
 for i:=0;i<125;i++{if e=s.Save(ctx,"account-a",0,0,"a"+strconv.Itoa(i),"chat.typing",map[string]string{"thread_id":"123"},"");e!=nil{t.Fatal(e)}}
 if e=s.Save(ctx,"account-b",0,0,"secret","message.received",map[string]string{"text":"other account"},"");e!=nil{t.Fatal(e)}
 type batch struct{Cursor string;Events []struct{Event struct{Account string "json:\"account_id\""}};Reset bool}
 fetch:=func(q string)batch{t.Helper();w:=httptest.NewRecorder();eventFeed(w,httptest.NewRequest("GET","/app/event-feed"+q,nil),s,"account-a");var b batch;if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&b)!=nil{t.Fatal(w.Code,w.Body.String())};for _,v:=range b.Events{if v.Event.Account!="account-a"{t.Fatal("cross-account event")}};return b}
 head:=fetch("");if head.Cursor=="0"||len(head.Events)!=0{t.Fatal(head)}
 a:=fetch("?after=0");b:=fetch("?after="+a.Cursor);if len(a.Events)!=100||len(b.Events)!=25||b.Cursor!=head.Cursor{t.Fatal(len(a.Events),len(b.Events),b.Cursor,head.Cursor)}
 if !fetch("?after=99999999").Reset{t.Fatal("missing cursor reset")}
}
