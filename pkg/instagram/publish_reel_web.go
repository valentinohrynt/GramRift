package instagram

import (
 "bytes"
 "context"
 "crypto/rand"
 "fmt"
 "net/url"
 "strconv"
 "unicode/utf16"
)

// Read only named server definitions; never execute page JavaScript.
func publishDefinition(page []byte,name string)Object{
 marker:=[]byte(`["`+name+`",[],`)
 for len(page)>0{
  at:=bytes.Index(page,marker);if at<0{return nil}
  page=page[at+len(marker):]
  if len(page)==0||page[0]!='{'{continue}
  end:=min(len(page),200000);depth:=0;quoted:=false
  for i:=0;i<end;i++{
   ch:=page[i]
   if quoted{if ch=='\\'{i++}else if ch=='"'{quoted=false};continue}
   switch ch{case '"':quoted=true;case '{':depth++;case '}':depth--;if depth==0{v,e:=Decode(page[:i+1]);if e==nil{return v};i=end}}
  }
 }
 return nil
}

type publishContext struct{dtsg,lsd,user,revision,haste,hsi,rollout,param,version,comet,spinR,spinB,spinT string;randomize bool}
func parsePublishContext(page []byte)(publishContext,error){
 d,l,s,u,p,sp:=publishDefinition(page,"DTSGInitialData"),publishDefinition(page,"LSD"),publishDefinition(page,"SiteData"),publishDefinition(page,"CurrentUserInitialData"),publishDefinition(page,"InstagramWebPushInfo"),publishDefinition(page,"SprinkleConfig")
 c:=publishContext{dtsg:Str(d["token"]),lsd:Str(l["token"]),user:Str(u["USER_ID"]),revision:Str(s["client_revision"]),haste:Str(s["haste_session"]),hsi:Str(s["hsi"]),rollout:Str(p["rollout_hash"]),param:Str(sp["param_name"]),version:Str(sp["version"]),randomize:sp["should_randomize"]==true}
 if c.param!="jazoest"||c.version==""||c.dtsg==""||c.lsd==""||c.user==""||c.revision==""||c.haste==""||c.hsi==""||c.rollout==""{return c,fmt.Errorf("%w: required web composer context missing",ErrDrift)}
 if s["wbloks_env"]!=true{c.comet=Str(s["comet_env"])}
 if s["spin"]==true{c.spinR=Str(s["__spin_r"]);c.spinB=Str(s["__spin_b"]);c.spinT=Str(s["__spin_t"]);if c.spinR==""||c.spinB==""||c.spinT==""{return c,ErrDrift}}
 return c,nil
}
func publishSessionID()(string,error){
 const alphabet="0123456789abcdefghijklmnopqrstuvwxyz"
 b:=make([]byte,18);if _,e:=rand.Read(b);e!=nil{return "",e}
 for i:=range b{b[i]=alphabet[int(b[i])%len(alphabet)]}
 return string(b[:6])+":"+string(b[6:12])+":"+string(b[12:]),nil
}
func cometPublishForm(fields Object,c publishContext,req uint64,sid string)url.Values{
 f:=url.Values{}
 for k,v:=range fields{f.Set(k,Str(v))}
 f.Set("signed_body","SIGNATURE."+JSON(fields))
 for k,v:=range map[string]string{"__d":"www","__user":c.user,"__a":"1","__req":strconv.FormatUint(req,36),"__hs":c.haste,"__rev":c.revision,"__s":sid,"__hsi":c.hsi,"fb_dtsg":c.dtsg,"lsd":c.lsd}{f.Set(k,v)}
 sum:=0;for _,v:=range utf16.Encode([]rune(c.dtsg)){sum+=int(v)}
 prefix:=c.version;if c.randomize{prefix=""};f.Set(c.param,prefix+strconv.Itoa(sum))
 if c.comet!=""{f.Set("__comet_req",c.comet)}
 if c.spinR!=""{f.Set("__spin_r",c.spinR);f.Set("__spin_b",c.spinB);f.Set("__spin_t",c.spinT)}
 return f
}
func reelFields(id,caption string)Object{
 _,form:=photoConfigure("feed",id,caption);out:=Object{}
 for k,v:=range form{out[k]=v[0]}
 out["clips_share_preview_to_feed"]="1";out["archive_only"]="false";out["disable_oa_reuse"]="false"
 return out
}
func decodeReelPublish(b []byte,account string)(Object,error){
 raw,e:=Decode(bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte("for (;;);"))))
 if e!=nil||raw["error"]!=nil&&Int(raw["error"])!=0||raw["challenge"]!=nil||raw["require_login"]==true{return nil,mediaFailure("publish","Reel response unconfirmed",true,ErrDrift)}
 p:=Obj(raw["payload"]);if p==nil||p["error"]!=nil||p["errors"]!=nil||p["challenge"]!=nil||p["require_login"]==true{return nil,mediaFailure("publish","Reel response rejected or missing",true,ErrDrift)}
 if Int(p["statusCode"])==202{return nil,mediaFailure("publish","Reel processing; inspect Instagram before resolving; no automatic retry",true,ErrDrift)}
 if Str(p["status"])=="fail"||Str(p["status"])=="error"{return nil,mediaFailure("publish","Reel rejected",true,ErrDrift)}
 media:=Obj(p["media"])
 if media==nil{if rows,ok:=p["medias"].([]any);ok&&len(rows)==1{media=Obj(Obj(rows[0])["media_dict"])}}
 if media==nil&&ValidSocialID(Str(p["pk"])){media=p}
 if media==nil{return nil,mediaFailure("publish","Reel media acknowledgement missing",true,ErrDrift)}
 return decodePhotoPublish(Object{"status":"ok","media":media},account)
}
// Caller holds c.mu. Context is fetched before uploads, and never persisted.
func(c *Client) prepareReelContextLocked(ctx context.Context)(publishContext,string,error){
 page,e:=c.request(ctx,"GET","/",nil,map[string]string{"Accept":"text/html,application/xhtml+xml"});if e!=nil{return publishContext{},"",e}
 pc,e:=parsePublishContext(page);if e!=nil{return pc,"",e};sid,e:=publishSessionID();return pc,sid,e
}
func(c *Client) configureReelLocked(ctx context.Context,pc publishContext,sid,id,caption,account string,headers map[string]string)(Object,error){
 c.req++
 for k,v:=range map[string]string{"X-FB-LSD":pc.lsd,"X-IG-D":"www","X-Instagram-AJAX":pc.rollout,"X-Web-Session-ID":sid}{headers[k]=v}
 b,e:=c.request(ctx,"POST","/api/v1/media/configure_to_clips/",cometPublishForm(reelFields(id,caption),pc,c.req,sid),headers)
 if e!=nil{return nil,mediaFailure("publish","Reel configure not confirmed; inspect Instagram",true,e)}
 return decodeReelPublish(b,account)
}
