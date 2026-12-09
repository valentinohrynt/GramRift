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
 uploadID:=strconv.FormatInt(time.Now().UnixMilli(),10)
 entity:="fb_uploader_"+uploadID
 headers:=map[string]string{"User-Agent":s.UserAgent,"Origin":Origin,"Referer":Origin+"/","Accept":"application/json","X-IG-App-ID":c.p.AppID,"X-ASBD-ID":"359341","X-IG-WWW-Claim":"0","X-CSRFToken":s.Cookies["csrftoken"],"X-Requested-With":"XMLHttpRequest"}
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,Origin+"/rupload_igphoto/"+entity,bytes.NewReader(photo))
 if e!=nil{return nil,mediaFailure("upload","cannot construct photo upload",false,nil)}
 for k,v:=range headers{if v!=""{req.Header.Set(k,v)}}
 for k,v:=range map[string]string{"X-Instagram-Rupload-Params":JSON(Object{"media_type":1,"upload_id":uploadID,"upload_media_width":cfg.Width,"upload_media_height":cfg.Height}),"X-Entity-Name":entity,"X-Entity-Length":strconv.Itoa(len(photo)),"Offset":"0","X-Entity-Type":"image/jpeg","Content-Type":"image/jpeg"}{req.Header.Set(k,v)}
 res,e:=c.http.Do(req);if e!=nil{return nil,mediaFailure("upload","photo upload transport failed; no publish attempted",false,nil)}
 b,e:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1));res.Body.Close()
 if res.StatusCode==429{wait:=5*time.Minute;if n,e:=strconv.Atoi(res.Header.Get("Retry-After"));e==nil&&n>0{wait=time.Duration(n)*time.Second}else if until,e:=http.ParseTime(res.Header.Get("Retry-After"));e==nil&&until.After(time.Now()){wait=time.Until(until)};c.rateUntil=time.Now().Add(wait);return nil,mediaFailure("upload","Instagram rate limited",false,ErrRate)}
 if res.StatusCode==401||res.StatusCode==403||res.StatusCode>=300&&res.StatusCode<400{return nil,mediaFailure("upload","Instagram authentication or permission rejected",false,ErrAuth)}
 if e!=nil||res.StatusCode!=200||len(b)>2<<20{return nil,mediaFailure("upload","photo upload not acknowledged; no publish attempted",false,ErrDrift)}
 raw,e:=Decode(b);if e!=nil||Str(raw["status"])!="ok"||raw["error"]!=nil||raw["errors"]!=nil||raw["challenge"]!=nil||Str(raw["upload_id"])!=uploadID{return nil,mediaFailure("upload","photo upload ID not explicitly acknowledged; no publish attempted",false,ErrDrift)}
 if claim:=res.Header.Get("X-IG-Set-WWW-Claim");claim!=""{headers["X-IG-WWW-Claim"]=claim}
 fresh:=c.sessionLocked();if fresh.AccountID!=s.AccountID||fresh.Cookies["ds_user_id"]!=s.Cookies["ds_user_id"]||!fresh.Valid(){return nil,mediaFailure("preparation","account changed during upload",false,ErrAuth)}
 headers["X-CSRFToken"]=fresh.Cookies["csrftoken"];headers["Content-Type"]="application/x-www-form-urlencoded"
 path,form:=photoConfigure(kind,uploadID,caption)
 b,e=c.request(ctx,http.MethodPost,path,form,headers)
 if e!=nil{return nil,mediaFailure("publish","publish not confirmed; inspect Instagram before any retry",true,e)}
 raw,e=Decode(bytes.TrimSpace(bytes.TrimPrefix(bytes.TrimSpace(b),[]byte("for (;;);"))))
 if e!=nil{return nil,mediaFailure("publish","invalid publish response; inspect Instagram",true,ErrDrift)}
 return decodePhotoPublish(raw,s.AccountID)
}

func photoConfigure(kind,uploadID,caption string)(string,url.Values){
 if kind=="story"{return "/api/v1/media/configure_to_story/",url.Values{"source_type":{"library"},"configure_mode":{"1"},"upload_id":{uploadID},"caption":{""}}}
 return "/api/v1/media/configure/",url.Values{"source_type":{"library"},"caption":{caption},"upload_id":{uploadID},"disable_comments":{"0"},"like_and_view_counts_disabled":{"0"},"igtv_share_preview_to_feed":{"1"},"is_unified_video":{"1"},"video_subtitles_enabled":{"0"},"is_meta_only_post":{"0"},"media_share_flow":{"creation_flow"},"share_to_threads":{"false"}}
}
func decodePhotoPublish(raw Object,account string)(Object,error){
 media:=Obj(raw["media"]);id:=messageString(media["pk"],media["id"])
 owner:=Obj(media["user"]);if owner==nil{owner=Obj(media["owner"])}
 if Str(raw["status"])!="ok"||raw["error"]!=nil||raw["errors"]!=nil||raw["challenge"]!=nil||!ValidSocialID(id)||!storyOwnerMatches(owner,account){
  return nil,mediaFailure("publish","Instagram did not explicitly confirm a matching media ID; inspect before retry",true,ErrDrift)
 }
 if parts:=strings.Split(id,"_");len(parts)==2&&parts[1]!=account{return nil,mediaFailure("publish","published media owner mismatch",true,ErrDrift)}
 return Object{"status":"acknowledged","media_id":id,"account_id":account,"verification_required":true},nil
}
