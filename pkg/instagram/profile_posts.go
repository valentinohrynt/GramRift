package instagram

import (
 "context"
 "fmt"
 "strings"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

// Observed authenticated web profile-grid pagination contract, reported in
// OpenCLI issue #2456 (2026-10-04). No alternate session or device identity.
var profilePostsProfile=socialReadProfile{autopilot.BaselineDocument("PolarisProfilePostsTabContentQuery_connection","/graphql/query"),"PolarisProfilePostsTabContentQuery_connection","/graphql/query"}
// Observed in completed feed capture 1796832445106. Initial grid and
// cursor pagination use distinct operation contracts, not interchangeable IDs.
var profileInitialPostsProfile=socialReadProfile{autopilot.BaselineDocument("PolarisProfilePostsQuery","/api/graphql"),"PolarisProfilePostsQuery","/api/graphql"}
func profileInitialPostsVariables(username string)Object{return Object{"username":username,"data":Object{"count":12,"include_reel_media_seen_timestamp":true,"include_relationship_info":true,"latest_besties_reel_media":true,"latest_reel_media":true}}}

func profilePostsVariables(username,cursor string)Object{
 var after any;if cursor!=""{after=cursor}
 return Object{"after":after,"before":nil,"data":Object{"count":12,"include_reel_media_seen_timestamp":true,"include_relationship_info":true,"latest_besties_reel_media":true,"latest_reel_media":true},"first":12,"include_multi_captions":true,"last":nil,"username":username,"__relay_internal__pv__PolarisMultiCaptionCarouselEnabledrelayprovider":true,"__relay_internal__pv__PolarisShortDramaEnabledrelayprovider":true,"__relay_internal__pv__PolarisReelsRecoDebugOverlayEnabledrelayprovider":false}
}

func(c *Client) profileUsername(ctx context.Context,id string)(string,error){
 if !ValidThreadID(id){return "",ErrRecipient}
 raw,e:=c.queryReferer(ctx,c.p.UserProfile,"PolarisProfilePageContentQuery",profileContentVariables(id),Origin+"/");if e!=nil{return "",e}
 u:=Obj(Obj(raw["data"])["user"]);name:=Str(u["username"])
 if !usernamePattern.MatchString(name)||messageString(u["id"],u["pk"])!=id||!storyOwnerMatches(u,id){return "",ErrRecipient}
 return name,nil
}
func(c *Client) profilePosts(ctx context.Context,target,cursor string)(Object,error){
 account:=c.Session().AccountID
 if !ValidThreadID(account)||len(cursor)>2048{return nil,ErrDrift}
 var username,owner string;var e error
 if ValidThreadID(target){owner=target;username,e=c.profileUsername(ctx,owner)}else{username,e=SocialUsername(target)}
 if e!=nil{return nil,e}
 p,vars:=profilePostsProfile,profilePostsVariables(username,cursor)
 if cursor==""{p=profileInitialPostsProfile;vars=profileInitialPostsVariables(username)}
 trace:=&adaptiveReadTrace{};readCtx:=context.WithValue(ctx,adaptiveReadTraceKey{},trace)
 raw,e:=c.socialQuery(readCtx,p,vars,Origin+"/"+username+"/");if e!=nil{return nil,e}
 if c.Session().AccountID!=account{return nil,ErrAuth}
 out,e:=decodeProfilePosts(raw,username,owner,cursor);c.observeReadDecode(p.Name,p.Path,e);if owner==account{if e!=nil{c.recordOwnAutopilotRead(trace,e)}else if len(out["items"].([]any))>0&&checkAutopilotPage(raw,out,"xdt_api__v1__feed__user_timeline_graphql_connection")==nil{c.recordOwnAutopilotRead(trace,nil)}};if e==nil{c.rememberMedia(out,account)};return out,e
}

var errOwnReadShape=fmt.Errorf("%w: owned read response connection or page info missing",ErrDrift)

func decodeProfilePosts(raw Object,username,owner,cursor string)(Object,error){
 root:=Obj(Obj(raw["data"])["xdt_api__v1__feed__user_timeline_graphql_connection"])
 edges,ok:=root["edges"].([]any);if !ok{return nil,errOwnReadShape}
 page:=Obj(root["page_info"]);more,ok:=page["has_next_page"].(bool);if !ok{return nil,errOwnReadShape}
 items:=[]any{};seen:=map[string]bool{}
 if len(edges)>100{return nil,ErrDrift}
 for _,edge:=range edges{
  m:=Obj(Obj(edge)["node"]);if m==nil{return nil,ErrDrift};if mediaRestricted(m){continue}
  u:=Obj(m["user"]);if u==nil{u=Obj(m["owner"])}
  actual:=messageString(u["pk"],u["id"]);name:=Str(u["username"])
  if !ValidThreadID(actual)||!storyOwnerMatches(u,actual)||!strings.EqualFold(name,username)||owner!=""&&actual!=owner{return nil,&socialProtocolError{"PROFILE_POST_OWNER_MISMATCH"}}
  identity,e:=mediaIdentity(m);if e!=nil{return nil,e}
  if identity.Owner!=actual{return nil,ErrRecipient}
  if !seen[identity.PK]{seen[identity.PK]=true;items=append(items,m)}
 }
 next:="";if more{next=Str(page["end_cursor"]);if next==""||next==cursor||len(next)>2048||len(edges)==0{return nil,ErrDrift}}
 return Object{"items":items,"next_max_id":next},nil
}
