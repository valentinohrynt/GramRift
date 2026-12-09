package main
import("context";"errors";"io";"net/http";"net/http/httptest";"strings";"testing";"time";"github.com/valentinohrynt/GramRift/internal/webhook")
type socialRoundTrip func(*http.Request)(*http.Response,error)
func(f socialRoundTrip) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestPublisherContainerLifecycle(t *testing.T){
 p:=&runtimeProfile{dir:t.TempDir(),id:"default"};c:=defaultMeta();c.Enabled=true;c.UserID="123";c.Token="test-token"
 s:=newSocial();posts:=0
 s.client=&http.Client{Transport:socialRoundTrip(func(r *http.Request)(*http.Response,error){
  if r.URL.Host!="graph.instagram.com"||r.Header.Get("Authorization")!="Bearer test-token"{t.Fatal("incorrect Graph target or auth")}
  body:="";switch{case r.Method=="POST"&&strings.HasSuffix(r.URL.Path,"/media"):posts++;if e:=r.ParseForm();e!=nil||r.Form.Get("image_url")!="https://example.test/a.jpg"{t.Fatal("invalid container form")};body="{\"id\":\"456\"}"
  case r.Method=="GET"&&strings.HasSuffix(r.URL.Path,"/456"):body="{\"status_code\":\"FINISHED\"}"
  case r.Method=="POST"&&strings.HasSuffix(r.URL.Path,"/media_publish"):posts++;if e:=r.ParseForm();e!=nil||r.Form.Get("creation_id")!="456"{t.Fatal("invalid publish form")};body="{\"id\":\"789\"}"
  default:t.Fatal("unexpected request",r.Method,r.URL.Path)}
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(body)),Header:make(http.Header)},nil
 })}
 in:=publishInput{Kind:"image",Assets:[]publishAsset{{Type:"image",URL:"https://example.test/a.jpg"}},Confirm:true}
 _,e:=s.createJob(p,c,in);if e!=nil{t.Fatal(e)};rows,e:=loadJobs(p);if e!=nil||len(rows)!=1{t.Fatal("missing job",e)}
 s.advance(context.Background(),p,c,rows,0);if rows[0].State!="processing"||rows[0].Container!="456"{t.Fatal(rows[0])}
 rows[0].Next=time.Now().Add(-time.Second);s.advance(context.Background(),p,c,rows,0);if rows[0].State!="published"||rows[0].MediaID!="789"||posts!=2{t.Fatal(rows[0],posts)}
 rows[0].State="publishing";s.advance(context.Background(),p,c,rows,0);if rows[0].State!="unknown"||posts!=2{t.Fatal("interrupted publish retried")}
}
func TestPublisherAmbiguousCreate(t *testing.T){p:=&runtimeProfile{dir:t.TempDir(),id:"default"};c:=defaultMeta();c.Enabled=true;c.UserID="123";c.Token="test-token";s:=newSocial();calls:=0;s.client=&http.Client{Transport:socialRoundTrip(func(r *http.Request)(*http.Response,error){calls++;return nil,errors.New("synthetic timeout")})}
 _,e:=s.createJob(p,c,publishInput{Kind:"image",Assets:[]publishAsset{{Type:"image",URL:"https://example.test/a.jpg"}},Confirm:true});if e!=nil{t.Fatal(e)};rows,_:=loadJobs(p);s.advance(context.Background(),p,c,rows,0);if rows[0].State!="unknown"{t.Fatal(rows[0])};s.advance(context.Background(),p,c,rows,0);if calls!=1{t.Fatal("ambiguous request replayed")}}
func TestMetaCallbackVerification(t *testing.T){
 p:=&runtimeProfile{dir:t.TempDir(),id:"default"};profiles:=&profileManager{profiles:map[string]*runtimeProfile{"default":p}};c:=defaultMeta();c.Enabled=true;c.UserID="123";c.Token="test-token";c.AppSecret="test-secret";c.VerifyToken="test-verify";if e:=saveMeta(p.dir,c);e!=nil{t.Fatal(e)}
 s:=newSocial();w:=httptest.NewRecorder();s.callback(w,httptest.NewRequest("GET","/meta/webhook/default?hub.mode=subscribe&hub.verify_token=test-verify&hub.challenge=12345",nil),profiles);if w.Code!=200||w.Body.String()!="12345"{t.Fatal("challenge",w.Code,w.Body.String())}
 body:="{\"object\":\"instagram\",\"entry\":[]}";r:=httptest.NewRequest("POST","/meta/webhook/default",strings.NewReader(body));w=httptest.NewRecorder();s.callback(w,r,profiles);if w.Code!=403{t.Fatal("unsigned callback accepted")}
 r=httptest.NewRequest("POST","/meta/webhook/default",strings.NewReader(body));r.Header.Set("X-Hub-Signature-256",webhook.Signature(c.AppSecret,body));w=httptest.NewRecorder();s.callback(w,r,profiles);if w.Code!=409{t.Fatal("unlinked callback accepted",w.Code)}
}
