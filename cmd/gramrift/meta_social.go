package main

import(
 "context"
 "crypto/aes"
 "crypto/cipher"
 "crypto/rand"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "sync"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
type metaConfig struct{
 Enabled bool `json:"enabled"`
 Version string `json:"version"`
 UserID string `json:"user_id"`
 Token string `json:"token"`
 AppSecret string `json:"app_secret"`
 VerifyToken string `json:"verify_token"`
 WebAccount string `json:"web_account"`
}
type metaInput struct{metaConfig;RemoveToken bool `json:"remove_token"`;RemoveWebhook bool `json:"remove_webhook"`}
var metaVersion=regexp.MustCompile("^v[0-9]{1,2}\\.0$")
func defaultMeta()metaConfig{return metaConfig{Version:"v27.0"}}
func validMeta(c metaConfig)bool{return len(c.AppSecret)<=512&&len(c.VerifyToken)<=512&&((c.AppSecret=="")== (c.VerifyToken==""))&&metaVersion.MatchString(c.Version)&&len(c.Token)<=4096&&!strings.ContainsAny(c.Token," \r\n\t\x00")&&(!c.Enabled||(c.Token!=""&&instagram.ValidThreadID(c.UserID)))&&(c.UserID==""||instagram.ValidThreadID(c.UserID))}
func metaCipher(dir string,create bool)(cipher.AEAD,error){
 path:=filepath.Join(dir,"meta.key");key,e:=os.ReadFile(path)
 if os.IsNotExist(e)&&create{key=make([]byte,32);if _,e=rand.Read(key);e!=nil{return nil,e};f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return nil,e};_,e=f.Write(key);if e==nil{e=f.Sync()};closeErr:=f.Close();if e!=nil{return nil,e};if closeErr!=nil{return nil,closeErr}}else if e!=nil{return nil,e}
 if len(key)!=32{return nil,errors.New("invalid Meta storage key")};block,e:=aes.NewCipher(key);if e!=nil{return nil,e};return cipher.NewGCM(block)
}
func loadMeta(dir string)(metaConfig,error){
 c:=defaultMeta();var b []byte;raw,e:=os.ReadFile(filepath.Join(dir,"meta.enc"));if os.IsNotExist(e){return c,nil};if e!=nil{return c,e};if json.Unmarshal(raw,&b)!=nil{return c,errors.New("invalid Meta settings")}
 a,e:=metaCipher(dir,false);if e!=nil||len(b)<a.NonceSize(){return c,errors.New("Meta storage unavailable")}
 plain,e:=a.Open(nil,b[:a.NonceSize()],b[a.NonceSize():],[]byte("GramRift Meta v1"));if e!=nil||json.Unmarshal(plain,&c)!=nil||!validMeta(c){return defaultMeta(),errors.New("invalid Meta settings")};return c,nil
}
func saveMeta(dir string,c metaConfig)error{
 a,e:=metaCipher(dir,true);if e!=nil{return e};b,e:=json.Marshal(c);if e!=nil{return e};n:=make([]byte,a.NonceSize());if _,e=rand.Read(n);e!=nil{return e};return atomicJSON(filepath.Join(dir,"meta.enc"),a.Seal(n,n,b,[]byte("GramRift Meta v1")))
}
func publicMeta(c metaConfig)map[string]any{return map[string]any{"enabled":c.Enabled,"version":c.Version,"user_id":c.UserID,"token_set":c.Token!="","webhook_configured":c.AppSecret!=""&&c.VerifyToken!="","web_account":c.WebAccount}}
type socialService struct{
 mu sync.Mutex
 client *http.Client
 busy map[string]bool
}
func newSocial()*socialService{return &socialService{client:&http.Client{Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}},busy:map[string]bool{}}}
func(s *socialService) lock(id string)bool{s.mu.Lock();defer s.mu.Unlock();if s.busy[id]{return false};s.busy[id]=true;return true}
func(s *socialService) unlock(id string){s.mu.Lock();defer s.mu.Unlock();delete(s.busy,id)}
func(s *socialService) graph(ctx context.Context,c metaConfig,method,path string,params url.Values)(instagram.Object,error){
 if !c.Enabled||!validMeta(c){return nil,errors.New("Meta adapter not configured")}
 var body io.Reader;target:="https://graph.instagram.com/"+c.Version+"/"+path
 if method=="GET"{if len(params)>0{target+="?"+params.Encode()}}else{body=strings.NewReader(params.Encode())}
 req,e:=http.NewRequestWithContext(ctx,method,target,body);if e!=nil{return nil,errors.New("invalid Meta request")}
 req.Header.Set("Authorization","Bearer "+c.Token);req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 res,e:=s.client.Do(req);if e!=nil{return nil,errors.New("Meta request failed; mutation outcome may be unknown")};defer res.Body.Close()
 b,e:=io.ReadAll(io.LimitReader(res.Body,8<<20+1));if e!=nil||len(b)>8<<20{return nil,errors.New("Meta response unavailable or oversized")}
 v,e:=instagram.Decode(b);if e!=nil{return nil,errors.New("Meta response invalid")}
 if res.StatusCode<200||res.StatusCode>=300||v["error"]!=nil{return nil,fmt.Errorf("Meta rejected request (HTTP %d, code %s); check permissions and limits",res.StatusCode,instagram.Str(instagram.Obj(v["error"])["code"]))}
 return v,nil
}
const graphMediaFields="id,caption,media_type,media_product_type,media_url,thumbnail_url,permalink,timestamp,username,children{id,media_type,media_url,thumbnail_url}"
func(s *socialService) graphList(ctx context.Context,c metaConfig,edge,cursor string)(instagram.Object,error){
 q:=url.Values{"fields":{graphMediaFields},"limit":{"20"}};if len(cursor)>2048{return nil,errors.New("invalid cursor")};if cursor!=""{q.Set("after",cursor)}
 raw,e:=s.graph(ctx,c,"GET",c.UserID+"/"+edge,q);if e!=nil{return nil,e}
 rows,ok:=raw["data"].([]any);if !ok{return nil,errors.New("Meta media list missing")}
 out:=[]instagram.Object{};for _,v:=range rows{m:=instagram.Obj(v);id:=instagram.Str(m["id"]);if !instagram.ValidThreadID(id){continue};item:=instagram.Object{"id":id,"caption":instagram.Str(m["caption"]),"type":strings.ToLower(instagram.Str(m["media_type"])),"product_type":instagram.Str(m["media_product_type"]),"username":instagram.Str(m["username"]),"timestamp":instagram.Str(m["timestamp"]),"attachments":[]instagram.Object{}}
 if link:=instagram.Str(m["permalink"]);strings.HasPrefix(link,"https://www.instagram.com/"){item["permalink"]=link}
 // Graph URLs can be temporary. Only known CDN hosts are displayed in the UI.
 attachments:=[]instagram.Object{};add:=func(x instagram.Object){if u:=instagram.Str(x["media_url"]);instagram.CDNURL(u){kind:=strings.ToLower(instagram.Str(x["media_type"]));if kind=="image"||kind=="video"{attachments=append(attachments,instagram.Object{"source_url":u,"type":kind})}}};add(m);if ch,ok:=instagram.Obj(m["children"])["data"].([]any);ok{for _,x:=range ch{add(instagram.Obj(x))}};item["attachments"]=attachments
 out=append(out,item)}
 next:="";if instagram.Obj(raw["paging"])["next"]!=nil{next=instagram.Str(instagram.Obj(instagram.Obj(raw["paging"])["cursors"])["after"])}
 return instagram.Object{"items":out,"cursor":next,"source":"meta_graph"},nil
}
func(s *socialService) verifyMeta(ctx context.Context,c metaConfig)(instagram.Object,error){
 raw,e:=s.graph(ctx,c,"GET","me",url.Values{"fields":{"user_id,username"}});if e!=nil{return nil,e};id:=instagram.Str(raw["user_id"]);if id==""{id=instagram.Str(raw["id"])};if id!=c.UserID{return nil,errors.New("token does not match configured Instagram user ID")};return instagram.Object{"user_id":id,"username":instagram.Str(raw["username"])},nil
}
