package instagram

import (
 "context"
 "strings"
)

// Observed in the operator's Story deletion capture, 2026-12-09.
// The mutation is deliberately not an adaptive hot-reload candidate.
var storyDeleteProfile=socialReadProfile{"27648950741394648","usePolarisStoriesV3DeleteMediaMutation","/api/graphql"}

// Match one top-level Story in the account's own active reel. Retain the
// upstream media ID exactly as returned, not an inferred identifier.
func ownedStoryDeletionID(raw Object,account,requested string)(string,error){
 if !ValidThreadID(account)||!ValidSocialID(requested){return "",ErrRecipient}
 p:=strings.Split(requested,"_");if len(p)==2&&p[1]!=account{return "",ErrRecipient}
 rows,ok:=raw["items"].([]any);if !ok{return "",ErrDrift}
 found:=""
 for _,row:=range rows{
  m:=Obj(row);if m==nil||mediaRestricted(m){continue}
  u:=Obj(m["user"]);if messageString(u["pk"],u["id"])!=account||!storyOwnerMatches(u,account){continue}
  id:=Str(m["id"]);if !ValidSocialID(id){continue}
  ids:=strings.Split(id,"_");if ids[0]!=p[0]||len(ids)==2&&ids[1]!=account{continue}
  if pk:=Str(m["pk"]);pk!=""&&strings.Split(pk,"_")[0]!=ids[0]{return "",ErrDrift}
  if found!=""&&found!=id{return "",ErrDrift};found=id
 }
 if found==""{return "",&socialProtocolError{"OWN_ACTIVE_STORY_NOT_CONFIRMED"}}
 return found,nil
}

// Experimental, explicitly confirmed, single submission only. An HTTP 200
// with an unknown mutation response field is not proof of deletion.
func(c *Client) DeleteOwnedStory(ctx context.Context,account,requested string)(Object,error){
 if account!=c.Session().AccountID{return nil,ErrAuth}
 before,e:=c.storyWeb(ctx,account);if e!=nil{return nil,e}
 mediaID,e:=ownedStoryDeletionID(before,account,requested);if e!=nil{return nil,e}
 if account!=c.Session().AccountID{return nil,ErrAuth}
 _,e=c.socialQuery(ctx,storyDeleteProfile,Object{"mediaId":mediaID},Origin+"/")
 if e!=nil{return nil,mediaFailure("story-delete","Story deletion outcome not confirmed; inspect Instagram before retry",true,e)}
 // A fresh active reel read is observational only: absence may also mean
 // expiry, so never claim a verified mutation from an unknown acknowledgement.
 result:=Object{"status":"submitted_unverified","verification_required":true,"outcome_unknown":true,"media_id":strings.Split(mediaID,"_")[0],"readback":"unavailable"}
 after,e:=c.storyWeb(ctx,account);if e!=nil||c.Session().AccountID!=account{return result,nil}
 rows,ok:=after["items"].([]any);if !ok{return result,nil}
 result["readback"]="not_observed"
 for _,r:=range rows{m:=Obj(r);if strings.Split(messageString(m["pk"],m["id"]),"_")[0]==strings.Split(mediaID,"_")[0]{result["readback"]="still_visible";break}}
 return result,nil
}
