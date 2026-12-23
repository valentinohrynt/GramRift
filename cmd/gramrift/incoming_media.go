package main

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "sync"
 "time"

 "github.com/valentinohrynt/GramRift/internal/store"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

type incomingMediaConfig struct {
 Auto bool `json:"auto_download"`
 Types []string `json:"types"`
 MaxMB int `json:"max_mb"`
 QuotaMB int `json:"quota_mb"`
 Retention int `json:"retention_days"`
}
func defaultIncomingMedia() incomingMediaConfig{return incomingMediaConfig{false,[]string{"image","audio","video","gif","sticker"},25,512,7}}
func validIncomingMedia(c incomingMediaConfig)bool{
 if c.MaxMB<1||c.MaxMB>50||c.QuotaMB<c.MaxMB||c.QuotaMB>2048||c.Retention<0||c.Retention>90||len(c.Types)>5{return false}
 seen:=map[string]bool{};for _,v:=range c.Types{switch v{case "image","audio","video","gif","sticker":default:return false};if seen[v]{return false};seen[v]=true};return !c.Auto||len(c.Types)>0
}
func mediaConfig(p *runtimeProfile)(incomingMediaConfig,error){
 c:=defaultIncomingMedia();b,e:=os.ReadFile(filepath.Join(p.dir,"media-settings.json"));if os.IsNotExist(e){return c,nil};if e!=nil{return c,e}
 if json.Unmarshal(b,&c)!=nil||!validIncomingMedia(c){return c,errors.New("invalid incoming media settings")};return c,nil
}
func(c incomingMediaConfig)allows(kind string)bool{for _,v:=range c.Types{if v==kind{return true}};return false}
func(c incomingMediaConfig)cutoff()int64{if c.Retention==0{return 0};return time.Now().Add(-time.Duration(c.Retention)*24*time.Hour).Unix()}
var attachmentIDPattern=regexp.MustCompile("^[0-9a-f]{64}$")
var forbiddenCDNRanges=[]string{"0.0.0.0/8","100.64.0.0/10","192.0.0.0/24","192.0.2.0/24","198.18.0.0/15","198.51.100.0/24","203.0.113.0/24","240.0.0.0/4","2001:db8::/32","2001::/32","2002::/16","64:ff9b::/96","64:ff9b:1::/48"}
func publicCDNIP(ip net.IP)bool{
 if ip==nil||!ip.IsGlobalUnicast()||ip.IsPrivate()||ip.IsLoopback()||ip.IsLinkLocalUnicast(){return false}
 for _,v:=range forbiddenCDNRanges{_,n,_:=net.ParseCIDR(v);if n.Contains(ip){return false}};return true
}
func cdnClient()*http.Client{
 tr:=&http.Transport{DisableCompression:true,MaxIdleConns:4,IdleConnTimeout:30*time.Second,TLSHandshakeTimeout:5*time.Second,ResponseHeaderTimeout:8*time.Second}
 if instagram.EgressProxyConfigured(){
  instagram.ApplyEgressProxy(tr)
 }else{
  tr.DialContext=func(ctx context.Context,network,address string)(net.Conn,error){
   host,port,e:=net.SplitHostPort(address);if e!=nil||port!="443"||!instagram.CDNURL("https://"+host){return nil,errors.New("disallowed CDN host")}
   ips,e:=net.DefaultResolver.LookupIPAddr(ctx,host);if e!=nil||len(ips)==0{return nil,errors.New("CDN DNS unavailable")}
   // Resolve once and dial only the checked public address; reject mixed private results.
   for _,ip:=range ips{if !publicCDNIP(ip.IP){return nil,errors.New("disallowed CDN address")}}
   d:=net.Dialer{Timeout:5*time.Second};var conn net.Conn
   for _,ip:=range ips{conn,e=d.DialContext(ctx,network,net.JoinHostPort(ip.IP.String(),port));if e==nil{return conn,nil};if ctx.Err()!=nil{break}}
   return nil,errors.New("CDN connection unavailable")
  }
 }
 return &http.Client{Transport:tr,Timeout:20*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
}
func verifiedMediaType(b []byte,kind string)string{
 mime:=http.DetectContentType(b)
 // ISO BMFF and WebM may use an audio or video container; choose only when the observed kind agrees.
 if len(b)>=12&&string(b[4:8])=="ftyp"&&(kind=="audio"||kind=="video"){return kind+"/mp4"}
 if len(b)>=4&&string(b[:4])=="\x1a\x45\xdf\xa3"&&(kind=="audio"||kind=="video"){return kind+"/webm"}
 if kind=="audio"&&mime=="application/ogg"{return "audio/ogg"}
 switch kind{case "image","sticker","gif":switch mime{case "image/jpeg","image/png","image/gif","image/webp":return mime};case "video":if mime=="video/mp4"||mime=="video/webm"{return mime};case "audio":switch mime{case "audio/mpeg","audio/wave","audio/wav","audio/ogg","audio/aac","audio/mp4":return mime}}
 return ""
}
type incomingMediaService struct{
 client *http.Client
 slots chan struct{}
 mu sync.Mutex
 busy map[string]bool
 cooldown map[string]time.Time
}
func newIncomingMedia()*incomingMediaService{return &incomingMediaService{client:cdnClient(),slots:make(chan struct{},2),busy:map[string]bool{},cooldown:map[string]time.Time{}}}
func(m *incomingMediaService) begin(profile string)bool{
 m.mu.Lock();defer m.mu.Unlock()
 if m.busy[profile]||time.Now().Before(m.cooldown[profile]){return false}
 select{case m.slots<-struct{}{}:m.busy[profile]=true;return true;default:return false}
}
func(m *incomingMediaService) end(profile string){m.mu.Lock();delete(m.busy,profile);<-m.slots;m.mu.Unlock()}
func(m *incomingMediaService) download(ctx context.Context,p *runtimeProfile,account string,v store.MediaRef,c incomingMediaConfig)(string,[]byte,error){
 if !c.allows(v.Kind)||v.Created<c.cutoff(){return "",nil,errors.New("media type disabled or retention expired")}
 if v.Hash!=""{mime,b,e:=p.s.MediaBytes(ctx,account,v.Hash);if e==nil{if int64(len(b))>int64(c.MaxMB)<<20{return "",nil,errors.New("media exceeds configured limit")};return mime,b,nil};if e!=sql.ErrNoRows{return "",nil,e}}
 if !instagram.CDNURL(v.URL){return "",nil,errors.New("media source not allowed")}
 if !m.begin(p.id){return "",nil,errors.New("media worker busy or rate limited; retry later")}
 defer m.end(p.id)
 // Recheck after acquiring the profile's download slot.
 if latest,e:=p.s.MediaRef(ctx,account,v.ID);e==nil&&latest.Hash!=""{if mime,b,e:=p.s.MediaBytes(ctx,account,latest.Hash);e==nil{if int64(len(b))>int64(c.MaxMB)<<20{return "",nil,errors.New("media exceeds configured limit")};return mime,b,nil}}
 if e:=p.s.MarkMediaAttempt(ctx,account,v.ID);e!=nil{return "",nil,e}
 req,e:=http.NewRequestWithContext(ctx,"GET",v.URL,nil);if e!=nil{return "",nil,errors.New("invalid media source")}
 req.Header.Set("Accept","image/*,audio/*,video/*");req.Header.Set("User-Agent","GramRift/0.1")
 res,e:=m.client.Do(req);if e!=nil{return "",nil,errors.New("CDN download failed")}
 defer res.Body.Close()
 if res.StatusCode==429{m.mu.Lock();m.cooldown[p.id]=time.Now().Add(15*time.Minute);m.mu.Unlock();return "",nil,errors.New("CDN rate limited; paused for 15 minutes")}
 if res.StatusCode!=200{return "",nil,fmt.Errorf("CDN returned HTTP %d; media may have expired",res.StatusCode)}
 limit:=int64(c.MaxMB)<<20;if res.ContentLength>limit{return "",nil,errors.New("media exceeds configured limit")}
 b,e:=io.ReadAll(io.LimitReader(res.Body,limit+1));if e!=nil||int64(len(b))>limit||len(b)==0{return "",nil,errors.New("incomplete or oversized media")}
 mime:=verifiedMediaType(b,v.Kind);if mime==""{return "",nil,errors.New("unsupported or unexpected media format")}
 if p.g.Account()!=account||p.get().Archived{return "",nil,errors.New("profile changed during download")}
 // Re-read settings so disable/retention changes take effect before caching.
 latest,e:=mediaConfig(p);if e!=nil||!latest.allows(v.Kind)||v.Created<latest.cutoff()||int64(len(b))>int64(latest.MaxMB)<<20{return "",nil,errors.New("media settings changed")}
 sum:=sha256.Sum256(b)
 if e=p.s.CacheMedia(ctx,account,v.ID,hex.EncodeToString(sum[:]),mime,b,int64(latest.QuotaMB)<<20);e!=nil{return "",nil,errors.New("media cache unavailable or quota reached")}
 return mime,b,nil
}
func(m *incomingMediaService) run(ctx context.Context,profiles *profileManager){
 tick:=time.NewTicker(3*time.Second);defer tick.Stop();lastClean:=map[string]time.Time{}
 for{select{case <-ctx.Done():return;case <-tick.C:
  for _,row:=range profiles.list(){
   id,_:=row["id"].(string);p:=profiles.lookup(id);if p==nil{continue}
   c,e:=mediaConfig(p);if e!=nil{continue}
   if c.Retention>0&&time.Since(lastClean[id])>=time.Minute{if p.s.PurgeMedia(ctx,c.cutoff())==nil{lastClean[id]=time.Now()}}
   account:=p.g.Account();if !c.Auto||account==""||p.g.Status()["state"]!="CONNECTED"{continue}
   v,e:=p.s.PendingMedia(ctx,account,c.Types,c.cutoff());if e!=nil{continue}
   _,_,_=m.download(ctx,p,account,v,c)
  }
 }}
}
func(m *incomingMediaService) routes(mux *http.ServeMux,current func(*http.Request)*runtimeProfile){
 status:=func(w http.ResponseWriter,r *http.Request,p *runtimeProfile){c,e:=mediaConfig(p);if e!=nil{fail(w,500,"media settings unavailable");return};usage,e:=p.s.MediaTotalUsage(r.Context());if e!=nil{fail(w,500,"media cache unavailable");return};counts,e:=p.s.MediaCounts(r.Context(),p.g.Account());if e!=nil{fail(w,500,"media index unavailable");return};write(w,200,map[string]any{"settings":c,"used_bytes":usage,"profile":p.id,"counts":counts})}
 mux.HandleFunc("GET /app/media/settings",func(w http.ResponseWriter,r *http.Request){status(w,r,current(r))})
 mux.HandleFunc("PUT /app/media/settings",func(w http.ResponseWriter,r *http.Request){p:=current(r);var c incomingMediaConfig;if safeInput(r,&c)!=nil||!validIncomingMedia(c){fail(w,400,"invalid media types, size (1–50 MB), quota (up to 2048 MB) or retention (0–90 days)");return}
  if e:=atomicJSON(filepath.Join(p.dir,"media-settings.json"),c);e!=nil{fail(w,500,"could not save media settings");return}
  if c.Retention>0{_ =p.s.PurgeMedia(r.Context(),c.cutoff())};status(w,r,p)
 })
 mux.HandleFunc("DELETE /app/media/cache",func(w http.ResponseWriter,r *http.Request){p:=current(r);if !m.begin(p.id){fail(w,409,"media worker busy or rate limited");return};defer m.end(p.id);if e:=p.s.PurgeMedia(r.Context(),time.Now().Unix()+1);e!=nil{fail(w,500,"could not clear media cache");return};status(w,r,p)})
 mux.HandleFunc("GET /media/{id}/status",func(w http.ResponseWriter,r *http.Request){p:=current(r);account:=p.g.Account();id:=r.PathValue("id");if account==""||!attachmentIDPattern.MatchString(id){fail(w,404,"attachment not found");return};v,e:=p.s.MediaRef(r.Context(),account,id);if e!=nil{if e==sql.ErrNoRows{fail(w,404,"attachment not found")}else{fail(w,500,"media index unavailable")};return};c,e:=mediaConfig(p);if e!=nil{fail(w,500,"media settings unavailable");return};state:="not_cached";switch{case v.Created<c.cutoff():state="expired";case !c.allows(v.Kind):state="disabled";case v.Hash!="":state="cached";case v.Attempted!=0:state="attempted_or_cleared"};write(w,200,map[string]any{"id":id,"type":v.Kind,"state":state,"download_url":"/media/"+id})})
 mux.HandleFunc("GET /media/{id}",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);account:=p.g.Account();id:=r.PathValue("id")
  if account==""||!attachmentIDPattern.MatchString(id){fail(w,404,"attachment not found");return}
  v,e:=p.s.MediaRef(r.Context(),account,id);if e!=nil{if e==sql.ErrNoRows{fail(w,404,"attachment not found")}else{fail(w,500,"media index unavailable")};return}
  c,e:=mediaConfig(p);if e!=nil{fail(w,500,"media settings unavailable");return}
  mime,b,e:=m.download(r.Context(),p,account,v,c);if e!=nil{fail(w,409,e.Error());return}
  if p.g.Account()!=account||p.get().Archived{fail(w,409,"profile changed");return}
  w.Header().Set("Content-Type",mime);w.Header().Set("Content-Disposition","attachment");w.Header().Set("Content-Length",fmt.Sprint(len(b)));w.Header().Set("Cache-Control","private, no-store");w.Header().Set("X-Content-Type-Options","nosniff");_,_=w.Write(b)
 })
 mux.HandleFunc("GET /messages/{id}",func(w http.ResponseWriter,r *http.Request){
  p:=current(r);account:=p.g.Account();id:=instagram.CanonicalMessageID(r.PathValue("id"));if account==""||id==""||len(id)>512{fail(w,404,"message not found");return}
  v,e:=p.s.Message(r.Context(),account,id);if e==nil{transformNestedMessageIDs(v);write(w,200,v);return};if e!=sql.ErrNoRows{fail(w,500,"message lookup failed");return}
  // Optional explicit lookup in a known thread; no unbounded inbox scan.
  key:=r.URL.Query().Get("thread_key");if !instagram.ValidThreadID(key){fail(w,404,"message not observed; supply a known thread_key for bounded history lookup");return}
  c,e:=p.g.Client();if e!=nil{fail(w,409,"account not connected");return}
  raw,e:=c.Thread(r.Context(),key,20);if e!=nil{fail(w,502,"thread lookup unavailable");return};p.g.ObserveThread(raw)
  if p.g.Account()!=account{fail(w,409,"profile changed");return}
  edges,_:=instagram.Obj(raw["slide_messages"])["edges"].([]any);nodes:=[]instagram.Object{}
  for _,edge:=range edges{nodes=append(nodes,instagram.Obj(instagram.Obj(edge)["node"]))}
  if items,ok:=raw["items"].([]any);ok{for _,v:=range items{nodes=append(nodes,instagram.Obj(v))}}
  for _,n:=range nodes{mid,item:=instagram.Str(n["message_id"]),instagram.Str(n["item_id"]);if mid==""{mid=instagram.Str(n["id"])};if mid!=id&&item!=id{continue}
   sender:=instagram.Obj(n["sender"]);uid:=instagram.Str(sender["igid"]);if uid==""{uid=instagram.Str(n["user_id"])}
   thread:=instagram.Str(raw["thread_fbid"]);data:=map[string]any{"message_id":mid,"item_id":item,"sender_id":uid,"thread_fbid":thread,"thread_id":instagram.Str(raw["thread_id"]),"thread_key":key,"timestamp_ms":instagram.Int(n["timestamp_ms"]),"source":"history_lookup"}
   instagram.NormalizeMessage(data,n,account);if e=p.s.RegisterMessageMedia(r.Context(),account,data);e!=nil{fail(w,500,"media index unavailable");return}
   transformNestedMessageIDs(data)
   write(w,200,map[string]any{"account_id":account,"data":data});return
  };fail(w,404,"message not found in latest 20 thread entries")
 })
}
