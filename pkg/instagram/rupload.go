package instagram

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
)

const rawUploadOrigin = "https://rupload.instagram.com"

// uploadRawWeb implements the observed Instagram browser raw-byte attachment
// request for still photos and MP4 audio. No alternative identity, redirect,
// arbitrary destination, or automatic fallback following rejection is allowed.
func (c *Client) uploadRawWeb(ctx context.Context, typ string, data []byte, voice bool) (string,error) {
 namespace,ext:="messenger_image",".jpg"
 if typ=="audio/mp4"{namespace,ext="messenger_audio",".m4a"}else if typ!="image/jpeg"||voice{return "",mediaFailure("preparation","unsupported raw upload media type",false,nil)}
 if len(data)==0||len(data)>MaxMediaSize{return "",mediaFailure("preparation","invalid raw upload size",false,nil)}
 c.mu.Lock();defer c.mu.Unlock()
 if time.Now().Before(c.rateUntil){return "",mediaFailure("preparation","Instagram rate limit is active",false,ErrRate)}
 c.tokens=nil
 if e:=c.refreshTokens(ctx);e!=nil{return "",mediaFailure("preparation","could not obtain authenticated upload page tokens",false,e)}
 s:=c.sessionLocked()
 if !s.Valid(){return "",mediaFailure("preparation","Instagram session unavailable; validate login",false,ErrAuth)}
 t:=c.tokens
 if t["__hs"]==""||t["__spin_r"]==""||t["__spin_t"]==""{return "",mediaFailure("preparation","authenticated upload page metadata incomplete",false,ErrDrift)}
 c.req++
 sum:=0;for _,v:=range t["fb_dtsg"]{sum+=int(v)}
 dpr:="2";if d:=s.Cookies["dpr"];d!=""{if n,e:=strconv.ParseFloat(d,64);e==nil&&n>=1&&n<=4{dpr=d}}
 q:=url.Values{
  "__user":{"0"},"__a":{"1"},"__d":{"www"},"__req":{strconv.FormatUint(c.req,36)},
  "__hs":{t["__hs"]},"dpr":{dpr},"__ccg":{"MODERATE"},"__rev":{t["__spin_r"]},
  "__comet_req":{"7"},"__jssesw":{"1"},"fb_dtsg":{t["fb_dtsg"]},
  "jazoest":{"2"+strconv.Itoa(sum)},"lsd":{t["lsd"]},
  "__spin_r":{t["__spin_r"]},"__spin_b":{t["__spin_b"]},"__spin_t":{t["__spin_t"]},
 }
 sessionID:=ID()
 endpoint:=rawUploadOrigin+"/"+namespace+"/"+sessionID+"?"+q.Encode()
 r,e:=http.NewRequestWithContext(ctx,http.MethodPost,endpoint,bytes.NewReader(data))
 if e!=nil{return "",mediaFailure("preparation","could not construct raw upload request",false,e)}
 // The browser session jar is scoped to www.instagram.com. Send only the
 // existing Instagram session cookies to this fixed first-party upload host.
 // Never forward credentials to a redirect or persist subdomain cookies here.
 for _,k:=range []string{"sessionid","ds_user_id","csrftoken","mid","ig_did","rur","dpr","datr","wd"}{
  if v:=s.Cookies[k];v!=""{r.AddCookie(&http.Cookie{Name:k,Value:v})}
 }
 headers:=map[string]string{
  "User-Agent":s.UserAgent,"Origin":Origin,"Referer":Origin+"/",
  "Accept":"*/*","Accept-Language":"en-US,en;q=0.9","DPR":dpr,
  "Sec-Fetch-Site":"same-site","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty",
  "X-IG-D":"www","IG-U-DS-User-ID":s.AccountID,"Offset":"0",
  "X-Entity-Length":strconv.Itoa(len(data)),"X-Entity-Name":"attachment-"+sessionID+ext,
  "X-Entity-Type":typ,"Content-Type":"application/octet-stream",
 }
 if namespace=="messenger_image"{headers["image_type"]="FILE_ATTACHMENT"}else if voice{headers["audio_type"]="fb_voice_message"}else{headers["audio_type"]="FILE_ATTACHMENT"}
 for k,v:=range headers{if v!=""{r.Header.Set(k,v)}}
 // The request URL includes private page tokens. Do not log request errors
 // verbatim; http.Client errors can contain the entire URL.
 client:=*c.http
 client.Jar=nil
 client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 res,e:=client.Do(r)
 if e!=nil{return "",mediaFailure("upload","raw web upload transport failed; no DM attempted",false,nil)}
 defer res.Body.Close()
 switch res.StatusCode{
 case http.StatusUnauthorized,http.StatusForbidden:
  return "",mediaFailure("upload",fmt.Sprintf("raw web upload HTTP %d; authentication or permission rejected",res.StatusCode),false,ErrAuth)
 case http.StatusTooManyRequests:
  wait:=5*time.Minute
  if n,e:=strconv.Atoi(res.Header.Get("Retry-After"));e==nil&&n>0{wait=time.Duration(n)*time.Second}else if until,e:=http.ParseTime(res.Header.Get("Retry-After"));e==nil&&until.After(time.Now()){wait=time.Until(until)}
  c.rateUntil=time.Now().Add(wait)
  return "",mediaFailure("upload","raw web upload HTTP 429; rate limited",false,ErrRate)
 case http.StatusOK:
 default:return "",mediaFailure("upload",fmt.Sprintf("raw web upload HTTP %d",res.StatusCode),false,ErrDrift)
 }
 b,e:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1))
 if e!=nil||len(b)>2<<20{return "",mediaFailure("upload","raw web upload response unavailable or too large",false,nil)}
 id,e:=parseRawUpload(b)
 if e!=nil{c.tokens=nil}
 return id,e
}

func parseRawUpload(b []byte)(string,error){
 raw,e:=Decode(bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte("for (;;);"))))
 if e!=nil{return "",mediaFailure("upload","raw web upload response was not valid JSON",false,ErrDrift)}
 if code:=Int(raw["error"]);code!=0{return "",mediaFailure("upload",fmt.Sprintf("raw web upload rejected (code %d)",code),false,ErrDrift)}
 if raw["error"]!=nil&&Str(raw["error"])!="0"{return "",mediaFailure("upload","raw web upload returned an error",false,ErrDrift)}
 if status:=Str(raw["status"]);strings.EqualFold(status,"fail")||strings.EqualFold(status,"error"){return "",mediaFailure("upload","raw web upload rejected the attachment",false,ErrDrift)}
 id:=Str(raw["media_id"])
 if !ValidThreadID(id)||strings.Trim(id,"0")==""{return "",mediaFailure("upload","raw web upload did not return a valid media ID",false,ErrDrift)}
 return id,nil
}
