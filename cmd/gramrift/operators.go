package main

import(
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "os"
 "path"
 "path/filepath"
 "strings"
 "sync"
 "time"
 "context"
)
type operatorAccount struct{
 Username string `json:"username"`
 Label string `json:"label"`
 Role string `json:"role"`
 Profile string `json:"profile"`
 Hash string `json:"hash,omitempty"`
 Created time.Time `json:"created"`
}
type operatorStore struct{mu sync.RWMutex;path string;users []operatorAccount}
type operatorContext struct{}
func requestOperator(r *http.Request)(operatorAccount,bool){v,ok:=r.Context().Value(operatorContext{}).(operatorAccount);return v,ok}
func openOperators(dir string)(*operatorStore,error){
 s:=&operatorStore{path:filepath.Join(dir,"operators.json"),users:[]operatorAccount{}}
 b,e:=os.ReadFile(s.path);if e==nil{if e=json.Unmarshal(b,&s.users);e!=nil{return nil,e};for _,u:=range s.users{if !validOperator(u){return nil,errors.New("invalid operator account")}}}else if !os.IsNotExist(e){return nil,e};return s,nil
}
func validOperator(u operatorAccount)bool{
 if !strings.HasPrefix(u.Username,"gruser_")||len(u.Username)!=23||len(u.Hash)!=64||(u.Role!="viewer"&&u.Role!="operator")||(u.Profile!="default"&&!profileID.MatchString(u.Profile)){return false}
 _,e:=hex.DecodeString(u.Hash);return e==nil
}
func(s *operatorStore) list()[]operatorAccount{s.mu.RLock();defer s.mu.RUnlock();out:=append([]operatorAccount{},s.users...);for i:=range out{out[i].Hash=""};return out}
func(s *operatorStore) create(label,role,profile string)(operatorAccount,string,error){
 label=strings.TrimSpace(label);if label==""||len(label)>100{return operatorAccount{},"",errors.New("valid label required")}
 name,e:=randomSecret();if e!=nil{return operatorAccount{},"",e};password,e:=randomSecret();if e!=nil{return operatorAccount{},"",e};hash:=sha256.Sum256([]byte(password))
 a:=operatorAccount{Username:"gruser_"+name[:16],Label:label,Role:role,Profile:profile,Hash:hex.EncodeToString(hash[:]),Created:time.Now().UTC()}
 if !validOperator(a){return operatorAccount{},"",errors.New("invalid role or profile")}
 s.mu.Lock();defer s.mu.Unlock();if len(s.users)>=100{return operatorAccount{},"",errors.New("operator limit reached")}
 next:=append(append([]operatorAccount{},s.users...),a);if e=atomicJSON(s.path,next);e!=nil{return operatorAccount{},"",e};s.users=next;a.Hash="";return a,password,nil
}
func(s *operatorStore) revoke(name string)error{
 s.mu.Lock();defer s.mu.Unlock();next:=[]operatorAccount{};found:=false;for _,a:=range s.users{if a.Username==name{found=true}else{next=append(next,a)}};if !found{return errors.New("operator not found")};if e:=atomicJSON(s.path,next);e!=nil{return e};s.users=next;return nil
}
func(s *operatorStore) match(r *http.Request)(operatorAccount,bool){
 name,password,ok:=r.BasicAuth();if !ok||len(password)!=64{return operatorAccount{},false};h:=sha256.Sum256([]byte(password))
 s.mu.RLock();defer s.mu.RUnlock();for _,a:=range s.users{b,e:=hex.DecodeString(a.Hash);if a.Username==name&&e==nil&&subtle.ConstantTimeCompare(h[:],b)==1{return a,true}};return operatorAccount{},false
}
func operatorAllowed(a operatorAccount,r *http.Request)bool{
 p:=r.URL.Path;if p!="/"&&(path.Clean(p)!=p||strings.Contains(p,"\\")){return false}
 if r.Method=="GET"{if strings.HasPrefix(p,"/media/")||strings.HasPrefix(p,"/messages/"){return true};switch p{case "/","/logo.svg","/icon.webp","/app/access","/app/profiles","/app/status","/app/info","/app/events","/app/event-feed","/chats","/chats/page","/chats/requests","/app/deployment":return true}
  // Restrict to exact conversation route shapes.
  parts:=strings.Split(strings.Trim(p,"/"),"/");if len(parts)==3&&parts[0]=="chat"{switch parts[2]{case "messages","history","receipts","reconcile":return true}}
  if a.Role=="operator"&&len(parts)==2&&parts[0]=="user"{return true}
 }
 if r.Method=="POST"&&a.Role=="operator"{switch p{case "/send/message","/send/media","/send/new","/send/native-share","/send/forward-text","/send/forward-media","/chat/read","/chat/mute","/chat/message-action","/chat/group-action","/chat/iris-action","/chat/request/approve","/chat/request/decline":return true}}
 return false
}
// Existing administrator credentials and Bearer API keys retain their current behaviour.
func(s *operatorStore) middleware(next http.Handler,admin http.Handler,accounts []credentials)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if authorized(r,accounts)||strings.HasPrefix(r.Header.Get("Authorization"),"Bearer ")||r.URL.Path=="/health"{admin.ServeHTTP(w,r);return}
 a,ok:=s.match(r);if !ok{admin.ServeHTTP(w,r);return}
 if !sameOrigin(r)||!operatorAllowed(a,r){fail(w,403,"operator role denied");return}
 id:=r.Header.Get("X-GramRift-Profile");if id!=""&&id!=a.Profile&&r.URL.Path!="/app/access"{fail(w,403,"operator profile denied");return}
 r=r.Clone(context.WithValue(r.Context(),operatorContext{},a));r.Header.Set("X-GramRift-Profile",a.Profile);next.ServeHTTP(w,r)
})}
