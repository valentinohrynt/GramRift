package instagram

import (
 "context"
 "errors"
 "fmt"
 "net/url"
 "regexp"
 "strings"
)

var socialID=regexp.MustCompile("^[0-9]{1,40}(_[0-9]{1,40})?$")
func ValidSocialID(id string)bool{return socialID.MatchString(id)}
// Shortcode resolution is deterministic; it does not bypass account access.
func SocialMediaID(raw string)(string,error){
 if ValidSocialID(raw){return raw,nil}
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||(u.Hostname()!="www.instagram.com"&&u.Hostname()!="instagram.com"){return "",errors.New("use a media ID or Instagram post/reel link")}
 p:=strings.Split(strings.Trim(u.Path,"/"),"/");if len(p)!=2||(p[0]!="p"&&p[0]!="reel"&&p[0]!="tv")||len(p[1])>12{return "",errors.New("unsupported Instagram link")}
 return shortcodeNumber(p[1])
}
// SocialRead uses only the existing authenticated web session. The named
// endpoints are experimental and must be confirmed live on each account.
func(c *Client) SocialRead(ctx context.Context,kind,id,cursor string)(Object,error){
 if len(cursor)>2048{return nil,errors.New("invalid cursor")}
 q:=url.Values{};if cursor!=""{q.Set("max_id",cursor)}
 var path string
 switch kind{
 case "stories":path="/api/v1/feed/reels_tray/"
 case "user-stories":if !ValidThreadID(id){name,e:=SocialUsername(id);if e!=nil{return nil,e};u,e:=c.LookupUser(ctx,name);if e!=nil{return nil,e};id=Str(u["id"])};if !ValidThreadID(id){return nil,ErrRecipient};return c.storyWeb(ctx,id)
 case "feed":path="/api/v1/feed/timeline/"
 case "profile":name,e:=SocialUsername(id);if e!=nil{return nil,e};u,e:=c.LookupUser(ctx,name);if e!=nil{return nil,e};return Object{"user":u},nil
 case "user-feed":return c.profilePosts(ctx,id,cursor)
 case "user-reels":return c.profileReels(ctx,id,cursor)
 case "media":
  if ValidSocialID(id){return c.postWeb(ctx,id)}
  code,e:=SocialPostCode(id);if e!=nil{return nil,e};return c.postWebWithCode(ctx,"",code)
 case "comments":
  if !ValidSocialID(id){
   code,e:=SocialPostCode(id);if e!=nil{return nil,e}
   raw,e:=c.postWebWithCode(ctx,"",code);if e!=nil{return nil,e}
   rows,ok:=raw["items"].([]any);if !ok||len(rows)!=1{return nil,ErrDrift}
   m,e:=mediaIdentity(Obj(rows[0]));if e!=nil{return nil,e};id=m.PK
  };path="/api/v1/media/"+strings.Split(id,"_")[0]+"/comments/";q.Set("count","20")
 case "viewers":if !ValidSocialID(id){return nil,errors.New("story ID required")};path="/api/v1/media/"+id+"/list_reel_media_viewer/"
 case "notifications":path="/api/v1/news/inbox/"
 default:return nil,errors.New("unsupported social operation")
 }
 if len(q)>0{path+="?"+q.Encode()};raw,e:=c.socialReadJSON(ctx,path,kind);if e!=nil{return nil,e};return raw,nil
}
type SocialAction struct{
 Action string `json:"action"`
 MediaID string `json:"media_id"`
 Text string `json:"text"`
}
func(c *Client) SocialMutate(ctx context.Context,a SocialAction)(Object,error){
 if !ValidSocialID(a.MediaID){return nil,errors.New("media ID required")}
 switch a.Action{
 case "story-like","story-unlike":return c.storyLikeWeb(ctx,a.MediaID,a.Action=="story-like")
 case "story-reply":return c.SendStoryReply(ctx,c.Session().AccountID,a.MediaID,strings.TrimSpace(a.Text))
 case "like","unlike","save","unsave","comment":return c.postActionWeb(ctx,a)
 default:return nil,errors.New("unsupported web mutation")
 }
}

func SocialUsername(raw string)(string,error){
 raw=strings.TrimSpace(raw);raw=strings.TrimPrefix(raw,"@")
 if strings.Contains(raw,"://"){u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||(u.Hostname()!="instagram.com"&&u.Hostname()!="www.instagram.com"){return "",ErrUsername};raw=strings.Trim(u.Path,"/")}
 if !usernamePattern.MatchString(raw){return "",ErrUsername}
 switch strings.ToLower(raw){case "p","reel","reels","stories","direct","explore","accounts":return "",ErrUsername}
 return raw,nil
}
// Read only known authenticated web endpoints. Some valid web JSON responses
// omit the mobile API status field. Require a recognized response shape.
func(c *Client) socialReadJSON(ctx context.Context,path,kind string)(Object,error){
 c.mu.Lock();defer c.mu.Unlock();sess:=c.sessionLocked()
 h:=map[string]string{"Accept":"application/json, */*","Referer":Origin+"/","X-IG-App-ID":c.p.AppID,"X-ASBD-ID":"359341","X-Requested-With":"XMLHttpRequest","X-CSRFToken":sess.Cookies["csrftoken"],"X-IG-D":"www","X-WebDeviceId":sess.Cookies["ig_did"],"Accept-Language":"en-US,en;q=0.9","Sec-Fetch-Site":"same-origin","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty"}
 b,e:=c.request(ctx,"GET",path,nil,h);if e!=nil{return nil,e};v,e:=Decode(b);if e!=nil{return nil,ErrDrift}
 if status:=Str(v["status"]);status!=""&&status!="ok"{return nil,ErrDrift}
 if v["error"]!=nil||v["errors"]!=nil||v["challenge"]!=nil{return nil,ErrDrift}
 var fields []string
 switch kind{case "stories":fields=[]string{"tray","reels","reels_media"};case "user-stories":fields=[]string{"reel","reels","reels_media","items"};case "feed","user-feed","media":fields=[]string{"items","feed_items","media"};case "comments":fields=[]string{"comments"};case "viewers":fields=[]string{"users"};case "notifications":fields=[]string{"new_stories","old_stories"};case "saved-posts":fields=[]string{"items"}}
 for _,k:=range fields{switch v[k].(type){case []any,map[string]any:return v,nil}}
 return nil,fmt.Errorf("%w: unexpected social response shape",ErrDrift)
}
func SocialErrorCategory(e error)string{
 var protocol *socialProtocolError;if errors.As(e,&protocol){return protocol.category}
 switch{case errors.Is(e,ErrRate):return "RATE_LIMITED";case errors.Is(e,ErrAuth):return "ACCESS_REJECTED";case errors.Is(e,ErrUsername)||errors.Is(e,ErrRecipient):return "INVALID_OR_UNCONFIRMED_USERNAME";case errors.Is(e,ErrDrift):return "PROTOCOL_INCOMPATIBLE"}
 var upstream *upstreamHTTPError;if errors.As(e,&upstream){return fmt.Sprintf("UPSTREAM_HTTP_%d",upstream.status)}
 return "REQUEST_FAILED"
}


// Select only the requested owner's reel. Never return another user's stories.
func storyOwnerMatches(u Object,id string)bool{for _,k:=range []string{"pk","id"}{if v:=Str(u[k]);v!=""&&v!=id{return false}};return true}
func selectStoryReel(raw Object,id string)(Object,error){
 if !ValidThreadID(id){return nil,ErrRecipient}
 var chosen Object
 accept:=func(v Object,key string){
  if v==nil||chosen!=nil{return}
  u:=Obj(v["user"]);if !storyOwnerMatches(u,id){return};owner:=messageString(u["pk"],u["id"])
  reel:=messageString(v["id"],v["pk"])
  if owner!=""&&owner!=id{return}
  if reel!=""&&reel!=id{return}
  if owner==id||reel==id||key==id{chosen=v}
 }
 if m:=Obj(raw["reels"]);m!=nil{accept(Obj(m[id]),id)}
 for _,k:=range []string{"reels_media","reels"}{if rows,ok:=raw[k].([]any);ok{for _,v:=range rows{accept(Obj(v),"")}}}
 accept(Obj(raw["reel"]),"")
 if chosen==nil{if m:=Obj(raw["reels"]);len(m)>0{return nil,fmt.Errorf("%w: requested story owner not confirmed",ErrDrift)};for _,k:=range []string{"reels_media","reels"}{if rows,ok:=raw[k].([]any);ok&&len(rows)>0{return nil,fmt.Errorf("%w: requested story owner not confirmed",ErrDrift)}};if Obj(raw["reel"])!=nil{return nil,fmt.Errorf("%w: requested story owner not confirmed",ErrDrift)};return Object{"items":[]any{}},nil}
 items,ok:=chosen["items"].([]any);if !ok{return nil,fmt.Errorf("%w: story items unavailable",ErrDrift)}
 owner:=Obj(chosen["user"]);out:=[]any{}
 for _,v:=range items{
  m:=Obj(v);if m==nil{continue};u:=Obj(m["user"])
  // A partial user object is common in Story GraphQL. Validate every
  // explicit ID before inheriting missing fields from the confirmed reel.
  if !storyOwnerMatches(u,id)||!storyOwnerMatches(Obj(m["owner"]),id){continue}
  mid:=messageString(m["pk"],m["id"]);if parts:=strings.Split(mid,"_");len(parts)==2&&parts[1]!=id{continue}
  merged:=Object{};for k,v:=range u{merged[k]=v};merged["pk"]=id
  if name:=Str(merged["username"]);!usernamePattern.MatchString(name){name=Str(owner["username"]);if usernamePattern.MatchString(name){merged["username"]=name}else{delete(merged,"username")}}
  m["user"]=merged;out=append(out,m)
 }
 return Object{"items":out},nil
}

// Read-only Instagram web Story query, separate from DM query transport.
// Observed web query profile (October 2026); document IDs can expire.
func(c *Client) storyWeb(ctx context.Context,id string)(Object,error){
 if !ValidThreadID(id){return nil,ErrRecipient}
 raw,e:=c.socialQuery(ctx,storyReadProfile,Object{"media_id":nil,"reel_ids_arr":[]string{id},"__relay_internal__pv__PolarisCommunityNoteStoriesLabelEnabledrelayprovider":true},Origin+"/")
 if e!=nil{
  // The established single-owner query remains primary. Try the modern
  // read-only contract once only for an explicit variable/field mismatch.
  if !storySchemaFallback(e){return nil,e}
  raw,e=c.socialQuery(ctx,modernStoryReadProfile,modernStoryVariables([]string{id}),Origin+"/")
  if e!=nil{return nil,e}
 }
 return decodeStoryWeb(raw,id)
}

// Observed in instagrapi's modern web Story reader (December 2026).
// This is a read-only profile; no mutation, identity change or mobile API.
var modernStoryReadProfile=socialReadProfile{"29184890191114309","PolarisStoriesV3ReelPageStandaloneQuery","/api/graphql"}
func modernStoryVariables(ids []string)Object{
 return Object{"reel_ids_arr":ids,"__relay_internal__pv__PolarisCommunityNoteStoriesLabelEnabledrelayprovider":true}
}
func storySchemaFallback(e error)bool{
 var p *socialProtocolError
 if !errors.As(e,&p){return false}
 return p.category=="GRAPHQL_REQUIRED_VARIABLE_CHANGED"||p.category=="GRAPHQL_REQUIRED_FIELD_CHANGED"
}

const MaxStoryBatch=25
// StoryBatch accepts explicit numeric owners and makes exactly one read request.
// Empty groups mean no visible active items in that response, not proof of access.
func(c *Client) StoryBatch(ctx context.Context,ids []string)(map[string]Object,error){
 if e:=validateStoryBatchIDs(ids);e!=nil{return nil,e}
 raw,e:=c.socialQuery(ctx,modernStoryReadProfile,modernStoryVariables(ids),Origin+"/")
 if e!=nil{return nil,e}
 return decodeStoryBatch(raw,ids)
}
func validateStoryBatchIDs(ids []string)error{
 if len(ids)==0||len(ids)>MaxStoryBatch{return errors.New("provide 1 to 25 distinct numeric story owner IDs")}
 seen:=map[string]bool{}
 for _,id:=range ids{if !ValidThreadID(id)||seen[id]{return errors.New("provide distinct numeric story owner IDs")};seen[id]=true}
 return nil
}
func decodeStoryBatch(raw Object,ids []string)(map[string]Object,error){
 if e:=validateStoryBatchIDs(ids);e!=nil{return nil,e}
 root:=Obj(Obj(raw["data"])["xdt_api__v1__feed__reels_media"])
 reels,ok:=root["reels_media"].([]any);if !ok{return nil,fmt.Errorf("%w: Story batch reel list missing",ErrDrift)}
 result:=map[string]Object{};seen:=map[string]bool{}
 for _,id:=range ids{result[id]=Object{"items":[]any{}}}
 for _,v:=range reels{
  reel:=Obj(v);if reel==nil{return nil,fmt.Errorf("%w: malformed Story reel",ErrDrift)}
  u:=Obj(reel["user"]);id:=messageString(u["pk"],u["id"],reel["id"],reel["pk"])
  if !ValidThreadID(id)||result[id]==nil||seen[id]||!storyOwnerMatches(u,id)||!storyOwnerMatches(reel,id){return nil,fmt.Errorf("%w: Story batch owner not confirmed",ErrDrift)}
  group,e:=selectStoryReel(Object{"reels_media":[]any{reel}},id);if e!=nil{return nil,e}
  result[id]=group;seen[id]=true
 }
 return result,nil
}
func decodeStoryWeb(raw Object,id string)(Object,error){
 feed:=Obj(Obj(raw["data"])["xdt_api__v1__feed__reels_media"])
 if feed==nil{return nil,fmt.Errorf("%w: Story GraphQL response missing",ErrDrift)}
 if _,ok:=feed["reels_media"].([]any);!ok{return nil,fmt.Errorf("%w: Story GraphQL reel list missing",ErrDrift)}
 return selectStoryReel(feed,id)
}

func verifyStoryLike(raw Object,pk string,want bool)Object{
 rows,_:=raw["items"].([]any)
 for _,v:=range rows{m:=Obj(v);if strings.Split(messageString(m["pk"],m["id"]),"_")[0]!=pk{continue};if liked,ok:=m["has_liked"].(bool);ok{status:="not_confirmed";if liked==want{status="verified"};return Object{"status":status,"has_liked":liked,"verification_required":status!="verified"}}}
 return Object{"status":"unverified","verification_required":true,"verification_reason":"STORY_LIKE_STATE_UNAVAILABLE"}
}

