package autopilot
import("encoding/json";"strings";"testing";"time")
func TestPrepareRegistryUpdate(t *testing.T){
 p:=Proposal{ID:strings.Repeat("a",64),Validator:ValidatorVersion,PayloadVersion:4,Candidate:Candidate{Operation:"PolarisProfilePostsQuery",Path:"/api/graphql",Document:"30256722173933552",CapturedAt:time.Now()}}
 b,e:=p.Payload();if e!=nil{t.Fatal(e)}
 out,e:=PrepareRegistryUpdate(embeddedRegistry,b);if e!=nil{t.Fatal(e)}
 v,e:=ParseSharedRegistry(out);if e!=nil||!v.Contracts[0].Published||v.Contracts[0].Document!=p.Candidate.Document{t.Fatal(v,e)}
 p.Candidate.ResponseLayout="connection_nodes_v1";b,_=p.Payload();if _,e=PrepareRegistryUpdate(embeddedRegistry,b);e==nil{t.Fatal("layout change must be reviewed in source")}
 p.Candidate.ResponseLayout="";p.Candidate.Flags=map[string]bool{"unsafe":true};b,_=p.Payload();if _,e=PrepareRegistryUpdate(embeddedRegistry,b);e==nil{t.Fatal("unknown flag accepted")}
 var arbitrary map[string]any;_ =json.Unmarshal(b,&arbitrary);arbitrary["token"]="invalid";b,_=json.Marshal(arbitrary);if _,e=PrepareRegistryUpdate(embeddedRegistry,b);e==nil{t.Fatal("unexpected field accepted")}
}
