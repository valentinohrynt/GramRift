package instagram

import (
 "bytes"
 "context"
 "errors"
 "image"
 "image/jpeg"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "testing"
)

const rawUploadPageFixture = "\"DTSGInitialData\",[],{\"token\":\"fixture-dtsg\"},\"LSD\",[],{\"token\":\"fixture-lsd\"},\"haste_session\":\"fixture-hs\",\"__spin_r\":123,\"__spin_b\":\"trunk\",\"__spin_t\":1234"
func withUploadCookies(c *Client){
 u,_:=url.Parse(Origin)
 c.http.Jar.SetCookies(u,[]*http.Cookie{{Name:"ds_user_id",Value:"1",Path:"/",Secure:true},{Name:"sessionid",Value:"fixture-session",Path:"/",Secure:true},{Name:"csrftoken",Value:"fixture-csrf",Path:"/",Secure:true}})
}

func TestRawWebUploadThenSend(t *testing.T){
 var photo bytes.Buffer
 if e:=jpeg.Encode(&photo,image.NewRGBA(image.Rect(0,0,4,4)),nil);e!=nil{t.Fatal(e)}
 // MP4 file type box, sufficient for MIME detection (not an actual recording).
 audio:=[]byte{0,0,0,24,'f','t','y','p','M','4','A',' ',0,0,0,0,'M','4','A',' ','i','s','o','m'}
 for _,tc:=range []struct{name,mime,namespace,kind,value string;data []byte;voice bool}{
  {"photo.jpg","image/jpeg","messenger_image","image_type","FILE_ATTACHMENT",photo.Bytes(),false},
  {"voice.m4a","audio/mp4","messenger_audio","audio_type","fb_voice_message",audio,true},
 }{
  t.Run(tc.name,func(t *testing.T){
   calls:=0
   c:=testWebClient(t,func(r *http.Request)(*http.Response,error){
    calls++
    switch calls{
    case 1:
     if r.URL.Host!="www.instagram.com"||r.URL.Path!="/direct/inbox/"{t.Fatal("unexpected token request")}
     return response(r,200,rawUploadPageFixture),nil
    case 2:
     if r.URL.Host!="rupload.instagram.com"||!strings.HasPrefix(r.URL.Path,"/"+tc.namespace+"/"){t.Fatal("unexpected raw upload endpoint")}
     if r.URL.Query().Get("fb_dtsg")!="fixture-dtsg"||r.URL.Query().Get("__jssesw")!="1"||r.Header.Get("X-Entity-Type")!=tc.mime||r.Header.Get(tc.kind)!=tc.value||r.Header.Get("IG-U-DS-User-ID")!="1"{t.Fatal("incorrect upload metadata")}
     cookie,e:=r.Cookie("sessionid");if e!=nil||cookie.Value!="fixture-session"{t.Fatal("missing authorized cookie")}
     b,e:=io.ReadAll(r.Body);if e!=nil||len(b)==0||r.Header.Get("X-Entity-Length")!=strconv.Itoa(len(b)){t.Fatal("invalid body length")}
     if tc.voice&&!bytes.Equal(b,tc.data){t.Fatal("audio bytes changed")}
     if !tc.voice{if _,e:=jpeg.Decode(bytes.NewReader(b));e!=nil{t.Fatal("invalid normalized JPEG")}}
     return response(r,200,`{"media_id":9007199254740993}`),nil
    case 3:
     if r.URL.Host!="www.instagram.com"||r.URL.Path!="/api/graphql"{t.Fatal("unexpected send endpoint")}
     if e:=r.ParseForm();e!=nil{t.Fatal(e)}
     vars,e:=Decode([]byte(r.Form.Get("variables")));if e!=nil||Str(vars["attachment_fbid"])!="9007199254740993"||Str(vars["thread_id"])!="123"{t.Fatal("invalid send variables")}
     return response(r,200,`{"data":{"xig_direct_media_send_with_slide_messaging_response":{"message_id":"mid.test"}}}`),nil
    default:t.Fatal("unexpected retry");return nil,nil
    }
   })
   withUploadCookies(c)
   v,e:=c.SendMedia(context.Background(),"123",tc.name,tc.data,tc.voice,"")
   if e!=nil||Str(v["message_id"])!="mid.test"||calls!=3{t.Fatal(v,e,calls)}
  })
 }
}

func TestRawUploadRejectionDoesNotSendOrFallback(t *testing.T){
 for _,status:=range []int{302,403,429,200}{
  calls:=0
  c:=testWebClient(t,func(r *http.Request)(*http.Response,error){
   calls++
   if calls==1{return response(r,200,rawUploadPageFixture),nil}
   if calls!=2||r.URL.Host!="rupload.instagram.com"{t.Fatal("unexpected fallback or send")}
   res:=response(r,status,`{"error":1357031,"debug_info":{"message":"private response"}}`)
   if status==302{res.Header.Set("Location","https://example.invalid/")}
   return res,nil
  })
  withUploadCookies(c)
  _,e:=c.uploadRawWeb(context.Background(),"image/jpeg",[]byte("fixture"),false)
  stage,reason,unknown:=ExplainMediaError(e)
  if e==nil||stage!="upload"||unknown||calls!=2||strings.Contains(reason,"private response"){t.Fatal(status,e,calls)}
  if status==429&&!errors.Is(e,ErrRate){t.Fatal("rate limit not preserved")}
 }
}

func TestRawUploadResponse(t *testing.T){
 id,e:=parseRawUpload([]byte(`{"media_id":"9007199254740993"}`));if e!=nil||id!="9007199254740993"{t.Fatal(id,e)}
 for _,b:=range []string{`{}`,`{"media_id":0}`,`{"media_id":"1","status":"fail"}`,`{"media_id":"1","error":1357031}`}{if _,e:=parseRawUpload([]byte(b));e==nil{t.Fatal("accepted invalid response")}}
}
