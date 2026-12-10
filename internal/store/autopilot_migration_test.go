package store

import (
 "context"
 "path/filepath"
 "testing"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

func TestAutopilotAdditiveMigrationAndSnapshot(t *testing.T){
 ctx:=context.Background()
 path:=filepath.Join(t.TempDir(),"gateway.db")
 db,e:=Open(path);if e!=nil{t.Fatal(e)}
 if e=db.Save(ctx,"1",1,1,"id","message.received",map[string]any{"text":"synthetic"},"https://example.test");e!=nil{db.DB.Close();t.Fatal(e)}
 // Simulate the pre-Autopilot database schema without changing user tables.
 for _,name:=range []string{"autopilot_state","autopilot_global_budget","autopilot_doctor_usage"}{
  if _,e=db.DB.Exec("DROP TABLE "+name);e!=nil{db.DB.Close();t.Fatal(e)}
 }
 if e=db.DB.Close();e!=nil{t.Fatal(e)}
 db,e=Open(path);if e!=nil{t.Fatal(e)};defer db.DB.Close()
 v,e:=db.Summary(ctx,"1",7);if e!=nil||v.Received!=1{t.Fatal(v,e)}
 ap:=autopilot.Store{DB:db.DB};cfg:=autopilot.Defaults();cfg.Enabled=true
 now:=time.Now().UTC()
 s,e:=ap.Configure(ctx,"1",0,cfg,now);if e!=nil{t.Fatal(e)}
 if ok,e:=ap.ReserveGlobal(ctx,"probe",now);e!=nil||!ok{t.Fatal(ok,e)}
 if ok,e:=ap.ReserveDoctor(ctx,1,now);e!=nil||!ok{t.Fatal(ok,e)}
 backup,e:=db.Snapshot(ctx,t.TempDir());if e!=nil{t.Fatal(e)}
 copy,e:=Open(backup);if e!=nil{t.Fatal(e)};defer copy.DB.Close()
 v,e=copy.Summary(ctx,"1",7);if e!=nil||v.Received!=1{t.Fatal(v,e)}
 restored:=autopilot.Store{DB:copy.DB}
 got,e:=restored.Read(ctx,"1");if e!=nil||got.Revision!=s.Revision||!got.Settings.Enabled{t.Fatal(got,e)}
 if ok,e:=restored.ReserveGlobal(ctx,"probe",now.Add(time.Minute));e!=nil||ok{t.Fatal("probe budget lost",ok,e)}
 if ok,e:=restored.ReserveDoctor(ctx,1,now.Add(time.Minute));e!=nil||ok{t.Fatal("Doctor budget lost",ok,e)}
}
