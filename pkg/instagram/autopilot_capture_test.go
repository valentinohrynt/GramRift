package instagram

import(
 "net/url"
 "testing"
 "time"
)
func TestAutopilotBrowserRequestGuard(t *testing.T){
 op,path:=profileInitialPostsProfile.Name,profileInitialPostsProfile.Path
 nav:=autopilotNavigation("fixture",op,path)
 form:=url.Values{"fb_api_req_friendly_name":{op},"doc_id":{"123456789012345"},"variables":{`{"username":"fixture","data":{"count":12}}`}}
 if !allowedAutopilotBrowserRequest("GET",nav,"Document","",nav,"fixture","123")||!allowedAutopilotBrowserRequest("POST",Origin+path,"XHR",form.Encode(),nav,"fixture","123"){t.Fatal("valid own read denied")}
 for _,v:=range []struct{method,path,resource,body string}{
  {"GET","https://evil.example/","Document",""},
  {"GET",Origin+"/accounts/login/","Document",""},
  {"POST",Origin+"/api/v1/media/123/delete/","XHR",form.Encode()},
  {"POST",Origin+path,"XHR",`fb_api_req_friendly_name=IGDirectTextSendMutation&doc_id=123456789012345&variables=%7B%7D`},
  {"POST",Origin+path,"XHR",url.Values{"fb_api_req_friendly_name":{op},"doc_id":{"123456789012345"},"variables":{`{"username":"other"}`}}.Encode()},
  {"POST",Origin+path,"XHR",url.Values{"fb_api_req_friendly_name":{op},"doc_id":{"123456789012345"},"variables":{`{"username":"fixture","input":{"action":"delete"}}`}}.Encode()},
 }{if allowedAutopilotBrowserRequest(v.method,v.path,v.resource,v.body,nav,"fixture","123"){t.Fatal("unsafe request accepted",v.path)}}
}
func TestAutopilotEvidenceStrictness(t *testing.T){
 op,path:=profileInitialPostsProfile.Name,profileInitialPostsProfile.Path
 now:=time.Now().UTC()
 r:=captureRecord{Operation:op,Endpoint:path,Document:"123456789012345",Method:"POST",HTTPStatus:200,Shape:map[string]any{"username":"string"},ResponseShape:map[string]any{"data":"object"}}
 v:=WebCaptureReport{Schema:webCaptureSchema,Flow:"feed",At:now,Complete:true,Records:[]captureRecord{r}}
 if _,ok:=v.AutopilotCandidate(op,path,now);!ok{t.Fatal("complete evidence rejected")}
 v.Records=append(v.Records,r);v.Records[1].ReadFlags=map[string]bool{"__relay_internal__pv__PolarisFixtureEnabledrelayprovider":true}
 if _,ok:=v.AutopilotCandidate(op,path,now);ok{t.Fatal("conflicting flags accepted")}
 v.Records=[]captureRecord{r};v.Records[0].BodyMissing=true
 if _,ok:=v.AutopilotCandidate(op,path,now);ok{t.Fatal("missing body accepted")}
 v.Records=[]captureRecord{r};v.At=now.Add(-25*time.Hour)
 if _,ok:=v.AutopilotCandidate(op,path,now);ok{t.Fatal("stale capture accepted")}
}
func TestAutopilotPromotionExactCAS(t *testing.T){
 c,e:=NewClient(Session{AccountID:"123",Cookies:map[string]string{"sessionid":"fixture","csrftoken":"fixture","ds_user_id":"123"}},DefaultProfile);if e!=nil{t.Fatal(e)}
 if e=c.EnableAdaptiveRegistry(t.TempDir());e!=nil{t.Fatal(e)}
 op,path:=profileInitialPostsProfile.Name,profileInitialPostsProfile.Path
 base:=c.AutopilotRevision(op,path);now:=time.Now().UTC()
 proof:=&AutopilotProof{registry:c.adaptive,client:c,account:"123",base:base,document:AdaptiveDocument{Operation:op,Path:path,Document:"123456789012345",At:now},checked:now}
 rev,e:=c.PromoteAutopilotProof(proof);if e!=nil||rev==base||!c.AutopilotActive(op,path,proof.document.Document,nil){t.Fatal(rev,e)}
 if _,e=c.PromoteAutopilotProof(proof);e==nil{t.Fatal("stale proof accepted")}
 if e=c.RollbackAutopilotRevision(op,path,base);e==nil{t.Fatal("stale rollback accepted")}
 if e=c.RollbackAutopilotRevision(op,path,rev);e!=nil||c.AutopilotRevision(op,path)!=base{t.Fatal("rollback failed",e)}
}
