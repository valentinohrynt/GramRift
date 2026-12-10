package instagram

import (
 "context"
 "errors"
 "strings"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

// Historical read-only reference (2026-06-21): parser-PC
// docs/INSTAGRAM-API-RESEARCH.md and InstagramCometGraphql.ts.
// The document and response connection are documented; the variable
// template is provisional and must pass live semantic validation.
var profileReelsProfile=socialReadProfile{autopilot.BaselineDocument("PolarisProfileReelsTabContentQuery","/graphql/query"),"PolarisProfileReelsTabContentQuery","/graphql/query"}
func profileReelsVariables(username,cursor string)Object{
 var after any;if cursor!=""{after=cursor}
 return Object{"username":username,"after":after,"first":12,"data":Object{"count":12}}
}
func(c *Client) profileReels(ctx context.Context,target,cursor string)(Object,error){
 account:=c.Session().AccountID;if !ValidThreadID(account)||len(cursor)>2048{return nil,ErrDrift}
 if strings.HasPrefix(cursor,"grid:"){return c.profileReelsGrid(ctx,target,strings.TrimPrefix(cursor,"grid:"))}
 var name,owner string;var e error
 if ValidThreadID(target){owner=target;name,e=c.profileUsername(ctx,owner)}else{name,e=SocialUsername(target)}
 if e!=nil{return nil,e}
 p:=profileReelsProfile
 if c.adaptive!=nil&&c.adaptive.activeDocument(p.Name,"/api/graphql")!=""{p.Path="/api/graphql";p.Document=c.adaptive.activeDocument(p.Name,p.Path)}
 trace:=&adaptiveReadTrace{};readCtx:=context.WithValue(ctx,adaptiveReadTraceKey{},trace)
 raw,e:=c.socialQuery(readCtx,p,profileReelsVariables(name,cursor),Origin+"/"+name+"/reels/")
 if c.Session().AccountID!=account{return nil,ErrAuth}
 if e==nil{
  out,decodeErr:=decodeProfileReels(raw,name,owner,cursor);c.observeReadDecode(p.Name,p.Path,decodeErr);if owner==account{if decodeErr!=nil{c.recordOwnAutopilotRead(trace,decodeErr)}else if len(out["items"].([]any))>0&&checkAutopilotPage(raw,out,"xdt_api__v1__clips__user__connection_v2")==nil{c.recordOwnAutopilotRead(trace,nil)}}
  if decodeErr==nil{c.rememberMedia(out,account);out["notice"]="Loaded · dedicated profile Reels";return out,nil};e=decodeErr
 }
 // No fallback for authorization, throttling, transport or pagination
 // failures. Only a known first-page schema rejection permits grid reads.
 if cursor==""&&errors.Is(e,ErrDrift)&&!errors.Is(e,ErrAuth)&&!errors.Is(e,ErrRate){return c.profileReelsGrid(ctx,target,"")}
 return nil,e
}
func(c *Client) profileReelsGrid(ctx context.Context,target,cursor string)(Object,error){
 raw,e:=c.profilePosts(ctx,target,cursor);if e!=nil{return nil,e}
 items:=[]any{}
 for _,r:=range raw["items"].([]any){m,e:=mediaIdentity(Obj(r));if e!=nil{return nil,e};if m.Kind=="reel"{items=append(items,r)}}
 next:=Str(raw["next_max_id"]);if next!=""{if len(next)>2043{return nil,ErrDrift};next="grid:"+next}
 return Object{"items":items,"next_max_id":next,"notice":"Limited fallback · profile grid only; Reels omitted from grid may be missing"},nil
}
func decodeProfileReels(raw Object,username,owner,cursor string)(Object,error){
 conn:=Obj(Obj(raw["data"])["xdt_api__v1__clips__user__connection_v2"])
 edges,ok:=conn["edges"].([]any);if !ok{return nil,errOwnReadShape};if len(edges)>100{return nil,ErrDrift}
 page:=Obj(conn["page_info"]);more,ok:=page["has_next_page"].(bool);if !ok{return nil,errOwnReadShape}
 items:=[]any{};seen:=map[string]bool{}
 for _,edge:=range edges{
  m:=Obj(Obj(edge)["node"]);if m==nil{return nil,ErrDrift}
  if v:=Obj(m["media"]);v!=nil{m=v};if mediaRestricted(m){continue}
  u:=Obj(m["user"]);if u==nil{u=Obj(m["owner"])}
  actual:=messageString(u["pk"],u["id"])
  if !ValidThreadID(actual)||!strings.EqualFold(Str(u["username"]),username)||(owner!=""&&actual!=owner){return nil,&socialProtocolError{"PROFILE_REEL_OWNER_MISMATCH"}}
  item:=Object{};for k,v:=range m{item[k]=v}
  product:=messageString(item["product_type"],item["media_product_type"])
  if product==""&&mediaTypeCode(item["media_type"])==2{item["product_type"]="clips"}
  identity,e:=mediaIdentity(item);if e!=nil{return nil,e}
  if identity.Kind!="reel"||identity.Owner!=actual{return nil,ErrDrift}
  if !seen[identity.PK]{seen[identity.PK]=true;items=append(items,item)}
 }
 next:="";if more{next=Str(page["end_cursor"]);if next==""||next==cursor||len(next)>2048||len(edges)==0||strings.HasPrefix(next,"grid:"){return nil,ErrDrift}}
 return Object{"items":items,"next_max_id":next},nil
}
