package instagram

import (
 "context"
 "errors"
 "net/url"
 "regexp"
 "strings"
)

var ErrValidationPostRequired=errors.New("existing owned post required for validation")
var ErrValidationPostReference=errors.New("invalid Instagram post reference")
func normalizeValidationPost(input,account string)(string,error){
 id,e:=SocialMediaID(strings.TrimSpace(input));if e!=nil{return "",ErrValidationPostReference}
 parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{return "",ErrValidationPostReference}
 if !ValidThreadID(parts[0]){return "",ErrValidationPostReference}
 if _,e:=socialShortcode(parts[0]);e!=nil{return "",ErrValidationPostReference}
 return parts[0],nil
}
func(c *Client) validationPost(ctx context.Context,account string)(string,error){
 if c.Session().AccountID!=account{return "",ErrAuth}
 raw,e:=c.SocialRead(ctx,"user-feed",account,"")
 if e!=nil{if errors.Is(e,ErrAuth)||errors.Is(e,ErrRate){return "",e};return "",ErrValidationPostRequired}
 if c.Session().AccountID!=account{return "",ErrAuth}
 for _,v:=range SocialContent(raw,account){
  if Str(v["user_id"])!=account{continue}
  id,e:=normalizeValidationPost(Str(v["id"]),account);if e==nil{return id,nil}
 }
 return "",ErrValidationPostRequired
}

// A long post path token is opaque, not a numeric media ID. Read-only
// lookup and validation accept it. Never use it directly for mutations.
var validationPostToken=regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
type validationPostTarget struct{ID,Code,Path string}
func parseValidationPost(input,account string)(validationPostTarget,error){
 input=strings.TrimSpace(input)
 if id,e:=normalizeValidationPost(input,account);e==nil{
  code,e:=socialShortcode(id);if e!=nil{return validationPostTarget{},ErrValidationPostReference}
  return validationPostTarget{ID:id,Code:code,Path:"p"},nil
 }
 u,e:=url.Parse(input)
 if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||(u.Host!="www.instagram.com"&&u.Host!="instagram.com"){return validationPostTarget{},ErrValidationPostReference}
 parts:=strings.Split(strings.Trim(u.Path,"/"),"/")
 if len(parts)!=2||(parts[0]!="p"&&parts[0]!="reel"&&parts[0]!="tv")||len(parts[1])<=12||!validationPostToken.MatchString(parts[1]){return validationPostTarget{},ErrValidationPostReference}
 return validationPostTarget{Code:parts[1],Path:parts[0]},nil
}
// Require explicit exact token and account ownership in the returned
// media. A different canonical code is not assumed to identify the same post.
func verifyValidationPost(raw Object,target validationPostTarget,account string)error{
 if target.ID!=""{_,e:=decodePostWeb(raw,target.ID+"_"+account,target.Code);return e}
 if !ValidThreadID(account)||!validationPostToken.MatchString(target.Code)||len(target.Code)<=12{return ErrValidationPostReference}
 root:=Obj(Obj(raw["data"])["xdt_api__v1__media__shortcode__web_info"])
 rows,ok:=root["items"].([]any);if !ok{return ErrDrift}
 matches:=0
 for _,v:=range rows{
  m:=Obj(v);if m==nil||mediaRestricted(m){continue}
  if messageString(m["code"],m["shortcode"])!=target.Code{continue}
  for _,key:=range []string{"code","shortcode"}{if s:=Str(m[key]);s!=""&&s!=target.Code{return ErrDrift}}
  u:=Obj(m["user"]);if u==nil{u=Obj(m["owner"])}
  if messageString(u["pk"],u["id"])!=account||!storyOwnerMatches(u,account)||!storyOwnerMatches(Obj(m["owner"]),account){return ErrRecipient}
  id:=messageString(m["pk"],m["id"]);if !ValidSocialID(id){return ErrDrift}
  parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{return ErrRecipient}
  if _,e:=socialShortcode(parts[0]);e!=nil{return ErrDrift}
  for _,key:=range []string{"pk","id"}{if s:=Str(m[key]);s!=""{p:=strings.Split(s,"_");if !ValidSocialID(s)||p[0]!=parts[0]||len(p)==2&&p[1]!=account{return ErrDrift}}}
  matches++
 }
 if matches!=1{return &socialProtocolError{"POST_UNAVAILABLE_OR_ID_MISMATCH"}}
 return nil
}

// Resolve against the same profile source used by the media dashboard.
// Do not convert an observed long code to a fabricated numeric alias.
func(c *Client) resolveOwnedValidationTarget(ctx context.Context,account,input string)(validationPostTarget,error){
 input=strings.TrimSpace(input)
 var pk,code string
 if input!=""{
  if ValidSocialID(input){
   var e error;pk,e=normalizeValidationPost(input,account);if e!=nil{return validationPostTarget{},e}
  }else{
   u,e:=url.Parse(input);if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||(u.Host!="www.instagram.com"&&u.Host!="instagram.com"){return validationPostTarget{},ErrValidationPostReference}
   p:=strings.Split(strings.Trim(u.Path,"/"),"/")
   if len(p)!=2||(p[0]!="p"&&p[0]!="reel"&&p[0]!="tv")||!validationPostToken.MatchString(p[1]){return validationPostTarget{},ErrValidationPostReference};code=p[1]
  }
 }
 m,e:=c.findOwnProfileIdentity(ctx,account,pk,code);if e!=nil{return validationPostTarget{},e};if m.Code==""{return validationPostTarget{},ErrValidationPostRequired};return m.target(),nil
}
