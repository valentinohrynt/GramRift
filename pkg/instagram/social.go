package instagram

import (
 "context"
 "errors"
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
 q:=url.Values{"count":{"20"}};if cursor!=""{q.Set("max_id",cursor)}
 var path string
 switch kind{
 case "stories":path="/api/v1/feed/reels_tray/"
 case "user-stories":if !ValidThreadID(id){return nil,errors.New("numeric user ID required")};path="/api/v1/feed/user/"+id+"/story/"
 case "feed":path="/api/v1/feed/timeline/"
 case "profile":if !usernamePattern.MatchString(id){return nil,ErrUsername};path="/api/v1/users/web_profile_info/";q.Set("username",id)
 case "user-feed":if !ValidThreadID(id){return nil,errors.New("numeric user ID required")};path="/api/v1/feed/user/"+id+"/"
 case "media":if !ValidSocialID(id){return nil,errors.New("media ID required")};path="/api/v1/media/"+id+"/info/"
 case "comments":if !ValidSocialID(id){return nil,errors.New("media ID required")};path="/api/v1/media/"+id+"/comments/"
 case "viewers":if !ValidSocialID(id){return nil,errors.New("story ID required")};path="/api/v1/media/"+id+"/list_reel_media_viewer/"
 case "notifications":path="/api/v1/news/inbox/"
 default:return nil,errors.New("unsupported social operation")
 }
 return c.webDirect(ctx,"GET",path+"?"+q.Encode(),nil)
}
type SocialAction struct{
 Action string `json:"action"`
 MediaID string `json:"media_id"`
 Text string `json:"text"`
}
func(c *Client) SocialMutate(ctx context.Context,a SocialAction)(Object,error){
 if !ValidSocialID(a.MediaID){return nil,errors.New("media ID required")}
 var path string;v:=url.Values{}
 switch a.Action{
 case "like":path="/api/v1/web/likes/"+strings.Split(a.MediaID,"_")[0]+"/like/"
 case "unlike":path="/api/v1/web/likes/"+strings.Split(a.MediaID,"_")[0]+"/unlike/"
 case "story-like","story-unlike":verb:="like";if a.Action=="story-unlike"{verb="unlike"};path="/api/v1/story_interactions/"+verb+"/";v.Set("media_id",a.MediaID)
 case "story-reply":if strings.TrimSpace(a.Text)==""||len(a.Text)>2200{return nil,errors.New("reply text required")};parts:=strings.Split(a.MediaID,"_");if len(parts)!=2{return nil,errors.New("story media ID with owner suffix required")};path="/api/v1/direct_v2/threads/broadcast/reel_share/";v.Set("text",a.Text);v.Set("media_id",a.MediaID);v.Set("reel_id",parts[1]);v.Set("recipient_users","[["+parts[1]+"]]");v.Set("client_context",ID())
 case "comment":if strings.TrimSpace(a.Text)==""||len(a.Text)>2200{return nil,errors.New("comment required (max 2200 bytes)")};path="/api/v1/web/comments/"+strings.Split(a.MediaID,"_")[0]+"/add/";v.Set("comment_text",a.Text)
 default:return nil,errors.New("unsupported web mutation")
 }
 raw,e:=c.webDirect(ctx,"POST",path,v);if e!=nil{return nil,e}
 return Object{"status":"acknowledged","verification_required":true,"comment_id":Str(Obj(raw["comment"])["pk"])},nil
}
