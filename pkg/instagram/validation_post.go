package instagram

import (
 "context"
 "errors"
 "strings"
)

var ErrValidationPostRequired=errors.New("existing owned post required for validation")
func normalizeValidationPost(input,account string)(string,error){
 id,e:=SocialMediaID(strings.TrimSpace(input));if e!=nil{return "",ErrValidationPostRequired}
 parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{return "",ErrValidationPostRequired}
 if !ValidThreadID(parts[0]){return "",ErrValidationPostRequired}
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
