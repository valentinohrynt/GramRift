package main

import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "sync"

 "github.com/valentinohrynt/GramRift/internal/gateway"
 "github.com/valentinohrynt/GramRift/internal/store"
 "github.com/valentinohrynt/GramRift/internal/webhook"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

type profileConfig struct {
 Label string `json:"label"`
 URL string `json:"webhook_url"`
 Secret string `json:"webhook_secret"`
 Events string `json:"events"`
 Outgoing bool `json:"include_outgoing"`
 AutoReconnect bool `json:"auto_reconnect"`
 Archived bool `json:"archived"`
}
type runtimeProfile struct {
 id,dir string
 g *gateway.Gateway
 s *store.Store
 mu sync.RWMutex
 config profileConfig
 workerCancel context.CancelFunc
 workerDone chan struct{}
}
func(p *runtimeProfile) get()profileConfig{p.mu.RLock();defer p.mu.RUnlock();return p.config}
func(p *runtimeProfile) save(c profileConfig,chrome string)error{
 p.mu.Lock();defer p.mu.Unlock()
 if p.config.Archived{return errors.New("profile archived")}
 if e:=validateProfile(c);e!=nil{return e}
 if e:=writeProfile(p.dir,c);e!=nil{return e}
 p.config=c;p.g.Configure(chrome,c.URL);return nil
}
func validateProfile(c profileConfig)error{
 if strings.TrimSpace(c.Label)==""||len(c.Label)>100{return errors.New("profile label must contain 1–100 bytes")}
 if _,e:=webhook.NewFilter(c.Events,strconv.FormatBool(c.Outgoing));e!=nil{return e}
 return webhook.Validate(c.URL,c.Secret)
}
func writeProfile(dir string,c profileConfig)error{
 b,e:=json.MarshalIndent(c,"","  ");if e!=nil{return e}
 file,e:=os.CreateTemp(dir,".profile-*");if e!=nil{return e};name:=file.Name();defer os.Remove(name)
 if _,e=file.Write(b);e!=nil{file.Close();return e};if e=file.Sync();e!=nil{file.Close();return e};if e=file.Close();e!=nil{return e}
 return os.Rename(name,filepath.Join(dir,"profile.json"))
}
type profileManager struct{
 mu sync.RWMutex
 root context.Context
 dir string
 settings *SettingsManager
 profiles map[string]*runtimeProfile
}
var profileID=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
func openProfiles(ctx context.Context,dir string,settings *SettingsManager,g *gateway.Gateway,s *store.Store)(*profileManager,error){
 p:=&profileManager{root:ctx,dir:filepath.Join(dir,"profiles"),settings:settings,profiles:map[string]*runtimeProfile{"default":{id:"default",dir:dir,g:g,s:s}}}
 if e:=os.MkdirAll(p.dir,0700);e!=nil{return nil,e}
 dirs,e:=os.ReadDir(p.dir);if e!=nil{return nil,e}
 for _,d:=range dirs{
  if !d.IsDir()||!profileID.MatchString(d.Name()){continue}
  path:=filepath.Join(p.dir,d.Name());b,e:=os.ReadFile(filepath.Join(path,"profile.json"));if e!=nil{return nil,e}
  var c profileConfig;if e=json.Unmarshal(b,&c);e!=nil{return nil,e};if e=validateProfile(c);e!=nil{return nil,e}
  if _,e=p.open(d.Name(),path,c);e!=nil{return nil,e}
 }
 return p,nil
}
func(p *profileManager) open(id,path string,c profileConfig)(*runtimeProfile,error){
 _=instagram.CleanupAutopilotTemps(path)
 s,e:=store.Open(filepath.Join(path,"gateway.db"));if e!=nil{return nil,e}
 g:=gateway.New(p.root,path,p.settings.Get().Chrome,c.URL,s)
 v:=&runtimeProfile{id:id,dir:path,g:g,s:s,config:c};p.profiles[id]=v
 if c.Archived{_ =g.Retire()}else{p.startWorker(v);if c.AutoReconnect&&g.HasSession(){_ =g.Start(false)}}
 return v,nil
}
func(p *profileManager) create(label string)(*runtimeProfile,error){
 c:=profileConfig{Label:strings.TrimSpace(label),AutoReconnect:true,Events:"message,message.deleted,stream.resnapshot"}
 if e:=validateProfile(c);e!=nil{return nil,e}
 p.mu.Lock();defer p.mu.Unlock()
 if len(p.profiles)>=16{return nil,errors.New("maximum 16 local profiles")}
 id:=instagram.ID();path:=filepath.Join(p.dir,id)
 if e:=os.Mkdir(path,0700);e!=nil{return nil,e}
 if e:=writeProfile(path,c);e!=nil{_ =os.RemoveAll(path);return nil,e}
 v,e:=p.open(id,path,c);if e!=nil{_ =os.RemoveAll(path);return nil,e};return v,nil
}
func(p *profileManager) lookup(id string)*runtimeProfile{if id==""{id="default"};p.mu.RLock();defer p.mu.RUnlock();v:=p.profiles[id];if v!=nil&&v.get().Archived{return nil};return v}
func(p *profileManager) list()[]map[string]any{
 p.mu.RLock();defer p.mu.RUnlock();out:=[]map[string]any{}
 for _,v:=range p.profiles{label:=v.get().Label;if v.id=="default"{label="Default account"};st:=v.g.Status();out=append(out,map[string]any{"id":v.id,"label":label,"state":st["state"],"account_id":st["account_id"],"active":st["active"],"saved":v.g.HasSession(),"archived":v.get().Archived})}
 sort.Slice(out,func(i,j int)bool{a,b:=out[i]["id"].(string),out[j]["id"].(string);if a=="default"{return b!="default"};if b=="default"{return false};return a<b});return out
}
func(p *profileManager) configureChrome(chrome string){p.mu.RLock();defer p.mu.RUnlock();for id,v:=range p.profiles{if id!="default"{v.g.Configure(chrome,v.get().URL)}}}
func(p *profileManager) autoReconnectEnabled(id string,v *runtimeProfile)bool{if id=="default"{return p.settings.Get().AutoReconnect};return v.get().AutoReconnect}
func(p *profileManager) stop(){p.mu.RLock();defer p.mu.RUnlock();for _,v:=range p.profiles{cancelAutopilotSweep(v);v.g.Stop()}}
type profileContextKey struct{}

func(p *profileManager) startWorker(v *runtimeProfile){
 ctx,cancel:=context.WithCancel(p.root);v.workerCancel=cancel;previous:=v.workerDone;done:=make(chan struct{});v.workerDone=done
 go func(){
  defer close(done)
  // A rapid archive/restore must not run two delivery loops for this database.
  if previous!=nil{<-previous}
  if ctx.Err()!=nil{return}
  webhook.RunDynamic(ctx,v.s,func()(string,string,webhook.Filter){c:=v.get();f,_:=webhook.NewFilter(c.Events,strconv.FormatBool(c.Outgoing));if c.Archived{return "",c.Secret,f};return c.URL,c.Secret,f},v.id)
 }()
}
func(p *profileManager) archive(id string,archive bool)error{
 if id=="default"||!profileID.MatchString(id){return errors.New("only additional profiles can be archived")}
 p.mu.Lock();defer p.mu.Unlock();v:=p.profiles[id];if v==nil{return errors.New("profile not found")}
 v.mu.Lock();defer v.mu.Unlock();c:=v.config;if c.Archived==archive{return nil}
 if archive{cancelAutopilotSweep(v);if e:=v.g.Retire();e!=nil{return e}}
 c.Archived=archive
 if e:=writeProfile(v.dir,c);e!=nil{if archive{v.g.Unretire()};return e}
 v.config=c
 if archive{if v.workerCancel!=nil{v.workerCancel();v.workerCancel=nil}}else{v.g.Unretire();p.startWorker(v)}
 return nil
}

func(p *profileManager) deleteArchived(id,confirmation string)error{
 if id=="default"||!profileID.MatchString(id)||confirmation!=id{return errors.New("archive an additional profile and confirm its exact ID first")}
 p.mu.Lock();defer p.mu.Unlock();v:=p.profiles[id];if v==nil{return errors.New("profile not found")}
 if !v.get().Archived{return errors.New("archive profile before permanent deletion")}
 if v.workerDone!=nil{select{case <-v.workerDone:default:return errors.New("webhook worker is still stopping; retry deletion after it stops")}}
 if e:=v.g.Retire();e!=nil{return e}
 // Only delete the exact UUID child directory, never the global/default data.
 if filepath.Clean(v.dir)!=filepath.Join(p.dir,id){return errors.New("invalid profile directory")}
 if e:=v.s.DB.Close();e!=nil{return e}
 tomb:=filepath.Join(p.dir,".deleted-"+id)
 if e:=os.Rename(v.dir,tomb);e!=nil{return errors.New("cannot move archived directory; retry or recover locally")}
 delete(p.profiles,id)
 if e:=os.RemoveAll(tomb);e!=nil{return errors.New("profile removed from UI; residual .deleted directory requires local cleanup")}
 return nil
}

func(p *profileManager) importHistory(ctx context.Context,label,source string)(*runtimeProfile,int,error){
 c:=profileConfig{Label:strings.TrimSpace(label),AutoReconnect:false,Archived:true,Events:"message,message.deleted,stream.resnapshot"}
 if e:=validateProfile(c);e!=nil{return nil,0,e}
 p.mu.Lock();defer p.mu.Unlock();if len(p.profiles)>=16{return nil,0,errors.New("maximum 16 profiles")}
 id:=instagram.ID();path:=filepath.Join(p.dir,id);if e:=os.Mkdir(path,0700);e!=nil{return nil,0,e}
 committed:=false;defer func(){if !committed{_ =os.RemoveAll(path)}}()
 s,e:=store.Open(filepath.Join(path,"gateway.db"));if e!=nil{return nil,0,e}
 n,e:=s.ImportHistory(ctx,source);closeErr:=s.DB.Close();if e!=nil{return nil,0,e};if closeErr!=nil{return nil,0,closeErr}
 if e=writeProfile(path,c);e!=nil{return nil,0,e}
 v,e:=p.open(id,path,c);if e!=nil{return nil,0,e};committed=true;return v,n,nil
}


func(p *runtimeProfile) pairChatbotWebhook(target,chrome string)(profileConfig,error){
 p.mu.Lock();defer p.mu.Unlock();c:=p.config
 if c.Archived{return profileConfig{},errors.New("profile archived")}
 url,secret,events,e:=chatbotWebhookFields(target,c.URL,c.Secret,c.Events,c.Outgoing);if e!=nil{return profileConfig{},e}
 c.URL=url;c.Secret=secret;c.Events=events
 if e=validateProfile(c);e!=nil{return profileConfig{},e};if e=writeProfile(p.dir,c);e!=nil{return profileConfig{},e}
 p.config=c;p.g.Configure(chrome,c.URL);return c,nil
}
