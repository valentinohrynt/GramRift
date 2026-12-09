package main
import("context";"encoding/json";"io";"net/http";"net/http/httptest";"path/filepath";"strings";"testing";"time";"github.com/valentinohrynt/GramRift/internal/store";"github.com/valentinohrynt/GramRift/pkg/instagram")
func TestCommercePrivateReplyOnce(t *testing.T){
 db,e:=store.Open(filepath.Join(t.TempDir(),"commerce.db"));if e!=nil{t.Fatal(e)};defer db.DB.Close();ctx:=context.Background();c:=defaultMeta();c.Enabled=true;c.UserID="123";c.WebAccount="456";c.Token="test-token"
 data:=map[string]any{"professional_id":"123","comment_id":"789","comment_field":"comments","media_id":"111","sender_id":"222"};if e=db.Save(ctx,"456",0,0,"evt","comment.received",data,"");e!=nil{t.Fatal(e)}
 svc:=newSocial();posts:=0;svc.client=&http.Client{Transport:socialRoundTrip(func(r *http.Request)(*http.Response,error){body:="";if r.Method=="GET"{body="{\"id\":\"789\",\"timestamp\":\""+time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)+"\"}"}else{posts++;var v map[string]any;if json.NewDecoder(r.Body).Decode(&v)!=nil||instagram.Obj(v["recipient"])["comment_id"]!="789"{t.Fatal("wrong comment recipient")};body="{\"message_id\":\"mid.test\"}"};return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)},nil})}
 for i:=0;i<2;i++{v,e:=svc.privateReply(ctx,db,c,"789","Thanks");if e!=nil||v.State!="acknowledged"{t.Fatal(v,e)}};if posts!=1{t.Fatal("duplicate send",posts)}
 c.WebAccount="999";if _,e=svc.privateReply(ctx,db,c,"789","Thanks");e==nil{t.Fatal("cross account send")};if posts!=1{t.Fatal("cross account upstream call")}
 for _,scope:=range []string{"read","send","social"}{if keyAllowed(appKey{Scope:scope},httptest.NewRequest("POST","/social/commerce/comments/789/private-reply",nil))!=(scope=="social"){t.Fatal("scope",scope)}}
}
func TestCommerceSharedLink(t *testing.T){
 if sharedMediaID(instagram.Object{"links":[]any{"https://www.instagram.com/p/B/"}})!="1"{t.Fatal("single link not resolved")}
 if sharedMediaID(instagram.Object{"links":[]any{"https://www.instagram.com/p/B/","https://www.instagram.com/reel/C/"}})!=""{t.Fatal("ambiguous product link")}
}

func TestCommerceQuoteSelection(t *testing.T){p:=instagram.Object{"type":"text","reply_to":instagram.Object{"available":true,"type":"share","share":instagram.Object{"media_id":"123"}}};if sharedMediaID(selectedShare(p,true))!="123"{t.Fatal("quote missing")};if sharedMediaID(selectedShare(p,false))!=""{t.Fatal("quote treated as direct share")};p["type"]="ephemeral";if selectedShare(p,true)!=nil{t.Fatal("ephemeral context exposed")}}
func TestCommerceInterruptedReply(t *testing.T){
 db,e:=store.Open(filepath.Join(t.TempDir(),"commerce.db"));if e!=nil{t.Fatal(e)};defer db.DB.Close();ctx:=context.Background()
 c:=defaultMeta();c.Enabled=true;c.UserID="123";c.WebAccount="456";c.Token="test-token"
 if e=db.Save(ctx,"456",0,0,"evt","comment.received",map[string]any{"professional_id":"123","comment_id":"789","comment_field":"comments","media_id":"111","sender_id":"222"},"");e!=nil{t.Fatal(e)}
 if ok,e:=db.ClaimPrivateReply(ctx,"456","123","789");e!=nil||!ok{t.Fatal(ok,e)}
 s:=newSocial();s.client=&http.Client{Transport:socialRoundTrip(func(r *http.Request)(*http.Response,error){t.Fatal("interrupted send was retried");return nil,nil})}
 v,e:=s.privateReply(ctx,db,c,"789","Thanks");if e!=nil||v.State!="unknown"{t.Fatal(v,e)}
}
