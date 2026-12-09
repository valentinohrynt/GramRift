package instagram

import "testing"

func TestRecorderReservesMediaEvidenceAndReportsCoverage(t *testing.T){
 c:=protocolCapture{}
 for i:=0;i<maxCaptureRows-80;i++{if c.add(captureRecord{Method:"GET",Endpoint:"/api/v1/feed/{operation}"})<0{t.Fatal("early drop")}}
 if c.add(captureRecord{Method:"GET",Endpoint:"/api/v1/feed/{operation}"})>=0{t.Fatal("reserved capacity not enforced")}
 if c.add(captureRecord{Method:"POST",Endpoint:"/api/v1/media/configure_sidecar",BodyMissing:true})<0{t.Fatal("media evidence dropped")}
 v:=summarizeCoverage(c.coverage,c.rows)
 if v.DroppedRecords!=1||v.MissingRequestBodies!=1{t.Fatal(v)}
 if !firstPartyAPI(Origin+"/api/v1/unknown/123")||firstPartyAPI("https://evil.test/api/v1/unknown"){t.Fatal("host isolation")}
}
