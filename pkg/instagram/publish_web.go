package instagram

import (
 "bytes"
 "context"
 "fmt"
 "image"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
 "unicode/utf16"
)

// PublishPhotoWeb is separate from the Messenger attachment uploader. It uses
// the existing www session and a fixed first-party photo upload destination.
// References: igrapiweb StoriesMixin and proyecto26/instagram-ai-plugin.
func(c *Client) PublishPhotoWeb(ctx context.Context,kind,name,caption string,data []byte)(Object,error){
 if kind!="story"&&kind!="feed"{return nil,mediaFailure("preparation","only photo Story or Feed supported",false,nil)}
 if len([]rune(caption))>2200||kind=="story"&&caption!=""{return nil,mediaFailure("preparation","invalid caption; Story photo captions are not supported",false,nil)}
 _,photo,typ,e:=prepareMedia(name,data,false)
 if e!=nil||typ!="image/jpeg"{return nil,mediaFailure("preparation","valid still image required",false,nil)}
 cfg,_,e:=image.DecodeConfig(bytes.NewReader(photo));if e!=nil{return nil,mediaFailure("preparation","image dimensions unavailable",false,nil)}
 c.mu.Lock();defer c.mu.Unlock()
 if time.Now().Before(c.rateUntil){return nil,mediaFailure("preparation","rate limited",false,ErrRate)}
 s:=c.sessionLocked();if !s.Valid(){return nil,mediaFailure("preparation","session unavailable",false,ErrAuth)}
 // Obtain the observed web document token before any upload.
 if kind=="feed"{
  if e=c.refreshTokens(ctx);e!=nil{return nil,mediaFailure("preparation","Feed web document tokens unavailable",false,e)}
  fresh:=c.sessionLocked();if !fresh.Valid()||fresh.AccountID!=s.AccountID||fresh.Cookies["ds_user_id"]!=s.Cookies["ds_user_id"]{return nil,mediaFailure("preparation","account changed before upload",false,ErrAuth)}
  s=fresh
 }
 uploadID:=strconv.FormatInt(time.Now().UnixMilli(),10)
 headers:=map[string]string{"User-Agent":s.UserAgent,"Origin":Origin,"Referer":Origin+"/","Accept":"*/*","Accept-Language":"en-US,en;q=0.9","Sec-Fetch-Site":"same-origin","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty","X-IG-App-ID":c.p.AppID,"X-ASBD-ID":"359341","X-IG-WWW-Claim":"0","X-CSRFToken":s.Cookies["csrftoken"],"X-Requested-With":"XMLHttpRequest"}
 params:=Object{"media_type":1,"upload_id":uploadID,"upload_media_width":cfg.Width,"upload_media_height":cfg.Height}
 if kind=="feed"{e=c.uploadPublishMediaAtLocked(ctx,uploadID,photo,params,headers,"photo",true)}else{e=c.uploadPublishPhotoLocked(ctx,uploadID,photo,params,headers)}
 if e!=nil{return nil,e}
 fresh:=c.sessionLocked();if fresh.AccountID!=s.AccountID||fresh.Cookies["ds_user_id"]!=s.Cookies["ds_user_id"]||!fresh.Valid(){return nil,mediaFailure("preparation","account changed during upload",false,ErrAuth)}
 headers["X-CSRFToken"]=fresh.Cookies["csrftoken"];headers["Content-Type"]="application/x-www-form-urlencoded"
 path,form:=photoConfigure(kind,uploadID,caption)
 if kind=="feed"{
  form=feedConfigureForm(uploadID,caption,c.tokens["fb_dtsg"])
  headers["X-FB-LSD"]=c.tokens["lsd"]
 }
 b,e:=c.request(ctx,http.MethodPost,path,form,headers)
 if e!=nil{return nil,mediaFailure("publish","publish not confirmed; inspect Instagram before any retry",true,e)}
 return decodeWebPublishResponse(b,s.AccountID)
}

func photoConfigure(kind,uploadID,caption string)(string,url.Values){
 if kind=="story"{return "/api/v1/media/configure_to_story/",url.Values{"source_type":{"library"},"configure_mode":{"1"},"upload_id":{uploadID},"caption":{""}}}
 return "/api/v1/media/configure/",url.Values{"source_type":{"library"},"caption":{caption},"upload_id":{uploadID},"disable_comments":{"0"},"like_and_view_counts_disabled":{"0"},"igtv_share_preview_to_feed":{"1"},"is_unified_video":{"1"},"video_subtitles_enabled":{"0"},"is_meta_only_post":{"0"},"media_share_flow":{"creation_flow"},"share_to_threads":{"false"}}
}
// Feed-only contract observed in the sanitized browser capture. The
// existing Reel and Story forms remain unchanged. The hidden/redacted fields
// are not invented, and publication is never automatically repeated.
func feedConfigureForm(id,caption,dtsg string)url.Values{
 sum:=0;for _,v:=range utf16.Encode([]rune(dtsg)){sum+=int(v)}
 return url.Values{"archive_only":{"false"},"caption":{caption},"disable_comments":{"0"},"fb_dtsg":{dtsg},"jazoest":{"2"+strconv.Itoa(sum)},"like_and_view_counts_disabled":{"0"},"media_share_flow":{"creation_flow"},"source_type":{"library"},"upload_id":{id},"video_subtitles_enabled":{"0"}}
}
// Classify non-JSON replies without logging private HTML or response text.
// An unknown configure result must never be automatically retried.
func decodeWebPublishResponse(b []byte,account string)(Object,error){
 body:=bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte{0xef,0xbb,0xbf}))
 body=bytes.TrimSpace(bytes.TrimPrefix(body,[]byte("for (;;);")))
 raw,e:=Decode(body)
 if e!=nil{
  category:="non-JSON"
  if len(body)==0{category="empty"}else if body[0]=='<'{category="HTML";lower:=bytes.ToLower(body);if bytes.Contains(lower,[]byte("loginform")){category="login HTML"}else if bytes.Contains(lower,[]byte("checkpoint_required"))||bytes.Contains(lower,[]byte("challenge_required")){category="challenge HTML"}}
  return nil,mediaFailure("publish",fmt.Sprintf("configure returned %s (%d bytes); inspect Instagram before retry",category,len(b)),true,ErrDrift)
 }
 // Some async web configure responses wrap the media in payload or a
 // completed medias entry. Do not accept any wrapper carrying an error.
 if raw["error"]!=nil&&Str(raw["error"])!="0"||raw["errors"]!=nil||raw["challenge"]!=nil||raw["require_login"]==true||strings.EqualFold(Str(raw["status"]),"fail")||strings.EqualFold(Str(raw["status"]),"error"){return nil,mediaFailure("publish","configure response contains an error; inspect Instagram",true,ErrDrift)}
 if p:=Obj(raw["payload"]);p!=nil{
  if Int(p["statusCode"])==202{return nil,mediaFailure("publish","Instagram is still processing; inspect before retry",true,ErrDrift)}
  raw=p
 }
 if raw["error"]!=nil&&Str(raw["error"])!="0"||raw["errors"]!=nil||raw["challenge"]!=nil||raw["require_login"]==true||strings.EqualFold(Str(raw["status"]),"fail")||strings.EqualFold(Str(raw["status"]),"error"){return nil,mediaFailure("publish","configure rejected or unconfirmed; inspect Instagram",true,ErrDrift)}
 if Obj(raw["media"])==nil{
  if rows,ok:=raw["medias"].([]any);ok&&len(rows)==1{
   entry:=Obj(rows[0]);status:=strings.ToLower(Str(entry["status"]))
   if status=="completed"||status=="success"||status=="ok"{if media:=Obj(entry["media_dict"]);media!=nil{raw=Object{"status":"ok","media":media}}}
   if status=="pending"{return nil,mediaFailure("publish","Instagram is still processing; inspect before retry",true,ErrDrift)}
  }
 }
 if Str(raw["error"])=="0"{delete(raw,"error")}
 return decodePhotoPublish(raw,account)
}
func decodePhotoPublish(raw Object,account string)(Object,error){
 media:=Obj(raw["media"]);id:=messageString(media["pk"],media["id"])
 owner:=Obj(media["user"]);if owner==nil{owner=Obj(media["owner"])}
 if Str(raw["status"])!="ok"||raw["error"]!=nil||raw["errors"]!=nil||raw["challenge"]!=nil||!ValidSocialID(id)||!storyOwnerMatches(owner,account){
  return nil,mediaFailure("publish","Instagram did not explicitly confirm a matching media ID; inspect before retry",true,ErrDrift)
 }
 if parts:=strings.Split(id,"_");len(parts)==2&&parts[1]!=account{return nil,mediaFailure("publish","published media owner mismatch",true,ErrDrift)}
 out:=Object{"status":"acknowledged","media_id":id,"account_id":account,"verification_required":true}
 if code:=messageString(media["code"],media["shortcode"]);validationPostToken.MatchString(code){out["media_code"]=code}
 return out,nil
}

// Caller holds c.mu. No configure request is made until each upload is acknowledged.
func(c *Client) uploadPublishPhotoLocked(ctx context.Context,uploadID string,photo []byte,params Object,headers map[string]string)error{
 return c.uploadPublishMediaLocked(ctx,uploadID,photo,params,headers,"photo")
}
func(c *Client) uploadPublishMediaLocked(ctx context.Context,uploadID string,data []byte,params Object,headers map[string]string,kind string)error{
 return c.uploadPublishMediaAtLocked(ctx,uploadID,data,params,headers,kind,false)
}
func(c *Client) uploadPublishMediaAtLocked(ctx context.Context,uploadID string,data []byte,params Object,headers map[string]string,kind string,feed bool)error{
 if kind!="photo"&&kind!="video"{return mediaFailure("upload","unsupported media kind",false,nil)}
 entity:="fb_uploader_"+uploadID
 mime:="image/jpeg";if kind=="video"{mime="video/mp4"}
 host:=Origin;separate:=feed||kind=="video"||Int(params["media_type"])==2
 if separate{host="https://i.instagram.com"}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,host+"/rupload_ig"+kind+"/"+entity,bytes.NewReader(data))
 if e!=nil{return mediaFailure("upload","cannot construct photo upload",false,nil)}
 for k,v:=range headers{if v!=""{req.Header.Set(k,v)}}
 for k,v:=range map[string]string{"X-Instagram-Rupload-Params":JSON(params),"X-Entity-Name":entity,"X-Entity-Length":strconv.Itoa(len(data)),"Offset":"0","X-Entity-Type":mime,"Content-Type":mime}{req.Header.Set(k,v)}
 client:=*c.http
 if separate{
  sess:=c.sessionLocked();client.Jar=nil
  for _,k:=range []string{"sessionid","ds_user_id","csrftoken","mid","ig_did","rur","dpr","datr","wd"}{if v:=sess.Cookies[k];v!=""{req.AddCookie(&http.Cookie{Name:k,Value:v})}}
 }
 client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 res,e:=client.Do(req);if e!=nil{return mediaFailure("upload","media upload transport failed; no publish attempted",false,nil)}
 b,e:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1));res.Body.Close()
 if res.StatusCode==429{wait:=5*time.Minute;if n,e:=strconv.Atoi(res.Header.Get("Retry-After"));e==nil&&n>0{wait=time.Duration(n)*time.Second}else if until,e:=http.ParseTime(res.Header.Get("Retry-After"));e==nil&&until.After(time.Now()){wait=time.Until(until)};c.rateUntil=time.Now().Add(wait);return mediaFailure("upload","Instagram rate limited",false,ErrRate)}
 if res.StatusCode==401||res.StatusCode==403||res.StatusCode>=300&&res.StatusCode<400{return mediaFailure("upload","Instagram authentication or permission rejected",false,ErrAuth)}
 if e!=nil||res.StatusCode!=200||len(b)>2<<20{return mediaFailure("upload","photo upload not acknowledged; no publish attempted",false,ErrDrift)}
 raw,e:=Decode(b);if e!=nil||Str(raw["status"])!="ok"||raw["error"]!=nil||raw["errors"]!=nil||raw["challenge"]!=nil||Str(raw["upload_id"])!=uploadID{return mediaFailure("upload","photo upload ID not explicitly acknowledged; no publish attempted",false,ErrDrift)}
 if claim:=res.Header.Get("X-IG-Set-WWW-Claim");claim!=""{headers["X-IG-WWW-Claim"]=claim}
 return nil
}

type PublishPhotoAsset struct{Name string;Data []byte}
func(c *Client) PublishPhotoCarouselWeb(ctx context.Context,caption string,assets []PublishPhotoAsset)(Object,error){
 if len(assets)<2||len(assets)>10||len([]rune(caption))>2200{return nil,mediaFailure("preparation","2–10 photos or MP4 videos and valid caption required",false,nil)}
 type prepared struct{data []byte;width,height,durationMS int}
 items:=make([]prepared,0,len(assets));total:=0
 for _,a:=range assets{
  total+=len(a.Data);if total>MaxMediaSize{return nil,mediaFailure("preparation","carousel exceeds total 24 MiB",false,nil)}
  if http.DetectContentType(a.Data)=="video/mp4"{
   f,e:=parseStoryVideo(a.Data);if e!=nil||f.DurationMS<3000{return nil,mediaFailure("preparation","carousel MP4 must be 3–60 seconds",false,nil)}
   items=append(items,prepared{a.Data,f.Width,f.Height,f.DurationMS});continue
  }
  _,photo,typ,e:=prepareMedia(a.Name,a.Data,false);if e!=nil||typ!="image/jpeg"{return nil,mediaFailure("preparation","valid still images required",false,nil)}
  cfg,_,e:=image.DecodeConfig(bytes.NewReader(photo));if e!=nil{return nil,mediaFailure("preparation","image dimensions unavailable",false,nil)}
  items=append(items,prepared{photo,cfg.Width,cfg.Height,0})
 }
 c.mu.Lock();defer c.mu.Unlock()
 if time.Now().Before(c.rateUntil){return nil,mediaFailure("preparation","rate limited",false,ErrRate)}
 sess:=c.sessionLocked();if !sess.Valid(){return nil,mediaFailure("preparation","session unavailable",false,ErrAuth)}
 headers:=map[string]string{"User-Agent":sess.UserAgent,"Origin":Origin,"Referer":Origin+"/","Accept":"*/*","Accept-Language":"en-US,en;q=0.9","Sec-Fetch-Site":"same-origin","Sec-Fetch-Mode":"cors","Sec-Fetch-Dest":"empty","X-IG-App-ID":c.p.AppID,"X-ASBD-ID":"359341","X-IG-WWW-Claim":"0","X-CSRFToken":sess.Cookies["csrftoken"],"X-Requested-With":"XMLHttpRequest"}
 base:=time.Now().UnixMilli();children:=make([]Object,0,len(items))
 for i,item:=range items{
  fresh:=c.sessionLocked();if !fresh.Valid()||fresh.AccountID!=sess.AccountID||fresh.Cookies["ds_user_id"]!=sess.Cookies["ds_user_id"]{return nil,mediaFailure("preparation","account changed during upload",false,ErrAuth)}
  headers["X-CSRFToken"]=fresh.Cookies["csrftoken"]
  id:=strconv.FormatInt(base+int64(i),10)
  params:=Object{"media_type":1,"upload_id":id,"upload_media_width":item.width,"upload_media_height":item.height,"is_sidecar":"1"}
  if item.durationMS>0{
   params=Object{"client-passthrough":"1","is_clips_video":"0","is_sidecar":"1","is_unified_video":"0","media_type":2,"for_album":false,"video_format":"","upload_id":id,"upload_media_duration_ms":item.durationMS,"upload_media_width":item.width,"upload_media_height":item.height,"video_transform":nil,"extract_cover_frame":"1"}
   if e:=c.uploadPublishMediaLocked(ctx,id,item.data,params,headers,"video");e!=nil{return nil,e}
  }else if e:=c.uploadPublishPhotoLocked(ctx,id,item.data,params,headers);e!=nil{return nil,e}
  children=append(children,Object{"upload_id":id})
 }
 fresh:=c.sessionLocked();if !fresh.Valid()||fresh.AccountID!=sess.AccountID||fresh.Cookies["ds_user_id"]!=sess.Cookies["ds_user_id"]{return nil,mediaFailure("preparation","account changed during upload",false,ErrAuth)}
 headers["X-CSRFToken"]=fresh.Cookies["csrftoken"];headers["Content-Type"]="application/json"
 body:=carouselConfigure(children,strconv.FormatInt(base+int64(len(items)),10),caption)
 b,e:=c.requestBody(ctx,http.MethodPost,"/api/v1/media/configure_sidecar/",strings.NewReader(JSON(body)),headers)
 if e!=nil{return nil,mediaFailure("publish","carousel publication not confirmed; inspect Instagram before retry",true,e)}
 return decodeWebPublishResponse(b,sess.AccountID)
}
func carouselConfigure(children []Object,id,caption string)Object{
 return Object{"archive_only":false,"caption":caption,"children_metadata":children,"client_sidecar_id":id,"disable_comments":"0","like_and_view_counts_disabled":false,"source_type":"library"}
}
