package instagram

import (
 "context"
 "strings"
)

// Verify only a known published media ID on the connected account. A missing
// item can reflect processing delay or read failure, not a failed publication.
func(c *Client) VerifyPublishedWeb(ctx context.Context,kind,id string)(Object,error){
 account:=c.Session().AccountID
 if !ValidThreadID(account)||!ValidSocialID(id){return nil,ErrDrift}
 parts:=strings.Split(id,"_");pk:=parts[0];if len(parts)==2&&parts[1]!=account{return nil,ErrAuth}
 var raw Object;var e error
 switch kind{
 case "story","story-video":raw,e=c.storyWeb(ctx,account)
 case "feed","carousel","reel":raw,e=c.postWeb(ctx,pk+"_"+account)
 default:return nil,ErrDrift
 }
 if c.Session().AccountID!=account{return nil,ErrAuth}
 if e!=nil{return pendingPublication(kind,pk,account,SocialErrorCategory(e)),nil}
 return publishedReadback(raw,kind,pk,account),nil
}
func pendingPublication(kind,pk,account,reason string)Object{
 return Object{"status":"acknowledged","verification_required":true,"media_id":pk,"account_id":account,"kind":kind,"verification_reason":reason}
}
func publishedReadback(raw Object,kind,pk,account string)Object{
 result:=pendingPublication(kind,pk,account,"media not yet visible in readback")
 for _,v:=range SocialContent(raw,account){
  if strings.Split(Str(v["id"]),"_")[0]!=pk||Str(v["user_id"])!=account{continue}
  if kind=="reel"&&!strings.Contains(strings.ToLower(Str(v["product_type"])),"clip")&&!strings.Contains(strings.ToLower(Str(v["product_type"])),"reel"){continue}
  result["status"]="verified";result["verification_required"]=false;delete(result,"verification_reason")
  if kind=="story"||kind=="story-video"{
   if name:=Str(v["username"]);usernamePattern.MatchString(name){result["permalink"]=Origin+"/stories/"+name+"/"+pk+"/"}
  }else if link:=Str(v["permalink"]);link!=""{result["permalink"]=link}
  break
 }
 return result
}
