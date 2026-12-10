package instagram

import "testing"

func TestOwnedDeleteRequiresExactEvidenceAndOwner(t *testing.T){
 path,format:=captureDeleteTemplate(Origin+"/api/v1/web/create/123_456/delete/")
 if path!=ownedDeleteTemplate||format!="numeric_with_owner"{t.Fatal(path,format)}
 r:=WebCaptureReport{Complete:true,Flow:"carousel-delete",Records:[]captureRecord{{Method:"POST",HTTPStatus:200,DeletePath:path,DeleteHost:"www.instagram.com",DeletePathEnding:"slash",MediaIDFormat:format,ResponseShape:Object{"payload":Object{}}}}}
 if deleteEvidence(r,"carousel")!=format||deleteEvidence(r,"reel")!=""{t.Fatal("flow isolation")}
 m:=MediaIdentity{PK:"123",ID:"123_456",Owner:"456",Kind:"carousel",Code:"B"}
 p,e:=ownedDeletePath(m,"456","carousel",format);if e!=nil||p!="/api/v1/web/create/123_456/delete/"{t.Fatal(p,e)}
 if _,e=ownedDeletePath(m,"999","carousel",format);e==nil{t.Fatal("wrong owner")}
 if _,e=ownedDeletePath(m,"456","feed",format);e==nil{t.Fatal("wrong media type")}
 if _,e=ownedDeletePath(m,"456","carousel","opaque");e==nil{t.Fatal("opaque replay")}
 r.Records[0].DeleteHost="i.instagram.com";if deleteEvidence(r,"carousel")!=""{t.Fatal("wrong host accepted")};r.Records[0].DeleteHost="www.instagram.com"
 r.Records[0].DeletePath="";if deleteEvidence(r,"carousel")!=""{t.Fatal("redacted evidence accepted")}
}
