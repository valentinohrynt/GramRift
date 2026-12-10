package autopilot
import("encoding/json";"strings";"testing";"time")
func TestSharedRegistryRequiresReviewedSupportedEntry(t *testing.T){
 v,e:=ParseSharedRegistry(embeddedRegistry);if e!=nil{t.Fatal(e)}
 now:=time.Now().UTC();s:=SharedSnapshot{Commit:strings.Repeat("a",40),FetchedAt:now,Registry:v}
 op,path:="PolarisProfilePostsQuery","/api/graphql"
 if _,ok:=s.Candidate(op,path,now);ok{t.Fatal("unpublished baseline treated as update")}
 v.Contracts[0].Published=true;v.Contracts[0].Document="30256722173933552";s.Registry=v
 c,ok:=s.Candidate(op,path,now);if !ok||c.Document!="30256722173933552"||c.SharedCommit!=s.Commit{t.Fatal(c,ok)}
 if _,ok:=s.Candidate(op,path,now.Add(25*time.Hour));ok{t.Fatal("expired evidence")}
 v.Contracts[0].Operation="SendMessageMutation";b,_:=json.Marshal(v);if _,e:=ParseSharedRegistry(b);e==nil{t.Fatal("mutation accepted")}
 v.Contracts[0].Operation=op;v.Contracts[0].Flags=map[string]bool{"arbitrary":true};b,_=json.Marshal(v);if _,e:=ParseSharedRegistry(b);e==nil{t.Fatal("unknown variable accepted")}
}
