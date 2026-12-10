package instagram

import (
 "context"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

// Only known compiled connection roots, not arbitrary JSONPath expressions.
func layoutRoot(operation string)string{
 switch operation{
 case profileInitialPostsProfile.Name,profilePostsProfile.Name:return "xdt_api__v1__feed__user_timeline_graphql_connection"
 case profileReelsProfile.Name:return "xdt_api__v1__clips__user__connection_v2"
 }
 return ""
}

// Infer an adapter from sanitized structural evidence, never from values.
// An unknown or redacted shape cannot authorize a new layout.
func capturedResponseLayout(op,path string,shape any)(string,bool){
 if !autopilot.RepairAllowed(op,path){return "",true}
 root:=Obj(Obj(Obj(shape)["data"])[layoutRoot(op)])
 _,edges:=root["edges"];nodes,nodesPresent:=root["nodes"]
 if !nodesPresent{return "",true}
 if edges{return "",false}
 if _,ok:=nodes.([]any);!ok{return "",false}
 page:=Obj(root["page_info"])
 if page["has_next_page"]!="boolean"{return "",false}
 return "connection_nodes_v1",true
}

// A normalizer preserves every node and the original pagination metadata.
// It never manufactures owners, media IDs, pagination tokens or permissions.
func normalizeReadLayout(raw Object,operation,path,layout string)(Object,error){
 if layout==""{return raw,nil}
 if !autopilot.LayoutAllowed(operation,path,layout){return nil,ErrDrift}
 key:=layoutRoot(operation)
 data:=Obj(raw["data"]);root:=Obj(data[key])
 if root==nil{return nil,errOwnReadShape}
 if _,exists:=root["edges"];exists{return nil,errOwnReadShape}
 nodes,ok:=root["nodes"].([]any);if !ok||len(nodes)>100{return nil,errOwnReadShape}
 page:=Obj(root["page_info"]);if _,ok:=page["has_next_page"].(bool);!ok{return nil,errOwnReadShape}
 edges:=make([]any,0,len(nodes))
 for _,n:=range nodes{if Obj(n)==nil{return nil,errOwnReadShape};edges=append(edges,Object{"node":n})}
 copyObject:=func(v Object)Object{out:=Object{};for k,x:=range v{out[k]=x};return out}
 out:=copyObject(raw);d:=copyObject(data);r:=copyObject(root)
 delete(r,"nodes");r["edges"]=edges;d[key]=r;out["data"]=d
 return out,nil
}

type readLayoutProbeKey struct{}
type readLayoutProbe struct{Operation,Path,Document,Layout string}
func withReadLayoutProbe(ctx context.Context,operation,path,document,layout string)context.Context{
 return context.WithValue(ctx,readLayoutProbeKey{},readLayoutProbe{operation,path,document,layout})
}
func probeReadLayout(ctx context.Context,operation,path,document string)string{
 v,ok:=ctx.Value(readLayoutProbeKey{}).(readLayoutProbe)
 if ok&&v.Operation==operation&&v.Path==path&&v.Document==document{return v.Layout}
 return ""
}
