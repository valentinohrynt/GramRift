package main

import (
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "net"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "sync"

 "github.com/valentinohrynt/GramRift/internal/webhook"
 "github.com/valentinohrynt/GramRift/internal/store"
)

type Settings struct {
 Host string
 Port int
 Auth string
 UIEnabled bool
 Chrome string
 AutoReconnect bool
 WebhookURL string
 WebhookSecret string
 WebhookEvents string
 IncludeOutgoing bool
}
func (s Settings) Address()string{return net.JoinHostPort(s.Host,strconv.Itoa(s.Port))}
func (s Settings) Validate()error{
 container,e:=containerModeEnabled();if e!=nil{return e}
 if !listenerHostAllowed(s.Host,container){
  if container{return errors.New("host must be loopback or 0.0.0.0 in container mode")}
  return errors.New("host must be loopback")
 }
 if s.Port<1024||s.Port>65535{return errors.New("port must be between 1024 and 65535")}
 if _,e:=parseAuth(s.Auth);e!=nil{return e}
 if e:=validatePublicAuth(s.Auth);e!=nil{return e}
 if _,e:=webhook.NewFilter(s.WebhookEvents,strconv.FormatBool(s.IncludeOutgoing));e!=nil{return e}
 if e:=webhook.Validate(s.WebhookURL,s.WebhookSecret);e!=nil{return e}
 if s.WebhookSecret!=""&&len(s.WebhookSecret)<32{return errors.New("webhook secret must contain at least 32 characters")}
 if strings.ContainsAny(s.Chrome,"\r\n\x00"){return errors.New("invalid Chrome path")}
 return nil
}
func (s Settings) Public(runningAddr string,runningUI bool)map[string]any{
 filter,_:=webhook.NewFilter(s.WebhookEvents,strconv.FormatBool(s.IncludeOutgoing))
 users:=[]string{}
 for _,v:=range strings.Split(s.Auth,","){u,_,_:=strings.Cut(strings.TrimSpace(v),":");users=append(users,u)}
 return map[string]any{"host":s.Host,"port":s.Port,"usernames":users,"ui_enabled":s.UIEnabled,"chrome":s.Chrome,"auto_reconnect":s.AutoReconnect,"webhook_url":s.WebhookURL,"webhook_secret_set":s.WebhookSecret!="","webhook_events":filter.Events(),"include_outgoing":s.IncludeOutgoing,"running_address":runningAddr,"running_ui_enabled":runningUI,"restart_required":s.Address()!=runningAddr||s.UIEnabled!=runningUI}
}
type SettingsManager struct{mu sync.RWMutex;path string;value Settings}
func OpenSettings(dir string,initial Settings)(*SettingsManager,error){
 m:=&SettingsManager{path:filepath.Join(dir,"settings.json"),value:initial}
 b,e:=os.ReadFile(m.path)
 if e==nil{if e=json.Unmarshal(b,&m.value);e!=nil{return nil,errors.New("settings.json is invalid")}}else if !os.IsNotExist(e){return nil,e}
 if e=m.value.Validate();e!=nil{return nil,e}
 return m,nil
}
func(m *SettingsManager) Get()Settings{m.mu.RLock();defer m.mu.RUnlock();return m.value}
type SettingsInput struct{
 Host string `json:"host"`
 Port int `json:"port"`
 Auth string `json:"basic_auth"`
 UIEnabled bool `json:"ui_enabled"`
 Chrome string `json:"chrome"`
 AutoReconnect bool `json:"auto_reconnect"`
 WebhookURL string `json:"webhook_url"`
 WebhookSecret string `json:"webhook_secret"`
 WebhookEvents []string `json:"webhook_events"`
 IncludeOutgoing bool `json:"include_outgoing"`
}
func randomSecret()(string,error){var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};return hex.EncodeToString(b[:]),nil}
func(m *SettingsManager) Update(in SettingsInput,runningAddr string)(Settings,error){
 m.mu.Lock();defer m.mu.Unlock()
 s:=m.value
 s.Host=in.Host;s.Port=in.Port;s.UIEnabled=in.UIEnabled;s.Chrome=strings.TrimSpace(in.Chrome);s.AutoReconnect=in.AutoReconnect
 s.WebhookURL=strings.TrimSpace(in.WebhookURL);s.WebhookEvents=strings.Join(in.WebhookEvents,",");s.IncludeOutgoing=in.IncludeOutgoing
 if len(in.WebhookEvents)==0{return Settings{},errors.New("select at least one webhook event")}
 if in.Auth!=""{s.Auth=in.Auth}
 if in.WebhookSecret!=""{s.WebhookSecret=in.WebhookSecret}
 if s.WebhookURL!=""&&s.WebhookSecret==""{v,e:=randomSecret();if e!=nil{return Settings{},e};s.WebhookSecret=v}
 if e:=s.Validate();e!=nil{return Settings{},e}
 if s.Address()!=runningAddr&&s.Address()!=m.value.Address(){
  l,e:=net.Listen("tcp",s.Address());if e!=nil{return Settings{},fmt.Errorf("requested address is unavailable: %s",s.Address())};l.Close()
 }
 b,e:=json.MarshalIndent(s,"","  ");if e!=nil{return Settings{},e}
 tmp,e:=os.CreateTemp(filepath.Dir(m.path),".settings-*");if e!=nil{return Settings{},e}
 name:=tmp.Name();defer os.Remove(name)
 if _,e=tmp.Write(b);e!=nil{tmp.Close();return Settings{},e}
 if e=tmp.Sync();e!=nil{tmp.Close();return Settings{},e}
 if e=tmp.Close();e!=nil{return Settings{},e}
 if e=os.Rename(name,m.path);e!=nil{return Settings{},e}
 m.value=s
 return s,nil
}


// Chatbot pairing changes only webhook fields and preserves other destinations.
func chatbotWebhookFields(target,raw,secret,events string,outgoing bool)(string,string,string,error){
 target=strings.TrimSpace(target)
 if target==""||len(target)>2048||strings.ContainsAny(target,",\r\n"){return "","","",errors.New("one webhook URL required")}
 if secret==""{var e error;secret,e=randomSecret();if e!=nil{return "","","",e}}
 if e:=webhook.Validate(target,secret);e!=nil{return "","","",e}
 urls:=store.Targets(raw);if !store.ContainsTarget(raw,target){urls=append(urls,target)}
 next:=strings.Join(urls,"\n");if e:=webhook.Validate(next,secret);e!=nil{return "","","",e}
 filter,e:=webhook.NewFilter(events,strconv.FormatBool(outgoing));if e!=nil{return "","","",e}
 all:=filter.Events()
 for _,required:=range []string{"message","comment.received"}{found:=false;for _,v:=range all{if v==required{found=true}};if !found{all=append(all,required)}}
 return next,secret,strings.Join(all,","),nil
}

func(m *SettingsManager) pairChatbotWebhook(target string)(Settings,error){
 m.mu.Lock();defer m.mu.Unlock();s:=m.value
 url,secret,events,e:=chatbotWebhookFields(target,s.WebhookURL,s.WebhookSecret,s.WebhookEvents,s.IncludeOutgoing);if e!=nil{return Settings{},e}
 s.WebhookURL=url;s.WebhookSecret=secret;s.WebhookEvents=events
 if e=s.Validate();e!=nil{return Settings{},e}
 if e=atomicJSON(m.path,s);e!=nil{return Settings{},e};m.value=s;return s,nil
}
