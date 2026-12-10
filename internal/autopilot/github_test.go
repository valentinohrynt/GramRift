package autopilot

import(
 "context"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strings"
 "testing"
)
type proposalTransport func(*http.Request)(*http.Response,error)
func(f proposalTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestGitHubMetadataOnlyNonForceDraft(t *testing.T){
 s,_,_,now:=repairFixture(t);s.Jobs[0].State="stable";s.Jobs[0].Active=strings.Repeat("b",64);s.Settings.GithubConsent=true;s.ProposalPlan(now)
 p:=s.Proposals[0];s.ProposalClaim(p.ID,now);base:=strings.Repeat("a",40);s.ProposalBase(p.ID,base,now);p=s.Proposals[0]
 sha:=func(c string)string{return strings.Repeat(c,40)}
 payload,_:=p.Payload();head:="";created:=false;writes:=0
 client:=NewGitHubClient("fixture-token")
 response:=func(status int,body any)(*http.Response,error){b,_:=json.Marshal(body);return &http.Response{StatusCode:status,Body:io.NopCloser(strings.NewReader(string(b))),Header:make(http.Header)},nil}
 pull:=map[string]any{"number":42,"state":"open","head":map[string]any{"ref":p.Branch(),"repo":map[string]any{"full_name":ProposalRepository}},"base":map[string]string{"ref":"main"}}
 client.client.Transport=proposalTransport(func(r *http.Request)(*http.Response,error){
  if r.URL.Host!="api.github.com"||r.Header.Get("Authorization")!="Bearer fixture-token"{t.Fatal("wrong endpoint or credential")}
  path:=strings.TrimPrefix(r.URL.Path,"/repos/"+ProposalRepository)
  var body map[string]any
  if r.Method!="GET"{writes++;if r.Body!=nil{_ =json.NewDecoder(r.Body).Decode(&body)};if strings.Contains(path,"refs/heads/main"){t.Fatal("main mutation")}}
  switch r.Method+" "+path{
  case "GET /pulls":if created{return response(200,[]any{pull})};return response(200,[]any{})
  case "GET /git/ref/heads/main":return response(200,map[string]any{"object":map[string]string{"sha":base}})
  case "GET /git/ref/heads/"+p.Branch():if head==""{return response(404,map[string]any{})};return response(200,map[string]any{"object":map[string]string{"sha":head}})
  case "POST /git/refs":if body["ref"]!="refs/heads/"+p.Branch()||body["sha"]!=base{t.Fatal(body)};head=base;return response(201,map[string]any{"object":map[string]string{"sha":head}})
  case "GET /git/commits/"+base:return response(200,map[string]any{"tree":map[string]string{"sha":sha("b")}})
  case "POST /git/blobs":if body["content"]!=base64.StdEncoding.EncodeToString(payload){t.Fatal("unexpected blob")};return response(201,map[string]string{"sha":sha("c")})
  case "POST /git/trees":if body["base_tree"]!=sha("b"){t.Fatal(body)};return response(201,map[string]string{"sha":sha("d")})
  case "POST /git/commits":return response(201,map[string]string{"sha":sha("e")})
  case "PATCH /git/refs/heads/"+p.Branch():if body["force"]!=false||body["sha"]!=sha("e"){t.Fatal("unsafe ref update")};head=sha("e");return response(200,map[string]any{"object":map[string]string{"sha":head}})
  case "GET /commits/"+sha("e"):return response(200,map[string]any{"parents":[]map[string]string{{"sha":base}},"files":[]map[string]string{{"filename":p.File(),"status":"added"}}})
  case "GET /contents/"+p.File():return response(200,map[string]string{"encoding":"base64","content":base64.StdEncoding.EncodeToString(payload)})
  case "POST /pulls":if body["draft"]!=true||body["base"]!="main"||body["head"]!=p.Branch(){t.Fatal(body)};created=true;return response(201,pull)
  default:return nil,fmt.Errorf("unexpected request %s %s",r.Method,path)
  }
 })
 r:=client.Submit(context.Background(),p,func()bool{return true})
 if r.State!="review_open"||r.PR!=42||writes!=6{t.Fatal(r,writes)}
 before:=writes;r=client.Reconcile(context.Background(),p);if r.PR!=42||writes!=before{t.Fatal("reconcile wrote",r)}
 r=client.Submit(context.Background(),p,func()bool{return false});if r.State!="blocked"||writes!=before{t.Fatal("consent gate")}
}
