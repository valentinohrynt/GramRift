package autopilot

import (
 "context"
 "database/sql"
 "path/filepath"
 "testing"
 "time"

 _ "modernc.org/sqlite"
)

func fixture(at time.Time,kind string)Observation{
 return Observation{Operation:"PolarisProfilePostsQuery",Path:"/api/graphql",Document:"123456",Kind:kind,At:at}
}
func enabled(t *testing.T,now time.Time)State{
 t.Helper()
 s:=New();c:=Defaults();c.Enabled=true
 if e:=s.Configure(0,c,now);e!=nil{t.Fatal(e)}
 return s
}
func TestPassiveThresholdAndDedup(t *testing.T){
 t0:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 s:=New();if s.Apply(t0.Add(time.Minute),[]Observation{fixture(t0,"schema_drift")})||len(s.Incidents)>0{t.Fatal("disabled side effect")}
 s=enabled(t,t0)
 rows:=[]Observation{fixture(t0,"schema_drift"),fixture(t0.Add(time.Second),"schema_drift"),fixture(t0.Add(2*time.Second),"schema_drift")}
 now:=t0.Add(time.Minute)
 if !s.Apply(now,rows)||len(s.Incidents)!=1||s.Incidents[0].Count!=2||s.Incidents[0].State!="detected"{t.Fatal(s)}
 if s.Apply(now,rows){t.Fatal("replayed observations")}
 if !s.Apply(now,[]Observation{fixture(t0.Add(3*time.Second),"schema_drift")})||s.Incidents[0].State!="waiting_evidence"{t.Fatal(s)}
 if !s.Apply(now,[]Observation{fixture(t0.Add(4*time.Second),"semantic_ok")})||s.Incidents[0].State!="resolved_no_change"{t.Fatal(s)}
}
func TestScopeAndAuthThrottle(t *testing.T){
 t0:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 for _,kind:=range []string{"auth","rate_limit"}{
  s:=enabled(t,t0)
  rows:=[]Observation{fixture(t0.Add(time.Second),"schema_drift"),fixture(t0.Add(2*time.Second),kind),fixture(t0.Add(3*time.Second),"schema_drift")}
  s.Apply(t0.Add(time.Minute),rows)
  if !s.Settings.Paused||len(s.Incidents)!=1||s.Incidents[0].Count!=1{t.Fatal(s)}
  if s.Apply(t0.Add(2*time.Minute),rows){t.Fatal("paused processed events")}
  c:=s.Settings;c.Paused=false
  now:=t0.Add(2*time.Minute)
  if kind=="rate_limit"{if e:=s.Configure(s.Revision,c,now);e==nil{t.Fatal("premature rate-limit resume")};now=s.RateBlockedUntil}
  if e:=s.Configure(s.Revision,c,now);e!=nil{t.Fatal(e)}
  if s.Apply(now,rows){t.Fatal("old observations after resume")}
  if !s.Apply(now.Add(time.Minute),[]Observation{fixture(now.Add(time.Second),"schema_drift")})||s.Incidents[0].Count!=1{t.Fatal(s)}
 }
}
func TestUnknownErrorsAndWindowDoNotPromote(t *testing.T){
 t0:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 s:=enabled(t,t0)
 s.Apply(t0.Add(time.Minute),[]Observation{fixture(t0.Add(time.Second),"schema_drift"),fixture(t0.Add(2*time.Second),"semantic_unconfirmed"),fixture(t0.Add(3*time.Second),"schema_drift")})
 if s.Incidents[0].Count!=1{t.Fatal(s)}
 now:=t0.Add(20*time.Minute)
 bad:=fixture(now.Add(-time.Second),"schema_drift");bad.Path="https://example.com"
 s.Apply(now,[]Observation{bad,fixture(t0.Add(4*time.Second),"schema_drift"),fixture(now.Add(-time.Second),"schema_drift")})
 if s.Incidents[0].Count!=1||s.Incidents[0].State!="detected"{t.Fatal(s)}
}
func TestStoreRestartAndIsolation(t *testing.T){
 path:=filepath.Join(t.TempDir(),"profile.db")
 open:=func()*sql.DB{
  db,e:=sql.Open("sqlite",path);if e!=nil{t.Fatal(e)}
  db.SetMaxOpenConns(1)
  if _,e=db.Exec(Schema);e!=nil{db.Close();t.Fatal(e)}
  return db
 }
 ctx:=context.Background();now:=time.Date(2026,12,10,0,0,0,0,time.UTC)
 db:=open();store:=Store{db}
 c:=Defaults();c.Enabled=true
 s,e:=store.Configure(ctx,"123",0,c,now);if e!=nil{t.Fatal(e)}
 if _,e=store.Configure(ctx,"123",0,c,now);e==nil{t.Fatal("stale revision accepted")}
 rows:=[]Observation{fixture(now.Add(time.Second),"schema_drift"),fixture(now.Add(2*time.Second),"schema_drift")}
 s,e=store.Observe(ctx,"123",now.Add(time.Minute),rows);if e!=nil||len(s.Incidents)!=1{t.Fatal(s,e)}
 db.Close();db=open();defer db.Close();store=Store{db}
 next,e:=store.Observe(ctx,"123",now.Add(time.Minute),rows);if e!=nil||next.Revision!=s.Revision||next.Incidents[0].Count!=2{t.Fatal(next,e)}
 other,e:=store.Read(ctx,"456");if e!=nil||other.Settings.Enabled||len(other.Incidents)!=0{t.Fatal(other,e)}
}
