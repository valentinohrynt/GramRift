package instagram

import (
 "context"
 "strings"
)

// MediaIdentity preserves upstream identity independently of attachments and
// of the publication journal. A code is observed data, never a derived alias.
type MediaIdentity struct {
 PK string
 ID string
 Owner string
 Code string
 Kind string
}
func mediaIdentity(raw Object)(MediaIdentity,error){
 var out MediaIdentity
 if raw==nil{return out,ErrDrift}
 u:=Obj(raw["user"]);o:=Obj(raw["owner"])
 out.Owner=messageString(u["pk"],u["id"],o["pk"],o["id"])
 if !ValidThreadID(out.Owner)||!storyOwnerMatches(u,out.Owner)||!storyOwnerMatches(o,out.Owner){return MediaIdentity{},ErrRecipient}
 for _,k:=range []string{"pk","id"}{
  s:=Str(raw[k]);if s==""{continue}
  if !ValidSocialID(s){return MediaIdentity{},ErrDrift}
  parts:=strings.Split(s,"_")
  if len(parts)==2&&parts[1]!=out.Owner{return MediaIdentity{},ErrRecipient}
  if out.PK!=""&&out.PK!=parts[0]{return MediaIdentity{},ErrDrift}
  out.PK=parts[0]
  if out.ID==""||k=="id"{out.ID=s}
 }
 if out.PK==""{return MediaIdentity{},ErrDrift}
 for _,k:=range []string{"code","shortcode"}{
  s:=Str(raw[k]);if s==""{continue}
  if !validationPostToken.MatchString(s)||out.Code!=""&&out.Code!=s{return MediaIdentity{},ErrDrift};out.Code=s
 }
 out.Kind="feed"
 if mediaTypeCode(raw["media_type"])==8||raw["carousel_media"]!=nil{out.Kind="carousel"}
 product:=strings.ToLower(messageString(raw["product_type"],raw["media_product_type"]))
 if strings.Contains(product,"clip")||strings.Contains(product,"reel"){out.Kind="reel"}
 return out,nil
}
func (m MediaIdentity) permalink()string{
 if !validationPostToken.MatchString(m.Code){return ""}
 path:="p";if m.Kind=="reel"{path="reel"}
 return Origin+"/"+path+"/"+m.Code+"/"
}
func (m MediaIdentity) target()validationPostTarget{
 path:="p";if m.Kind=="reel"{path="reel"}
 return validationPostTarget{ID:m.PK,Code:m.Code,Path:path}
}
// Bounded live profile scan. Stop on a match, rate/auth error, repeated
// cursor or end of pages. A negative observation does not prove deletion.
func(c *Client) findOwnProfileIdentity(ctx context.Context,account,pk,code string)(MediaIdentity,error){return c.findOwnMediaIdentity(ctx,account,pk,code,"")}
func(c *Client) findOwnMediaIdentity(ctx context.Context,account,pk,code,kind string)(MediaIdentity,error){
 if !ValidThreadID(account)||c.Session().AccountID!=account{return MediaIdentity{},ErrAuth}
 cursor:="";seen:=map[string]bool{}
 for page:=0;page<3;page++{
  var raw Object;var e error
  if kind=="reel"{raw,e=c.profileReels(ctx,account,cursor)}else{raw,e=c.profilePosts(ctx,account,cursor)};if e!=nil{return MediaIdentity{},e}
  if c.Session().AccountID!=account{return MediaIdentity{},ErrAuth}
  rows,ok:=raw["items"].([]any);if !ok{return MediaIdentity{},ErrDrift}
  for _,r:=range rows{
   v:=Obj(r);if mediaRestricted(v){continue};m,e:=mediaIdentity(v);if e!=nil{return MediaIdentity{},e}
   if m.Owner==account&&(pk==""||m.PK==pk)&&(code==""||m.Code==code)&&(kind==""||m.Kind==kind)&&(pk!=""||m.Code!=""){return m,nil}
  }
  cursor=Str(raw["next_max_id"]);if cursor==""{break}
  if seen[cursor]{return MediaIdentity{},ErrDrift};seen[cursor]=true
 }
 return MediaIdentity{},ErrValidationPostRequired
}

func mediaTypeCode(v any)int64{if n,ok:=v.(int);ok{return int64(n)};if n,ok:=v.(int64);ok{return n};return Int(v)}
