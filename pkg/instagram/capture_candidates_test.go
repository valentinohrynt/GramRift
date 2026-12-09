package instagram

import (
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestRetainedCandidatesSurviveNewCaptureAndArchiveRotation(t *testing.T){
 dir:=t.TempDir();account:="123"
 op,path,doc:=postActionReadProfile.Name,postActionReadProfile.Path,"30469030499366397"
 v:=WebCaptureReport{Schema:webCaptureSchema,ID:"1796831260723",Flow:"feed-delete",At:time.Now(),Complete:true,Records:[]captureRecord{{Operation:op,Endpoint:path,Document:doc,HTTPStatus:200}}}
 archive:=filepath.Join(dir,"capture-history-"+account+"-"+v.ID+".json")
 b,_:=json.Marshal(v);if e:=os.WriteFile(archive,b,0600);e!=nil{t.Fatal(e)}
 if !HasRetainedReadCandidate(dir,account,op,path,doc){t.Fatal("archive candidate missing")}
 if e:=persistReadCandidates(dir,account);e!=nil{t.Fatal(e)}
 if e:=os.Remove(archive);e!=nil{t.Fatal(e)}
 fresh:=WebCaptureReport{Schema:webCaptureSchema,Flow:"feed",Complete:true}
 b,_=json.Marshal(fresh);if e:=os.WriteFile(webCaptureFile(dir,account),b,0600);e!=nil{t.Fatal(e)}
 rows:=RetainedReadCandidates(dir,account)
 if len(rows)!=1||rows[0]["doc_id"]!=doc||!HasRetainedReadCandidate(dir,account,op,path,doc){t.Fatal(rows)}
 if HasRetainedReadCandidate(dir,"456",op,path,doc)||HasRetainedReadCandidate(dir,account,op,path,"12345678901234567"){t.Fatal("unobserved or cross-account evidence accepted")}
}
func TestNormalizeValidationPost(t *testing.T){
 for _,tc:=range []struct{in,want string}{{"123","123"},{"123_456","123"},{"https://www.instagram.com/p/B/","1"},{"https://www.instagram.com/reel/B/?igsh=fixture","1"}}{
  got,e:=normalizeValidationPost(tc.in,"456");if e!=nil||got!=tc.want{t.Fatal(tc.in,got,e)}
 }
 for _,bad:=range []string{"123_999","https://evil.test/p/B/","https://www.instagram.com/stories/fixture/123/"}{
  if _,e:=normalizeValidationPost(bad,"456");e==nil{t.Fatal("invalid reference accepted",bad)}
 }
}

func TestOpaqueValidationPostReference(t *testing.T){
 token:="Dabcdefghijklmnopqrstuvwxyz0123456789"
 target,e:=parseValidationPost("https://www.instagram.com/p/"+token+"/","456")
 if e!=nil||target.ID!=""||target.Code!=token||target.Path!="p"{t.Fatal(target,e)}
 if _,e=SocialMediaID("https://www.instagram.com/p/"+token+"/");e==nil{t.Fatal("opaque token accepted by numeric-only API")}
 raw:=Object{"data":Object{"xdt_api__v1__media__shortcode__web_info":Object{"items":[]any{Object{"pk":"123","id":"123_456","code":token,"user":Object{"pk":"456"}}}}}}
 if e=verifyValidationPost(raw,target,"456");e!=nil{t.Fatal(e)}
 if e=verifyValidationPost(raw,target,"999");e==nil{t.Fatal("wrong owner accepted")}
 target.Code+="a";if e=verifyValidationPost(raw,target,"456");e==nil{t.Fatal("wrong token accepted")}
 for _,bad:=range []string{"https://example.org/p/"+token+"/","https://www.instagram.com/share/p/"+token+"/","https://www.instagram.com/p/"+token+"%2Fbad/"}{if _,e=parseValidationPost(bad,"456");e==nil{t.Fatal("unexpected reference accepted")}}
}
