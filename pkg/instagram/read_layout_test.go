package instagram

import (
 "context"
 "testing"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
)
func TestDeclarativeReadLayout(t *testing.T){
 op,path:=profileInitialPostsProfile.Name,profileInitialPostsProfile.Path
 key:=layoutRoot(op)
 node:=map[string]any{"id":"123","owner":map[string]any{"id":"456"}}
 page:=map[string]any{"has_next_page":true,"end_cursor":"opaque"}
 root:=map[string]any{"nodes":[]any{node},"page_info":page}
 raw:=Object{"data":map[string]any{key:root}}
 shape:=captureShape(raw,0)
 // Object may be a named map; the capture path decodes a plain JSON map.
 shape=captureShape(map[string]any(raw),0)
 layout,ok:=capturedResponseLayout(op,path,shape)
 if !ok||layout!="connection_nodes_v1"{t.Fatal(layout,ok)}
 normalized,e:=normalizeReadLayout(raw,op,path,layout);if e!=nil{t.Fatal(e)}
 conn:=Obj(Obj(normalized["data"])[key])
 edges:=conn["edges"].([]any)
 if len(edges)!=1||Str(Obj(Obj(edges[0])["node"])["id"])!="123"||Str(Obj(conn["page_info"])["end_cursor"])!="opaque"{t.Fatal("identity or pagination changed")}
 if _,exists:=root["edges"];exists{t.Fatal("original response mutated")}
 if _,e=normalizeReadLayout(raw,"IGDirectTextSendMutation",path,layout);e==nil{t.Fatal("mutation layout accepted")}
 root["edges"]=[]any{}
 if _,e=normalizeReadLayout(raw,op,path,layout);e==nil{t.Fatal("ambiguous response accepted")}
 if _,ok=capturedResponseLayout(op,path,captureShape(map[string]any(raw),0));ok{t.Fatal("ambiguous capture accepted")}
}
func TestReadLayoutProbeBindingAndPersistence(t *testing.T){
 op,path:=profileInitialPostsProfile.Name,profileInitialPostsProfile.Path
 doc:=profileInitialPostsProfile.Document
 ctx:=withReadLayoutProbe(context.Background(),op,path,doc,"connection_nodes_v1")
 if probeReadLayout(ctx,op,path,doc)==""||probeReadLayout(ctx,op,path,"999")!=""{t.Fatal("probe mapping escaped exact candidate")}
 dir:=t.TempDir();a,e:=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 base:=a.revisionLocked(op,path)
 v:=AdaptiveDocument{Operation:op,Path:path,Document:doc,ResponseLayout:"connection_nodes_v1",At:time.Now().UTC()}
 if e=a.activate(v);e!=nil{t.Fatal(e)}
 _,_,rev,layout:=a.resolveReadContract(op,path,doc,Object{})
 if rev==base||layout!=v.ResponseLayout{t.Fatal("same document layout change was ignored")}
 a,e=OpenAdaptiveRegistry(dir,"123");if e!=nil{t.Fatal(e)}
 _,_,loaded,layout:=a.resolveReadContract(op,path,doc,Object{})
 if loaded!=rev||layout!=v.ResponseLayout{t.Fatal("layout lost on restart")}
 if e=a.Rollback(op,path);e!=nil{t.Fatal(e)}
 _,_,restored,layout:=a.resolveReadContract(op,path,doc,Object{})
 if restored!=base||layout!=""{t.Fatal("rollback did not restore original layout")}
}
func TestPaginationRepairPolicy(t *testing.T){
 if !autopilot.RepairAllowed(profilePostsProfile.Name,profilePostsProfile.Path){t.Fatal("pagination repair missing")}
 if autopilotCaptureFile("fixture","123",profilePostsProfile.Name,profilePostsProfile.Path)==autopilotCaptureFile("fixture","123",profileInitialPostsProfile.Name,profileInitialPostsProfile.Path){t.Fatal("capture overwrite")}
}
