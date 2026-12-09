package instagram

import (
 "bytes"
 "context"
 "encoding/binary"
 "errors"
 "image"
 "net/http"
 "strconv"
 "time"
)

type storyVideoFacts struct{Width,Height,DurationMS int}
type mp4Box struct{kind string;data []byte}

func mp4Children(data []byte)([]mp4Box,error){
 out:=[]mp4Box{}
 for len(data)>0{
  if len(data)<8||len(out)>=20000{return nil,errors.New("invalid MP4 box structure")}
  size:=uint64(binary.BigEndian.Uint32(data[:4]));header:=uint64(8)
  if size==1{if len(data)<16{return nil,errors.New("invalid extended box")};size=binary.BigEndian.Uint64(data[8:16]);header=16}else if size==0{size=uint64(len(data))}
  if size<header||size>uint64(len(data)){return nil,errors.New("invalid MP4 box size")}
  out=append(out,mp4Box{string(data[4:8]),data[header:size]});data=data[size:]
 }
 return out,nil
}
func mp4Find(boxes []mp4Box,kind string)[]byte{for _,b:=range boxes{if b.kind==kind{return b.data}};return nil}
func parseStoryVideo(data []byte)(storyVideoFacts,error){
 var f storyVideoFacts
 if len(data)==0||len(data)>MaxMediaSize||http.DetectContentType(data)!="video/mp4"{return f,errors.New("MP4 video required")}
 roots,e:=mp4Children(data);if e!=nil{return f,e}
 moov:=mp4Find(roots,"moov");if moov==nil{return f,errors.New("MP4 movie metadata missing")}
 boxes,e:=mp4Children(moov);if e!=nil{return f,e}
 mvhd:=mp4Find(boxes,"mvhd");if len(mvhd)<20{return f,errors.New("MP4 duration missing")}
 var scale uint32;var duration uint64
 switch mvhd[0]{case 0:scale=binary.BigEndian.Uint32(mvhd[12:16]);duration=uint64(binary.BigEndian.Uint32(mvhd[16:20]));case 1:if len(mvhd)<32{return f,errors.New("MP4 duration missing")};scale=binary.BigEndian.Uint32(mvhd[20:24]);duration=binary.BigEndian.Uint64(mvhd[24:32]);default:return f,errors.New("unsupported MP4 header")}
 if scale==0||duration<uint64(scale)||duration>60*uint64(scale){return f,errors.New("Story video must be 1–60 seconds")}
 f.DurationMS=int(duration*1000/uint64(scale))
 for _,b:=range boxes{
  if b.kind!="trak"{continue}
  tr,e:=mp4Children(b.data);if e!=nil{return f,e};md,e:=mp4Children(mp4Find(tr,"mdia"));if e!=nil{return f,e}
  handler:=mp4Find(md,"hdlr");if len(handler)<12||string(handler[8:12])!="vide"{continue}
  tkhd:=mp4Find(tr,"tkhd");if len(tkhd)<84{return f,errors.New("video dimensions missing")}
  f.Width=int(binary.BigEndian.Uint32(tkhd[len(tkhd)-8:len(tkhd)-4])>>16);f.Height=int(binary.BigEndian.Uint32(tkhd[len(tkhd)-4:])>>16)
  if f.Width<16||f.Height<16||f.Width>4096||f.Height>4096{return f,errors.New("unsupported video dimensions")}
  return f,nil
 }
 return f,errors.New("MP4 video track missing")
}

func(c *Client) PublishVideoStoryWeb(ctx context.Context,data []byte,coverName string,cover []byte)(Object,error){
 return c.publishVideoWeb(ctx,"story-video","",data,coverName,cover)
}
func(c *Client) PublishReelWeb(ctx context.Context,caption string,data []byte,coverName string,cover []byte)(Object,error){
 return c.publishVideoWeb(ctx,"reel",caption,data,coverName,cover)
}
func(c *Client) publishVideoWeb(ctx context.Context,kind,caption string,data []byte,coverName string,cover []byte)(Object,error){
 if len([]rune(caption))>2200{return nil,mediaFailure("preparation","caption exceeds 2200 characters",false,nil)}
 facts,e:=parseStoryVideo(data);if e!=nil{return nil,mediaFailure("preparation",e.Error(),false,nil)}
 if kind=="story-video"{cover=nil;coverName=""}
 if len(data)+len(cover)>MaxMediaSize{return nil,mediaFailure("preparation","video and cover exceed total 24 MiB",false,nil)}
 var photo []byte;var cfg image.Config
 // Story videos need no separate thumbnail: request frame extraction.
 // Keep the cover mandatory for Reels. Older scheduled Story jobs may
 // still carry a cover, which is intentionally ignored.
 if kind=="reel"{
  var typ string
  _,photo,typ,e=prepareMedia(coverName,cover,false);if e!=nil||typ!="image/jpeg"{return nil,mediaFailure("preparation","valid Reel cover photo required",false,nil)}
  cfg,_,e=image.DecodeConfig(bytes.NewReader(photo));if e!=nil{return nil,mediaFailure("preparation","cover dimensions unavailable",false,nil)}
 }
 c.mu.Lock();defer c.mu.Unlock()
 if time.Now().Before(c.rateUntil){return nil,mediaFailure("preparation","rate limited",false,ErrRate)}
 sess:=c.sessionLocked();if !sess.Valid(){return nil,mediaFailure("preparation","session unavailable",false,ErrAuth)}
 headers:=map[string]string{"User-Agent":sess.UserAgent,"Origin":Origin,"Referer":Origin+"/","Accept":"application/json","X-IG-App-ID":c.p.AppID,"X-ASBD-ID":"359341","X-IG-WWW-Claim":"0","X-CSRFToken":sess.Cookies["csrftoken"],"X-Requested-With":"XMLHttpRequest"}
 var pc publishContext;var sid string
 if kind=="reel"{pc,sid,e=c.prepareReelContextLocked(ctx);if e!=nil{return nil,mediaFailure("preparation","web Reel composer context unavailable",false,e)}}
 id:=strconv.FormatInt(time.Now().UnixMilli(),10)
 params:=Object{"client-passthrough":"1","is_clips_video":"0","is_sidecar":"0","is_unified_video":"0","media_type":2,"for_album":false,"video_format":"","upload_id":id,"upload_media_duration_ms":facts.DurationMS,"upload_media_width":facts.Width,"upload_media_height":facts.Height,"video_transform":nil,"extract_cover_frame":"1"}
 if kind=="reel"{params["is_clips_video"]="1"}
 if e=c.uploadPublishMediaLocked(ctx,id,data,params,headers,"video");e!=nil{return nil,e}
 fresh:=c.sessionLocked();if !fresh.Valid()||fresh.AccountID!=sess.AccountID||fresh.Cookies["ds_user_id"]!=sess.Cookies["ds_user_id"]{return nil,mediaFailure("preparation","account changed during upload",false,ErrAuth)}
 headers["X-CSRFToken"]=fresh.Cookies["csrftoken"]
 if kind=="reel"{
 if e=c.uploadPublishMediaLocked(ctx,id,photo,Object{"media_type":2,"upload_id":id,"upload_media_width":cfg.Width,"upload_media_height":cfg.Height},headers,"photo");e!=nil{return nil,e}
 }
 fresh=c.sessionLocked();if !fresh.Valid()||fresh.AccountID!=sess.AccountID||fresh.Cookies["ds_user_id"]!=sess.Cookies["ds_user_id"]{return nil,mediaFailure("preparation","account changed during upload",false,ErrAuth)}
 headers["X-CSRFToken"]=fresh.Cookies["csrftoken"];headers["Content-Type"]="application/x-www-form-urlencoded"
 if kind=="reel"{return c.configureReelLocked(ctx,pc,sid,id,caption,sess.AccountID,headers)}
 path,form:=photoConfigure("story",id,"")
 b,e:=c.request(ctx,http.MethodPost,path,form,headers);if e!=nil{return nil,mediaFailure("publish","video Story not confirmed; inspect Instagram",true,e)}
 return decodeWebPublishResponse(b,sess.AccountID)
}
