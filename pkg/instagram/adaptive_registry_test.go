package instagram

import (
 "encoding/json"
 "errors"
 "strings"
 "testing"
 "time"
)

func TestAdaptiveReadRegistryPersistenceAndRollback(t *testing.T){
 dir:=t.TempDir();a,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 op,path:=postReadProfile.Name,"/api/graphql"
 one,two:="11111111111111111","22222222222222222"
 for _,id:=range []string{one,two}{if e=a.activate(AdaptiveDocument{Operation:op,Path:path,Document:id,At:time.Now()});e!=nil{t.Fatal(e)}}
 if got:=a.resolve(op,path,postReadProfile.Document);got!=two{t.Fatal(got)}
 a.rollbackOnDrift(op,path,two,ErrRate);if got:=a.resolve(op,path,postReadProfile.Document);got!=two{t.Fatal("rate limit rolled back")}
 a.rollbackOnDrift(op,path,two,&socialProtocolError{"GRAPHQL_REQUIRED_VARIABLE_CHANGED"})
 if got:=a.resolve(op,path,postReadProfile.Document);got!=one{t.Fatal("prior validated document not restored",got)}
 b,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 if got:=b.resolve(op,path,postReadProfile.Document);got!=one{t.Fatal("rollback not persisted",got)}
 other,e:=OpenAdaptiveRegistry(dir,"456");if e!=nil{t.Fatal(e)}
 if got:=other.resolve(op,path,postReadProfile.Document);got!=postReadProfile.Document{t.Fatal("account scope leaked")}
 if e=b.Rollback(op,path);e!=nil{t.Fatal(e)}
 if got:=b.resolve(op,path,postReadProfile.Document);got!=postReadProfile.Document{t.Fatal("baseline not restored")}
 if adaptiveAllowed(storyReplyProfile.Name,"/api/graphql")||adaptiveAllowed(op,"/graphql/query"){t.Fatal("unsafe update allowed")}
}
func TestCaptureCandidateEvidenceAndPrivacy(t *testing.T){
 op,path:=postReadProfile.Name,"/api/graphql";doc:="11111111111111111"
 report:=WebCaptureReport{Complete:true,Records:[]captureRecord{{Operation:op,Endpoint:path,Document:doc,Method:"POST",HTTPStatus:200,Shape:map[string]any{"caption":"PRIVATE_VALUE","private_account":"PRIVATE_NAME"}}}}
 if report.UniqueDocument(op,path)!=doc||!report.ContainsDocument(op,path,doc){t.Fatal("candidate missing")}
 report.Records=append(report.Records,captureRecord{Operation:op,Endpoint:path,Document:"22222222222222222",Method:"POST",HTTPStatus:200})
 if report.UniqueDocument(op,path)!=""{t.Fatal("ambiguous auto candidate")}
 evidence,_:=json.Marshal(report.DoctorEvidence());if strings.Contains(string(evidence),"PRIVATE_VALUE")||strings.Contains(string(evidence),"PRIVATE_NAME")||strings.Contains(string(evidence),"private_account"){t.Fatal("private evidence escaped")}
 report.Complete=false;if report.ContainsDocument(op,path,doc){t.Fatal("partial report activated")}
}
func TestExtendedCaptureEndpoints(t *testing.T){
 cases:=map[string]string{
 "https://i.instagram.com/rupload_igphoto/fb_uploader_123?secret=abc":"i.instagram.com/rupload_igphoto/{upload}",
 "https://www.instagram.com/api/v1/media/123456/like/":"/api/v1/media/{resource}/like",
 "https://www.instagram.com/api/v1/media/configure_sidecar/":"/api/v1/media/configure_sidecar",
 "https://www.instagram.com/api/v1/collections/private-name/edit/":"/api/v1/collections/{resource}/edit",
 "https://www.instagram.com/accounts/login/":"",
 "https://example.com/api/graphql":"",
 }
 for raw,want:=range cases{if got:=captureEndpoint(raw,false);got!=want{t.Fatal(raw,got,want)}}
 if captureEndpoint("wss://gateway.instagram.com/ws/lightspeed?secret=abc",true)!="gateway.instagram.com/ws/lightspeed"{t.Fatal("native stream missing")}
 if !ValidCaptureFlow("carousel")||!ValidCaptureFlow("calls")||ValidCaptureFlow("unknown"){t.Fatal("flow validation")}
}
func TestAdaptiveHealthClassifiesFailures(t *testing.T){
 a,e:=OpenAdaptiveRegistry(t.TempDir(),"123");if e!=nil{t.Fatal(e)}
 op:=postReadProfile.Name
 a.observe(op,"/api/graphql",postReadProfile.Document,ErrRate)
 v:=a.Snapshot()["health"].([]ProtocolHealth);if len(v)!=1||v[0].State!="rate_limited"{t.Fatal(v)}
 a.observe(op,"/api/graphql",postReadProfile.Document,errors.New("private error content"))
 raw,_:=json.Marshal(a.Snapshot());if strings.Contains(string(raw),"private error content"){t.Fatal("raw error leaked")}
}

func TestAlternativePostContractRequiresActivation(t *testing.T){
 dir:=t.TempDir();a,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 op,path:=postActionReadProfile.Name,postActionReadProfile.Path
 if !adaptiveAllowed(op,path)||a.activeDocument(op,path)!=""{t.Fatal("alternative must start inactive")}
 doc:="30469030499366397"
 report:=WebCaptureReport{Complete:true,Records:[]captureRecord{{Operation:op,Endpoint:path,Document:doc,Method:"POST",HTTPStatus:200}}}
 if report.UniqueDocument(op,path)!=doc{t.Fatal("alternative candidate missing")}
 if e=a.activate(AdaptiveDocument{Operation:op,Path:path,Document:doc,At:time.Now()});e!=nil{t.Fatal(e)}
 if a.activeDocument(op,path)!=doc{t.Fatal("activation missing")}
 if e=a.Rollback(op,path);e!=nil{t.Fatal(e)}
 b,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 if b.activeDocument(op,path)!=""{t.Fatal("alternative not disabled")}
 if b.activeDocument(postReadProfile.Name,path)!=""{t.Fatal("primary changed unexpectedly")}
 if len(postReadVariables(op,"abc"))!=1{t.Fatal("unobserved variables injected")}
}

func TestAdaptiveReadCatalogAndCandidateEligibility(t *testing.T){
 for _,p:=range []socialReadProfile{postReadProfile,postActionReadProfile,modernStoryReadProfile,noteTrayProfile,savedCollectionsProfile,stickerTrayProfile}{if !adaptiveAllowed(p.Name,p.Path){t.Fatal(p.Name)}}
 if !adaptiveAllowed("PolarisDirectInboxQuery","/api/graphql")||adaptiveAllowed(noteDeleteProfile.Name,noteDeleteProfile.Path)||adaptiveAllowed(storeStickerProfile.Name,storeStickerProfile.Path){t.Fatal("unsafe catalog")}
 doc:="12345678901234567"
 report:=WebCaptureReport{Complete:true,Records:[]captureRecord{{Operation:noteTrayProfile.Name,Endpoint:noteTrayProfile.Path,Document:doc,HTTPStatus:200},{Operation:noteDeleteProfile.Name,Endpoint:noteDeleteProfile.Path,Document:doc,HTTPStatus:200}}}
 rows:=report.ReadCandidates();if len(rows)!=1||rows[0]["operation"]!=noteTrayProfile.Name{t.Fatal(rows)}
 report.Records=append(report.Records,captureRecord{Operation:noteTrayProfile.Name,Endpoint:noteTrayProfile.Path,Document:"22345678901234567",HTTPStatus:200})
 rows=report.ReadCandidates();if len(rows)!=2||rows[0]["ambiguous"]!=true{t.Fatal(rows)}
 report.Complete=false;if len(report.ReadCandidates())!=0{t.Fatal("partial report eligible")}
}

func TestAutopilotObservationsOnlyAllowlistedReadContracts(t *testing.T){
 a,e:=OpenAdaptiveRegistry(t.TempDir(),"123");if e!=nil{t.Fatal(e)}
 op,path,doc:=profileInitialPostsProfile.Name,profileInitialPostsProfile.Path,profileInitialPostsProfile.Document
 a.observe(storyReplyProfile.Name,storyReplyProfile.Path,doc,&socialProtocolError{"GRAPHQL_REQUIRED_VARIABLE_CHANGED"})
 if len(a.autopilotObservations)!=0{t.Fatal("write observation accepted")}
 a.observe(op,path,doc,&socialProtocolError{"GRAPHQL_REQUIRED_VARIABLE_CHANGED"})
 a.observeSemantic(op,path,ErrRecipient)
 a.observe(op,path,doc,ErrRate)
 if len(a.autopilotObservations)!=3{t.Fatal(a.autopilotObservations)}
 for i,want:=range []string{"schema_drift","semantic_unconfirmed","rate_limit"}{if a.autopilotObservations[i].Kind!=want{t.Fatal(a.autopilotObservations)}}
 a.observe(op,path,doc,errors.New("private error string"))
 b,_:=json.Marshal(a.autopilotObservations);if strings.Contains(string(b),"private error string"){t.Fatal("raw error leaked")}
 for i:=0;i<300;i++{a.observe(op,path,doc,ErrDrift)}
 if len(a.autopilotObservations)!=128{t.Fatal("unbounded observations")}
}
