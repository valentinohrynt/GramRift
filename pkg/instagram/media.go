package instagram

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "mime"
 "mime/multipart"
 "net/http"
 "net/textproto"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)

const MaxMediaSize = 24 << 20

func MediaType(name string,data []byte,voice bool)(string,error){
 if len(data)==0||len(data)>MaxMediaSize{return "",fmt.Errorf("media must be between 1 byte and 24 MiB")}
 detected:=http.DetectContentType(data)
 ext:=strings.ToLower(filepath.Ext(name))
 switch detected{
 case "image/jpeg","image/png","image/gif","image/webp":
  if voice{return "",fmt.Errorf("voice requires an audio file")};return detected,nil
 case "video/mp4":
  if voice&&ext==".m4a"{return "audio/mp4",nil}
  if voice{return "",fmt.Errorf("voice requires M4A audio")};return detected,nil
 case "audio/mpeg","audio/ogg","audio/wave","audio/wav","audio/mp4":
  if voice&&detected!="audio/mp4"{return "",fmt.Errorf("voice requires M4A audio")};return detected,nil
 }
 return "",fmt.Errorf("unsupported media type")
}

// The upload and send are separate operations. Never repeat an ambiguous send.
func(c *Client) upload(ctx context.Context,name string,data []byte,voice bool)(string,error){
 typ,e:=MediaType(name,data,voice);if e!=nil{return "",e}
 c.mu.Lock();defer c.mu.Unlock()
 if e=c.refreshTokens(ctx);e!=nil{return "",e}
 if time.Now().Before(c.rateUntil){return "",ErrRate}
 s:=c.sessionLocked();t:=c.tokens;c.req++;sum:=0;for _,r:=range t["fb_dtsg"]{sum+=int(r)}
 form:=map[string]string{"av":viewer(s),"__d":"www","__user":"0","__a":"1","__req":strconv.FormatUint(c.req,36),"dpr":"1","__ccg":"MODERATE","__rev":t["__spin_r"],"__comet_req":"7","fb_dtsg":t["fb_dtsg"],"jazoest":"2"+strconv.Itoa(sum),"lsd":t["lsd"],"server_timestamps":"true","upload_id":ID()}
 for _,k:=range []string{"__hs","__spin_r","__spin_b","__spin_t"}{form[k]=t[k]}
 if voice{form["voice_clip"]="true"}
 var body bytes.Buffer;mw:=multipart.NewWriter(&body)
 for k,v:=range form{if e=mw.WriteField(k,v);e!=nil{return "",e}}
 hdr:=make(textproto.MIMEHeader);hdr.Set("Content-Disposition",mime.FormatMediaType("form-data",map[string]string{"name":"farr","filename":filepath.Base(name)}));hdr.Set("Content-Type",typ)
 part,e:=mw.CreatePart(hdr);if e!=nil{return "",e};if _,e=part.Write(data);e!=nil{return "",e};if e=mw.Close();e!=nil{return "",e}
 r,e:=http.NewRequestWithContext(ctx,"POST",Origin+"/ajax/mercury/upload.php",&body);if e!=nil{return "",e}
 h:=map[string]string{"Content-Type":mw.FormDataContentType(),"User-Agent":s.UserAgent,"Origin":Origin,"Referer":InboxURL,"Accept":"*/*","X-IG-App-ID":c.p.AppID,"X-Requested-With":"XMLHttpRequest","X-CSRFToken":s.Cookies["csrftoken"],"X-FB-LSD":t["lsd"],"X-FB-Friendly-Name":"FileMercuryUploadService","X-ASBD-ID":"359341"}
 for k,v:=range h{r.Header.Set(k,v)}
 res,e:=c.http.Do(r);if e!=nil{return "",fmt.Errorf("media upload transport failed")};defer res.Body.Close()
 switch res.StatusCode{case 401,403:return "",ErrAuth;case 429:c.rateUntil=time.Now().Add(5*time.Minute);if sec,e:=strconv.Atoi(res.Header.Get("Retry-After"));e==nil&&sec>0{c.rateUntil=time.Now().Add(time.Duration(sec)*time.Second)};return "",ErrRate;case 200:default:return "",fmt.Errorf("media upload HTTP %d",res.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(res.Body,2<<20+1));if e!=nil||len(b)>2<<20{return "",fmt.Errorf("media upload response unavailable")}
 raw,e:=Decode(bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte("for (;;);"))));if e!=nil{return "",e}
 if raw["error"]!=nil&&Int(raw["error"])!=0{return "",ErrDrift}
 meta:=Obj(Obj(Obj(raw["payload"])["metadata"])["0"])
 for _,k:=range []string{"fbid","image_id","video_id","audio_id","gif_id","file_id"}{if v:=Str(meta[k]);v!=""{return v,nil}}
 return "",fmt.Errorf("%w: missing attachment ID",ErrDrift)
}
func(c *Client) SendMedia(ctx context.Context,fbid,name string,data []byte,voice bool,reply string)(Object,error){
 attachment,e:=c.upload(ctx,name,data,voice);if e!=nil{return nil,e}
 return c.sendAttachment(ctx,fbid,attachment,reply,nil,nil)
}
func(c *Client) ForwardMedia(ctx context.Context,source,destination,attachment string,own bool)(Object,error){
 if !ValidThreadID(source)||!ValidThreadID(destination)||!ValidThreadID(attachment){return nil,fmt.Errorf("numeric source, destination and attachment IDs required")}
 return c.sendAttachment(ctx,destination,attachment,"",source,own)
}
func(c *Client) sendAttachment(ctx context.Context,fbid,attachment,reply string,source,own any)(Object,error){
 var quote any;if reply!=""{quote=reply}
 m,e:=c.Query(ctx,c.p.MediaSend,"IGDirectMediaSendMutation",Object{"attachment_fbid":attachment,"reply_to_message_id":quote,"forwarded_from_thread_id":source,"is_forwarded_from_own_message":own,"offline_threading_id":strconv.FormatInt(time.Now().UnixNano()>>1,10),"thread_id":fbid});if e!=nil{return nil,e}
 out:=Obj(Obj(m["data"])["xig_direct_media_send_with_slide_messaging_response"]);if out==nil||Str(out["message_id"])==""{return nil,fmt.Errorf("%w: media send confirmation missing; check chat before retrying",ErrDrift)};return out,nil
}
func(c *Client) MarkRead(ctx context.Context,thread,message string)(Object,error){
 return c.Query(ctx,c.p.MarkRead,"useIGDMarkThreadAsReadMutation",Object{"data":Object{"item_id":"","message_id":message},"metadata":Object{"ig_thread_igid":thread}})
}
func(c *Client) Mute(ctx context.Context,fbid string,seconds int)(Object,error){
 return c.Query(ctx,c.p.Mute,"IGDInboxInfoMuteToggleOffMsysMutation",Object{"mute_seconds":seconds,"offline_threading_id":strconv.FormatInt(time.Now().UnixNano()>>1,10),"thread_fbid":fbid})
}
