package autopilot

import (
 "context"
 "database/sql"
 "path/filepath"
 "strings"
 "testing"
 "time"

 _ "modernc.org/sqlite"
)
func fixtureAuthorization()FixtureAuthorization{
 return FixtureAuthorization{Operation:"dm.text",FixtureDigest:strings.Repeat("a",64),Commit:strings.Repeat("b",40),Preconditions:strings.Repeat("c",64),CleanupPlan:strings.Repeat("d",64)}
}
func TestOperationManifestPolicies(t *testing.T){
 seen:=map[string]bool{}
 flows:=map[string]bool{};for _,f:=range Manifest(){flows[f.Flow]=true}
 for _,o:=range Operations(){
  if seen[o.ID]||!flows[o.Flow]||o.Route==""||o.Fixture==""||o.Validator==""{t.Fatal(o)}
  seen[o.ID]=true
  if o.Status=="supported_verified"{t.Fatal("unverified operation certified",o)}
  if o.Risk=="write"&&(o.Policy!="manual_fixture_only"||o.Status!="pending_fixture"){t.Fatal("unsafe mutation policy",o)}
  if o.Policy=="bounded_read_repair"&&o.Risk!="read"{t.Fatal(o)}
 }
 if len(seen)<80{t.Fatal("incomplete operation inventory")}
}
func TestFixtureLifecycleAndUnknownNoReplay(t *testing.T){
 s:=New();now:=time.Now().UTC();a:=fixtureAuthorization()
 f,e:=s.AuthorizeFixture(a,now);if e!=nil{t.Fatal(e)}
 if _,e=s.AuthorizeFixture(a,now);e==nil{t.Fatal("duplicate fixture accepted")}
 a.Operation="notes.create"
 if _,e=s.AuthorizeFixture(a,now);e==nil{t.Fatal("fixture reused for different write")}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"result",Outcome:"acknowledged",Digest:strings.Repeat("e",64)},now);e==nil{t.Fatal("result without start")}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"start"},now);e!=nil{t.Fatal(e)}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"start"},now);e==nil{t.Fatal("duplicate start")}
 if !s.RecoverFixtures(now.Add(time.Hour))||s.Fixtures[0].State!="reconcile_only"{t.Fatal("interruption not recorded")}
 later:=now.Add(time.Hour+time.Minute)
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"start"},later);e==nil{t.Fatal("unknown mutation replay authorized")}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"cleanup",Digest:strings.Repeat("f",64)},later);e==nil{t.Fatal("cleanup without readback")}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"readback",Digest:strings.Repeat("e",64)},later);e!=nil{t.Fatal(e)}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"cleanup",Digest:strings.Repeat("f",64)},later);e!=nil{t.Fatal(e)}
 if s.Fixtures[0].State!="operator_reported"||!s.ValidFixtures(){t.Fatal(s.Fixtures)}
 if _,e=s.AdvanceFixture(f.ID,FixtureTransition{Action:"start"},later);e==nil{t.Fatal("completed fixture replay")}
}
func TestFixturePersistenceAndAccountIsolation(t *testing.T){
 db,e:=sql.Open("sqlite",filepath.Join(t.TempDir(),"fixture.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 if _,e=db.Exec(Schema);e!=nil{t.Fatal(e)}
 store:=Store{DB:db};ctx:=context.Background();now:=time.Now().UTC();a:=fixtureAuthorization()
 s,e:=store.Update(ctx,"123",0,func(v *State)(bool,error){_,e:=v.AuthorizeFixture(a,now);return e==nil,e})
 if e!=nil||len(s.Fixtures)!=1{t.Fatal(s,e)}
 restored,e:=store.Read(ctx,"123");if e!=nil||len(restored.Fixtures)!=1||restored.Fixtures[0].ID!=s.Fixtures[0].ID{t.Fatal(restored,e)}
 other,e:=store.Read(ctx,"456");if e!=nil||len(other.Fixtures)!=0{t.Fatal(other,e)}
 a.Operation="feed.own-initial";a.FixtureDigest=strings.Repeat("e",64)
 if _,e=s.AuthorizeFixture(a,now);e==nil{t.Fatal("read misclassified as mutation fixture")}
}
