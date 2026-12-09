package main
import("testing";"os";"path/filepath";"strings")
func TestIncidentLifecycle(t *testing.T){
 o,e:=openOperations(t.TempDir());if e!=nil{t.Fatal(e)}
 o.observeAlert("default","PROTOCOL_INCOMPATIBLE",map[string]any{"transport":"DGW","reason":"private payload","cookie":"secret"})
 o.observeAlert("default","PROTOCOL_INCOMPATIBLE",nil)
 if len(o.incidentHistory())!=1{t.Fatal("duplicate alert")}
 o.reconcileAlert("default","CONNECTED")
 history:=o.incidentHistory();if len(history)!=1||history[0].ResolvedAt==nil||len(o.alerts)!=0{t.Fatal("stale incident")}
 b,e:=os.ReadFile(filepath.Join(o.dir,"connection-alerts.json"));if e!=nil||strings.Contains(string(b),"private payload")||strings.Contains(string(b),"secret"){t.Fatal("unsafe history")}
 o.observeAlert("default","VALIDATION_FAILED",nil);o.reconcileAlert("default","CONNECTED")
 if len(o.alerts)!=1{t.Fatal("validation failure cleared without validation")}
 o.clearAlert("default");if len(o.alerts)!=0{t.Fatal("not cleared")}
 restored,e:=openOperations(o.dir);if e!=nil||len(restored.incidentHistory())!=2{t.Fatal("history not restored")}
}
