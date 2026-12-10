package instagram

import (
 "context"
 "net/url"
 "strconv"
 "strings"
)

// Historical web create/delete path corroborated by public browser code.
// Only an exact account-local completed observation enables this adapter.
// No mobile API fallback or automatic mutation replay.
const ownedDeleteTemplate="/api/v1/web/create/{media_id}/delete"
func deleteEvidence(v WebCaptureReport,kind string)string{
 if !v.Complete||v.Flow!=kind+"-delete"{return ""}
 found:=""
 for _,r:=range v.Records{
  if r.Method!="POST"||r.HTTPStatus!=200||r.DeletePath!=ownedDeleteTemplate||r.DeleteHost!="www.instagram.com"||r.DeletePathEnding!="slash"||r.ResponseShape==nil||r.ResponseStatus=="fail"||r.ResponseStatus=="error"{continue}
  if r.MediaIDFormat!="numeric"&&r.MediaIDFormat!="numeric_with_owner"{continue}
  if found!=""&&found!=r.MediaIDFormat{return ""};found=r.MediaIDFormat
 }
 return found
}
func OwnedDeleteCapabilities(dir,account string)map[string]string{
 out:=map[string]string{};if !ValidThreadID(account){return out}
 reports:=[]WebCaptureReport{}
 if v,e:=ReadWebCapture(dir,account);e==nil&&v.Complete{reports=append(reports,v)}
 for _,v:=range WebCaptureHistory(dir,account){
  if r,e:=ReadHistoricalWebCapture(dir,account,Str(v["id"]));e==nil{reports=append(reports,r)}
 }
 for _,kind:=range []string{"feed","carousel","reel"}{
  for _,r:=range reports{if f:=deleteEvidence(r,kind);f!=""{out[kind]=f;break}}
 }
 return out
}
func ownedDeletePath(m MediaIdentity,account,kind,format string)(string,error){
 if m.Owner!=account||!ValidThreadID(account)||m.Kind!=kind||!ValidThreadID(m.PK)||m.permalink()==""{return "",ErrRecipient}
 id:=m.PK
 if format=="numeric_with_owner"{
  if m.ID!=m.PK+"_"+account{return "",ErrRecipient};id=m.ID
 }else if format!="numeric"{return "",ErrDrift}
 return strings.Replace(ownedDeleteTemplate,"{media_id}",id,1)+"/",nil
}
func(c *Client) DeleteOwnedPost(ctx context.Context,account,kind,requested,format string)(Object,error){
 if account!=c.Session().AccountID||!ValidThreadID(account)||!ValidSocialID(requested){return nil,ErrRecipient}
 parts:=strings.Split(requested,"_");if len(parts)==2&&parts[1]!=account{return nil,ErrRecipient}
 if kind!="feed"&&kind!="carousel"&&kind!="reel"{return nil,ErrDrift}
 m,e:=c.findOwnMediaIdentity(ctx,account,parts[0],"",kind);if e!=nil{return nil,e}
 path,e:=ownedDeletePath(m,account,kind,format);if e!=nil{return nil,e}
 e=c.submitOwnedPostDelete(ctx,account,path,m.permalink())
 if e!=nil{return nil,e}
 result:=Object{"status":"submitted_unverified","outcome_unknown":true,"verification_required":true,"media_id":m.PK,"readback":"unavailable"}
 _,e=c.findOwnMediaIdentity(ctx,account,m.PK,"",kind)
 if e==nil{result["readback"]="still_visible"}else if e==ErrValidationPostRequired{result["readback"]="not_observed_on_bounded_profile"}
 return result,nil
}
func(c *Client) submitOwnedPostDelete(ctx context.Context,account,path,referer string)error{
 c.mu.Lock();defer c.mu.Unlock()
 if c.sessionLocked().AccountID!=account{return ErrAuth}
 if e:=c.refreshTokens(ctx);e!=nil{return e}
 s:=c.sessionLocked();if s.AccountID!=account||!s.Valid(){return ErrAuth}
 t:=c.tokens;c.req++;sum:=0;for _,r:=range t["fb_dtsg"]{sum+=int(r)}
 form:=url.Values{"__d":{"www"},"__user":{"0"},"__a":{"1"},"__req":{strconv.FormatUint(c.req,36)},"__ccg":{"MODERATE"},"__rev":{t["__spin_r"]},"__comet_req":{"7"},"fb_dtsg":{t["fb_dtsg"]},"jazoest":{"2"+strconv.Itoa(sum)},"lsd":{t["lsd"]}}
 for _,k:=range []string{"__hs","__spin_r","__spin_b","__spin_t"}{form.Set(k,t[k])}
 h:=map[string]string{"Content-Type":"application/x-www-form-urlencoded","Accept":"*/*","Origin":Origin,"Referer":referer,"X-IG-App-ID":c.p.AppID,"X-Requested-With":"XMLHttpRequest","X-CSRFToken":s.Cookies["csrftoken"],"X-FB-LSD":t["lsd"],"X-ASBD-ID":"359341"}
 b,e:=c.request(ctx,"POST",path,form,h)
 if e!=nil{return mediaFailure("media-delete","Deletion outcome not confirmed; inspect Instagram before retry",true,e)}
 raw,e:=Decode(b)
 if e!=nil||raw["error"]!=nil||raw["errors"]!=nil||raw["challenge"]!=nil||Str(raw["status"])=="fail"{return mediaFailure("media-delete","Deletion response not confirmed; inspect Instagram before retry",true,ErrDrift)}
 // An HTTP 200 and unfamiliar payload are not semantic success.
 return nil
}
