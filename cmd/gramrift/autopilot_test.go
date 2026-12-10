package main

import (
 "net/http"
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
 for _,row:=range rows{if seen[row.Flow]||row.Status=="supported_verified"||row.Risk==""||row.Remediation==""{t.Fatal(row)};seen[row.Flow]=true}
 for _,flow:=range expected{if !seen[flow]{t.Fatal("missing",flow)}}
}
func TestAutopilotNotAccessibleToRestrictedCredentials(t *testing.T){
 for _,path:=range []string{"/app/autopilot","/app/autopilot/settings"}{
  for _,method:=range []string{http.MethodGet,http.MethodPut}{
   r:=httptest.NewRequest(method,path,nil)
   for _,scope:=range []string{"send","read","comment","social"}{if keyAllowed(appKey{Scope:scope},r){t.Fatal("API key unexpectedly authorized",scope,path,method)}}
   for _,role:=range []string{"viewer","operator"}{if operatorAllowed(operatorAccount{Role:role},r){t.Fatal("operator unexpectedly authorized",role,path,method)}}
  }
 }
}
