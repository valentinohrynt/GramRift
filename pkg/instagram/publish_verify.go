package instagram

import (
 "context"
 "errors"
 "strings"
)

// Verify only a known published media ID on the connected account. A missing
// item can reflect processing delay or read failure, not a failed publication.
func(c *Client) VerifyPublishedWeb(ctx context.Context,kind,id string,observedCodes ...string)(Object,error){
 account:=c.Session().AccountID
 if !ValidThreadID(account)||!ValidSocialID(id){return nil,ErrDrift}
 parts:=strings.Split(id,"_");pk:=parts[0];if len(parts)==2&&parts[1]!=account{return nil,ErrAuth}
 var raw Object;var e error
 gridResult:=""
 switch kind{
 case "story","story-video":raw,e=c.storyWeb(ctx,account)
 case "feed","carousel","reel":
  // The own-profile grid is an independently usable read contract.
  // A matching media ID and owner are sufficient positive evidence;
  // absence on this bounded page is never evidence of deletion.
  identity,readErr:=c.findOwnMediaIdentity(ctx,account,pk,"",kind)
  if c.Session().AccountID!=account{return nil,ErrAuth}
  if readErr==nil&&(kind!="reel"||identity.Kind=="reel"){
   result:=pendingPublication(kind,pk,account,"")
   result["status"]="verified";result["verification_required"]=false;delete(result,"verification_reason")
   result["verification_source"]="own_profile";if link:=identity.permalink();link!=""{result["permalink"]=link;result["media_code"]=identity.Code}
   return result,nil
  }
  if errors.Is(readErr,ErrValidationPostRequired)||readErr==nil{gridResult="OWN_PROFILE_NO_EXACT_MATCH"}else if errors.Is(readErr,ErrRate)||errors.Is(readErr,ErrAuth)||!errors.Is(readErr,ErrDrift){
   return pendingPublication(kind,pk,account,SocialErrorCategory(readErr)),nil
  }else{gridResult="OWN_PROFILE_READ_FAILED: "+SocialErrorCategory(readErr)}
  if len(observedCodes)>0&&validationPostToken.MatchString(observedCodes[0]){raw,e=c.postWebWithCode(ctx,pk+"_"+account,observedCodes[0])}else{return pendingPublication(kind,pk,account,gridResult+"; no observed shortcode for individual read"),nil}
 default:return nil,ErrDrift
 }
 if c.Session().AccountID!=account{return nil,ErrAuth}
 var result Object
 if e!=nil{result=pendingPublication(kind,pk,account,SocialErrorCategory(e))}else{result=publishedReadback(raw,kind,pk,account)}
 if result["status"]=="verified"{if kind=="story"||kind=="story-video"{result["verification_source"]="own_story"}else{result["verification_source"]="post_read"}}else if gridResult!=""{result["verification_reason"]=gridResult+"; post read: "+Str(result["verification_reason"])}else if (kind=="story"||kind=="story-video")&&e==nil{result["verification_reason"]="OWN_STORY_NO_EXACT_MATCH (may be deleted, expired or not visible)"}
 return result,nil
}
func pendingPublication(kind,pk,account,reason string)Object{
 return Object{"status":"acknowledged","verification_required":true,"media_id":pk,"account_id":account,"kind":kind,"verification_reason":reason}
}
func publishedReadback(raw Object,kind,pk,account string)Object{
 result:=pendingPublication(kind,pk,account,"media not yet visible in readback")
 for _,v:=range SocialContent(raw,account){
  parts:=strings.Split(Str(v["id"]),"_");if parts[0]!=pk||Str(v["user_id"])!=account||len(parts)==2&&parts[1]!=account{continue}
  if kind=="feed"||kind=="carousel"||kind=="reel"{if Str(v["media_kind"])!=kind{continue}}
  result["status"]="verified";result["verification_required"]=false;delete(result,"verification_reason")
  if kind=="story"||kind=="story-video"{
   if name:=Str(v["username"]);usernamePattern.MatchString(name){result["permalink"]=Origin+"/stories/"+name+"/"+pk+"/"}
  }else{
   code:=Str(v["shortcode"])
   if validationPostToken.MatchString(code){path:="p";if kind=="reel"{path="reel"};result["permalink"]=Origin+"/"+path+"/"+code+"/";result["media_code"]=code}
  }
  break
 }
 return result
}

// OwnedDeletionTarget resolves exact readable owned media. No mutation is sent.
func(c *Client) OwnedDeletionTarget(ctx context.Context,kind,id string)(string,error){
 switch kind{case "feed","reel","carousel":
  account:=c.Session().AccountID;parts:=strings.Split(id,"_");if !ValidSocialID(id)||len(parts)==2&&parts[1]!=account{return "",ErrRecipient}
  m,e:=c.findOwnMediaIdentity(ctx,account,parts[0],"",kind);if e!=nil{return "",e};if m.Kind!=kind||m.permalink()==""{return "",ErrRecipient};return m.permalink(),nil
 case "story":default:return "",ErrDrift}
 out,e:=c.VerifyPublishedWeb(ctx,kind,id);if e!=nil{return "",e}
 if Str(out["status"])!="verified"||Str(out["permalink"])==""{return "",ErrRecipient}
 return Str(out["permalink"]),nil
}

// CheckOwnedProfileMedia performs a bounded live profile or Reels read.
// This verifies current presence, not who originally published the item.
// It does not create or modify publication receipts or replay a mutation.
func(c *Client) CheckOwnedProfileMedia(ctx context.Context,account,id string,kinds ...string)(Object,error){
 if !ValidThreadID(account)||account!=c.Session().AccountID{return nil,ErrAuth}
 if !ValidSocialID(id){return nil,ErrRecipient}
 parts:=strings.Split(id,"_");if len(parts)==2&&parts[1]!=account{return nil,ErrRecipient}
 kind:="";if len(kinds)>0{kind=kinds[0]};if kind!=""&&kind!="feed"&&kind!="carousel"&&kind!="reel"{return nil,ErrRecipient}
 out:=Object{"status":"not_observed","media_id":parts[0],"source":"own_profile"}
 m,e:=c.findOwnMediaIdentity(ctx,account,parts[0],"",kind)
 if c.Session().AccountID!=account{return nil,ErrAuth}
 if errors.Is(e,ErrValidationPostRequired){return out,nil};if e!=nil{return nil,e}
 out["status"]="visible";if link:=m.permalink();link!=""{out["permalink"]=link};return out,nil
}
func ownedProfileMediaPresence(raw Object,account,pk string)Object{
 out:=Object{"status":"not_observed","media_id":pk,"source":"own_profile"}
 rows,_:=raw["items"].([]any);for _,r:=range rows{m,e:=mediaIdentity(Obj(r));if e==nil&&!mediaRestricted(Obj(r))&&m.Owner==account&&m.PK==pk{out["status"]="visible";if link:=m.permalink();link!=""{out["permalink"]=link};break}}
 return out
}
