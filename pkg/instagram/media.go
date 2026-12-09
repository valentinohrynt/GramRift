package instagram

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/binary"
 "errors"
 "fmt"
 "io"
 "mime/multipart"
 "net/http"
 "net/textproto"
 "sort"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)

const MaxMediaSize = 24 << 20
// MediaError contains only sanitized stage and reason metadata, never response bodies.
type MediaError struct{Stage,Reason string;OutcomeUnknown bool;Cause error}
func(e *MediaError) Error()string{return "Media "+e.Stage+": "+e.Reason}
func(e *MediaError) Unwrap()error{return e.Cause}
func mediaFailure(stage,reason string,unknown bool,cause error)error{return &MediaError{stage,reason,unknown,cause}}
func mediaContextID()string{
 var b [4]byte;_,_=rand.Read(b[:]);return strconv.FormatInt((time.Now().UnixMilli()<<21)|int64(binary.BigEndian.Uint32(b[:])&0x1fffff),10)
}
func parseAttachment(b []byte)(string,error){
 raw,e:=Decode(bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte("for (;;);"))));if e!=nil{return "",mediaFailure("upload","response was not valid JSON",false,e)}
 if code:=Int(raw["error"]);code!=0{reason:=fmt.Sprintf("Instagram rejected the attachment (code %d)",code);if code==1357031{reason+="; the web upload endpoint rejected this request"};return "",mediaFailure("upload",reason,false,ErrDrift)}
 payload:=Obj(raw["payload"]);var meta Object
 switch x:=payload["metadata"].(type){case map[string]any:meta=Obj(x["0"]);case []any:if len(x)>0{meta=Obj(x[0])}}
 for _,k:=range []string{"fbid","image_id","video_id","audio_id","gif_id","file_id"}{if v:=Str(meta[k]);ValidThreadID(v){return v,nil}}
 return "",mediaFailure("upload","attachment ID missing from Instagram response",false,ErrDrift)
}
func ExplainMediaError(e error)(stage,reason string,unknown bool){
 var m *MediaError;if errors.As(e,&m){return m.Stage,m.Reason,m.OutcomeUnknown}
 return "preparation","operation could not be prepared",false
}


func MediaType(name string,data []byte,voice bool)(string,error){
 if len(data)==0||len(data)>MaxMediaSize{return "",fmt.Errorf("media must be between 1 byte and 24 MiB")}
 detected:=http.DetectContentType(data)
 ext:=strings.ToLower(filepath.Ext(name))
 switch detected{
 case "image/jpeg","image/png","image/gif","image/webp":
  if voice{return "",fmt.Errorf("voice requires an audio file")};return detected,nil
 case "video/mp4":
  if ext==".m4a"{return "audio/mp4",nil}
  if voice{return "",fmt.Errorf("voice requires M4A audio")};return detected,nil
 case "audio/mpeg","audio/ogg","audio/wave","audio/wav","audio/mp4":
  if voice&&detected!="audio/mp4"{return "",fmt.Errorf("voice requires M4A audio")};return detected,nil
 }
 return "",fmt.Errorf("unsupported media type")
}

// The upload and send are separate operations. Never repeat an ambiguous send.
func(c *Client) upload(ctx context.Context,name string,data []byte,voice bool)(string,error){
 name,data,typ,e:=prepareMedia(name,data,voice);if e!=nil{return "",mediaFailure("preparation",e.Error(),false,e)}
 // The observed Instagram raw web uploader is the primary route for
 // normalized photos and MP4 audio. Keep the existing route for other media.
 if typ=="image/jpeg"||typ=="audio/mp4"{return c.uploadRawWeb(ctx,typ,data,voice)}

 c.mu.Lock();defer c.mu.Unlock()
 if time.Now().Before(c.rateUntil){return "",mediaFailure("preparation","Instagram rate limit is active",false,ErrRate)}
 // Media upload is a separate web service; acquire current page tokens for
 // this explicit action instead of reusing the long-lived inbox cache.
 c.tokens=nil
 if e=c.refreshTokens(ctx);e!=nil{return "",mediaFailure("preparation","could not obtain authenticated page tokens",false,e)}
 s:=c.sessionLocked();t:=c.tokens;c.req++;sum:=0;for _,r:=range t["fb_dtsg"]{sum+=int(r)}
 form:=map[string]string{"av":viewer(s),"__d":"www","__user":"0","__a":"1","__req":strconv.FormatUint(c.req,10),"dpr":"2","__ccg":"MODERATE","__rev":t["__spin_r"],"__comet_req":"7","fb_dtsg":t["fb_dtsg"],"jazoest":"2"+strconv.Itoa(sum),"lsd":t["lsd"],"server_timestamps":"true","upload_id":ID()}
 for _,k:=range []string{"__hs","__spin_r","__spin_b","__spin_t"}{form[k]=t[k]}
 if t["__hs"]==""||t["__spin_r"]==""||t["__spin_t"]==""{return "",mediaFailure("preparation","authenticated upload page metadata incomplete; reconnect or check web protocol",false,ErrDrift)}
 if d:=s.Cookies["dpr"];d!=""{if n,e:=strconv.ParseFloat(d,64);e==nil&&n>=1&&n<=4{form["dpr"]=d}}
 if voice{form["voice_clip"]="true"}
 body,contentType,e:=mercuryBody(form,name,typ,data);if e!=nil{return "",mediaFailure("preparation","could not encode multipart attachment",false,e)}
 r,e:=http.NewRequestWithContext(ctx,"POST",Origin+"/ajax/mercury/upload.php",body);if e!=nil{return "",mediaFailure("preparation","could not build upload request",false,e)}
 h:=map[string]string{"Content-Type":contentType,"User-Agent":s.UserAgent,"Origin":Origin,"Referer":InboxURL,"Accept":"*/*","Accept-Language":"en-US,en;q=0.9","X-IG-App-ID":c.p.AppID,"X-Requested-With":"XMLHttpRequest","X-CSRFToken":s.Cookies["csrftoken"],"X-FB-LSD":t["lsd"],"X-FB-Friendly-Name":"FileMercuryUploadService","X-ASBD-ID":"359341","X-IG-D":"www","X-WebDeviceId":s.Cookies["ig_did"],"X-IG-Max-Touch-Points":"0","Sec-Fetch-Site":"same-origin","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty"}
 for k,v:=range h{if v!=""{r.Header.Set(k,v)}}
 res,e:=c.http.Do(r);if e!=nil{return "",mediaFailure("upload","transport failed before a DM was attempted",false,e)};defer res.Body.Close()
 switch res.StatusCode{case 401,403:return "",mediaFailure("upload",fmt.Sprintf("Instagram HTTP %d; authentication or permission rejected",res.StatusCode),false,ErrAuth);case 429:c.rateUntil=time.Now().Add(5*time.Minute);if sec,e:=strconv.Atoi(res.Header.Get("Retry-After"));e==nil&&sec>0{c.rateUntil=time.Now().Add(time.Duration(sec)*time.Second)};return "",mediaFailure("upload","Instagram HTTP 429; rate limited",false,ErrRate);case 200:default:return "",mediaFailure("upload",fmt.Sprintf("Instagram HTTP %d",res.StatusCode),false,nil)}
 b,e:=io.ReadAll(io.LimitReader(res.Body,2<<20+1));if e!=nil||len(b)>2<<20{return "",mediaFailure("upload","response unavailable or too large",false,e)}
 id,e:=parseAttachment(b);if e!=nil{c.tokens=nil};return id,e
}
// Explicit quoted field and filename match standard browser multipart syntax.
// Stable field ordering makes sanitized request fixtures reproducible.
func mercuryBody(form map[string]string,name,typ string,data []byte)(*bytes.Buffer,string,error){
 var body bytes.Buffer;mw:=multipart.NewWriter(&body)
 keys:=make([]string,0,len(form));for k:=range form{keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys{if e:=mw.WriteField(k,form[k]);e!=nil{return nil,"",e}}
 // Original file names may contain Unicode, control characters or platform paths.
 // A random ASCII name with MIME-derived extension avoids inconsistent parsing.
 ext:=map[string]string{"image/jpeg":".jpg","image/png":".png","image/gif":".gif","image/webp":".webp","video/mp4":".mp4","audio/mp4":".m4a","audio/mpeg":".mp3","audio/ogg":".ogg","audio/wav":".wav","audio/wave":".wav"}[typ]
 if ext==""{return nil,"",fmt.Errorf("unsupported attachment MIME type")}
 _=name
 filename:="attachment-"+strings.ReplaceAll(ID(),"-","")+ext
 hdr:=make(textproto.MIMEHeader);hdr.Set("Content-Disposition",`form-data; name="farr"; filename="`+filename+`"`);hdr.Set("Content-Type",typ)
 part,e:=mw.CreatePart(hdr);if e!=nil{return nil,"",e};if _,e=part.Write(data);e!=nil{return nil,"",e};if e=mw.Close();e!=nil{return nil,"",e};return &body,mw.FormDataContentType(),nil
}
func(c *Client) SendMedia(ctx context.Context,fbid,name string,data []byte,voice bool,reply string)(Object,error){
 if !ValidThreadID(fbid){return nil,mediaFailure("preparation","invalid thread FBID",false,nil)}
 attachment,e:=c.upload(ctx,name,data,voice);if e!=nil{return nil,e}
 return c.sendAttachment(ctx,fbid,attachment,reply,nil,nil)
}
func(c *Client) ForwardMedia(ctx context.Context,source,destination,attachment string,own bool)(Object,error){
 if !ValidThreadID(source)||!ValidThreadID(destination)||!ValidThreadID(attachment){return nil,fmt.Errorf("numeric source, destination and attachment IDs required")}
 return c.sendAttachment(ctx,destination,attachment,"",source,own)
}
func(c *Client) sendAttachment(ctx context.Context,fbid,attachment,reply string,source,own any)(Object,error){
 var quote any;if reply!=""{quote=reply}
 m,e:=c.Query(ctx,c.p.MediaSend,"IGDirectMediaSendMutation",Object{"attachment_fbid":attachment,"reply_to_message_id":quote,"forwarded_from_thread_id":source,"is_forwarded_from_own_message":own,"offline_threading_id":mediaContextID(),"thread_id":fbid});if e!=nil{reason:="Instagram mutation failed or returned an incompatible response";if errors.Is(e,ErrAuth){reason="Instagram authentication or permission rejected"}else if errors.Is(e,ErrRate){reason="Instagram rate limited the operation"};return nil,mediaFailure("send",reason,true,e)}
 out:=Obj(Obj(m["data"])["xig_direct_media_send_with_slide_messaging_response"]);if out==nil||Str(out["message_id"])==""{return nil,mediaFailure("send","Instagram did not return a message ID",true,ErrDrift)};return out,nil
}
func(c *Client) MarkRead(ctx context.Context,thread,message string)(Object,error){
 return c.Query(ctx,c.p.MarkRead,"useIGDMarkThreadAsReadMutation",Object{"data":Object{"item_id":"","message_id":message},"metadata":Object{"ig_thread_igid":thread}})
}
func(c *Client) Mute(ctx context.Context,fbid string,seconds int)(Object,error){
 return c.Query(ctx,c.p.Mute,"IGDInboxInfoMuteToggleOffMsysMutation",Object{"mute_seconds":seconds,"offline_threading_id":strconv.FormatInt(time.Now().UnixNano()>>1,10),"thread_fbid":fbid})
}
