package main

import (
 "net/http"
 "encoding/json"
 "strings"
 "net/http/httptest"
 "testing"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
func TestAutopilotManifestMatchesCaptureFlows(t *testing.T){
 expected:=instagram.WebCaptureFlows()
 rows:=autopilot.Manifest()
 if len(rows)!=len(expected){t.Fatal("flow coverage changed")}
 seen:=map[string]bool{}
 for _,row:=range rows{if seen[row.Flow]||row.Status=="supported_verified"||row.Risk==""||row.Remediation==""||row.Observation==""||row.Validator==""||row.Fixture==""{t.Fatal(row)};seen[row.Flow]=true}
 for _,flow:=range expected{if !seen[flow]{t.Fatal("missing",flow)}}
}
func TestAutopilotNotAccessibleToRestrictedCredentials(t *testing.T){
 for _,path:=range []string{"/app/autopilot","/app/autopilot/settings","/app/autopilot/incidents","/app/autopilot/incidents/fixture","/app/autopilot/audit","/app/autopilot/pause","/app/autopilot/resume","/app/autopilot/run","/app/autopilot/jobs/fixture/cancel","/app/autopilot/jobs/fixture/rollback","/app/autopilot/operations","/app/autopilot/readiness","/app/autopilot/review","/app/autopilot/fixtures","/app/autopilot/fixtures/fixture/transition"}{
  for _,method:=range []string{http.MethodGet,http.MethodPut,http.MethodPost}{
   r:=httptest.NewRequest(method,path,nil)
   for _,scope:=range []string{"send","read","comment","social"}{if keyAllowed(appKey{Scope:scope},r){t.Fatal("API key unexpectedly authorized",scope,path,method)}}
   for _,role:=range []string{"viewer","operator"}{if operatorAllowed(operatorAccount{Role:role},r){t.Fatal("operator unexpectedly authorized",role,path,method)}}
  }
 }
}

func TestAutopilotPaginationBounds(t *testing.T){
 for _,tc:=range []struct{query string;ok bool;a,b int}{
  {"",true,0,25},{"?offset=10&limit=5",true,10,15},{"?offset=40&limit=5",true,30,30},
  {"?limit=51",false,0,0},{"?offset=-1",false,0,0},{"?limit=0",false,0,0},
 }{a,b,ok:=autopilotPage(httptest.NewRequest(http.MethodGet,"/app/autopilot/incidents"+tc.query,nil),30);if ok!=tc.ok||a!=tc.a||b!=tc.b{t.Fatal(tc,a,b,ok)}}
}

func TestOperationInventoryCoversDocumentedProtocolRoutes(t *testing.T){
 b,e:=web.ReadFile("openapi.json");if e!=nil{t.Fatal(e)}
 var doc struct{Paths map[string]map[string]json.RawMessage `json:"paths"`}
 if e=json.Unmarshal(b,&doc);e!=nil{t.Fatal(e)}
 routes:=map[string]bool{};for _,o:=range autopilot.Operations(){routes[o.Route]=true}
 for path,methods:=range doc.Paths{
  if !(strings.HasPrefix(path,"/chat")||strings.HasPrefix(path,"/send/")||strings.HasPrefix(path,"/social/")||strings.HasPrefix(path,"/user/")||strings.HasPrefix(path,"/media/")||strings.HasPrefix(path,"/messages/")||strings.HasPrefix(path,"/meta/webhook/")){continue}
  for method:=range methods{switch method{case "get","post","put","patch","delete":if !routes[strings.ToUpper(method)+" "+path]{t.Error("unclassified protocol route",method,path)}}}
 }
}
