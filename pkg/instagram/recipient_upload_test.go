package instagram

import(
 "context"
 "errors"
 "io"
 "mime"
 "mime/multipart"
 "net/http"
 "strings"
 "testing"
 "time"
 "net/http/cookiejar"
)
type fixtureTransport func(*http.Request)(*http.Response,error)
func(f fixtureTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func response(r *http.Request,status int,body string)*http.Response{return &http.Response{StatusCode:status,Header:http.Header{},Body:io.NopCloser(strings.NewReader(body)),Request:r}}
func testWebClient(t *testing.T,fn fixtureTransport)*Client{
 t.Helper();jar,_:=cookiejar.New(nil);return &Client{s:Session{AccountID:"1",UserAgent:"fixture"},p:DefaultProfile,http:&http.Client{Jar:jar,Transport:fn,Timeout:time.Second}}
}
func TestWebRecipientExactMatch(t *testing.T){
 calls:=0;c:=testWebClient(t,func(r *http.Request)(*http.Response,error){
 calls++;if r.Method!="GET"||r.URL.Path!="/api/v1/users/web_profile_info/"||r.URL.Query().Get("username")!="sample.test"{t.Fatal(r.Method,r.URL.Path)}
 return response(r,200,"{\"data\":{\"user\":{\"id\":\"9007199254740993\",\"username\":\"Sample.Test\",\"full_name\":\"Fixture\"}}}"),nil
 });u,e:=c.LookupUser(context.Background(),"@sample.test");if e!=nil||Str(u["id"])!="9007199254740993"||calls!=1{t.Fatal(u,e,calls)}
 _,e=normalizeRecipient(Object{"id":"123","username":"other"},"sample.test");if !errors.Is(e,ErrRecipient){t.Fatal(e)}
 _,e=normalizeRecipient(Object{"id":"123","pk":"456","username":"sample.test"},"sample.test");if !errors.Is(e,ErrRecipient){t.Fatal(e)}
}
func TestRecipientStopsOnAuthAndRateLimit(t *testing.T){
 for _,status:=range []int{403,429}{calls:=0;c:=testWebClient(t,func(r *http.Request)(*http.Response,error){calls++;return response(r,status,"{}"),nil});_,e:=c.LookupUser(context.Background(),"sample");if e==nil||calls!=1{t.Fatal(status,e,calls)}}
}
func TestMercuryMultipartAndRejection(t *testing.T){
 calls:=0;c:=testWebClient(t,func(r *http.Request)(*http.Response,error){
 calls++
 if r.Method=="GET"{return response(r,200,"\"DTSGInitialData\",[],{\"token\":\"fixture-dtsg\"},\"LSD\",[],{\"token\":\"fixture-lsd\"},\"haste_session\":\"fixture-hs\",\"__spin_r\":123,\"__spin_b\":\"trunk\",\"__spin_t\":1234"),nil}
 if r.URL.Path!="/ajax/mercury/upload.php"{t.Fatal("unexpected send mutation")}
 _,params,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil{t.Fatal(e)}
 reader:=multipart.NewReader(r.Body,params["boundary"]);fields:=map[string]string{};files:=0
 for{p,e:=reader.NextPart();if e==io.EOF{break};if e!=nil{t.Fatal(e)};b,e:=io.ReadAll(p);if e!=nil{t.Fatal(e)}
 if p.FormName()=="farr"{files++;if !strings.HasSuffix(p.FileName(),".gif")||p.Header.Get("Content-Type")!="image/gif"||string(b)!="GIF89a"||!strings.Contains(p.Header.Get("Content-Disposition"),"name=\"farr\""){t.Fatal("incorrect attachment part")}}else{fields[p.FormName()]=string(b)}}
 if files!=1||fields["fb_dtsg"]!="fixture-dtsg"||fields["__hs"]!="fixture-hs"||fields["__req"]!="10"{t.Fatal(fields,files)}
 return response(r,200,"{\"error\":1357031,\"errorSummary\":\"private response\"}"),nil
 });c.req=9;_,e:=c.SendMedia(context.Background(),"123","fixture.gif",[]byte("GIF89a"),false,"");stage,reason,unknown:=ExplainMediaError(e);if calls!=2||stage!="upload"||unknown||!strings.Contains(reason,"1357031")||strings.Contains(reason,"private response"){t.Fatal(calls,stage,reason,unknown)}
}
func TestM4AMultipart(t *testing.T){
 b,typ,e:=mercuryBody(map[string]string{"voice_clip":"true"},"original.m4a","audio/mp4",[]byte("fixture"));if e!=nil{t.Fatal(e)};_,p,e:=mime.ParseMediaType(typ);if e!=nil{t.Fatal(e)};r:=multipart.NewReader(b,p["boundary"]);a,e:=r.NextPart();if e!=nil||a.FormName()!="voice_clip"{t.Fatal(e)};file,e:=r.NextPart();if e!=nil||!strings.HasSuffix(file.FileName(),".m4a")||file.Header.Get("Content-Type")!="audio/mp4"{t.Fatal(e)}
}

func TestWebRecipient404UsesVerifiedProfilePage(t *testing.T){
 calls:=0
 c:=testWebClient(t,func(r *http.Request)(*http.Response,error){
  calls++
  switch r.URL.Path{
  case "/api/v1/users/web_profile_info/":return response(r,404,"{}"),nil
  case "/sample.test/":return response(r,200,`{"profile_id":"9007199254740993"}`),nil
  case "/direct/inbox/":return response(r,200,`"DTSGInitialData",[],{"token":"fixture-dtsg"},"LSD",[],{"token":"fixture-lsd"},"haste_session":"fixture-hs","__spin_r":123,"__spin_b":"trunk","__spin_t":1234`),nil
  case "/api/graphql":
   if e:=r.ParseForm();e!=nil||r.Form.Get("doc_id")!=DefaultProfile.UserProfile{t.Fatal("incorrect profile query",e)}
   return response(r,200,`{"data":{"user":{"id":"9007199254740993","username":"sample.test"}}}`),nil
  default:t.Fatalf("unexpected endpoint %s",r.URL.Path);return nil,nil
  }
 })
 u,e:=c.LookupUser(context.Background(),"sample.test");if e!=nil||Str(u["id"])!="9007199254740993"||calls!=4{t.Fatal(u,e,calls)}
}
func TestWebRecipient404OnBothRoutes(t *testing.T){
 calls:=0;c:=testWebClient(t,func(r *http.Request)(*http.Response,error){calls++;return response(r,404,"{}"),nil})
 _,e:=c.LookupUser(context.Background(),"sample.test");if !errors.Is(e,ErrRecipient)||calls!=2{t.Fatal(e,calls)}
}
