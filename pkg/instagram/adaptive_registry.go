package instagram

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "os"
 "reflect"
 "path/filepath"
 "sort"
 "sync"
 "time"
 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

// Adaptive registry is isolated by profile AND account. Only explicitly
// allowlisted and semantically validated read contracts can be hot-reloaded. Mutations are never learned
// from untrusted capture files or replayed after a failure.
type AdaptiveDocument struct{
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 At time.Time `json:"at"`
 Action string `json:"action,omitempty"`
 ReadFlags map[string]bool `json:"read_feature_flags,omitempty"`
 ResponseLayout string `json:"response_layout,omitempty"`
}
type ProtocolHealth struct{
 Operation string `json:"operation"`
 Document string `json:"doc_id"`
 Path string `json:"path"`
 State string `json:"state"`
 OK uint64 `json:"ok"`
 Failed uint64 `json:"failed"`
 At time.Time `json:"at"`
 SemanticOK uint64 `json:"semantic_ok,omitempty"`
 SemanticFailed uint64 `json:"semantic_failed,omitempty"`
}
type adaptiveDisk struct{
 Active map[string]AdaptiveDocument `json:"active"`
 Previous map[string]AdaptiveDocument `json:"previous,omitempty"`
 History []AdaptiveDocument `json:"history"`
}
type AdaptiveRegistry struct{
 mu sync.Mutex
 path string
 data adaptiveDisk
 health map[string]ProtocolHealth
 autopilotObservations []autopilot.Observation
}
func adaptiveKey(name,path string)string{return name+"|"+path}
// AdaptiveReadContract describes a fixed, compiled read adapter. Captures
// may change its document identifier, not its code, host or write behavior.
type AdaptiveReadContract struct{
 Operation string `json:"operation"`
 Path string `json:"path"`
 Feature string `json:"feature"`
 RequiresOwnedMedia bool `json:"requires_owned_media"`
}
func AdaptiveReadContracts()[]AdaptiveReadContract{
 return []AdaptiveReadContract{
  {profileInitialPostsProfile.Name,profileInitialPostsProfile.Path,"Profile posts initial page",false},
  {profilePostsProfile.Name,profilePostsProfile.Path,"Profile posts pagination",false},
  {profileReelsProfile.Name,profileReelsProfile.Path,"Profile Reels",false},
  {profileReelsProfile.Name,"/api/graphql","Profile Reels (API path)",false},
  {modernStoryReadProfile.Name,modernStoryReadProfile.Path,"Stories",false},
  {postReadProfile.Name,postReadProfile.Path,"Post readback",true},
  {postActionReadProfile.Name,postActionReadProfile.Path,"Post readback alternative",true},
  {"PolarisDirectInboxQuery","/api/graphql","Inbox",false},
  {noteTrayProfile.Name,noteTrayProfile.Path,"Notes",false},
  {savedCollectionsProfile.Name,savedCollectionsProfile.Path,"Saved collections",false},
  {stickerTrayProfile.Name,stickerTrayProfile.Path,"Stickers",false},
 }
}
func adaptiveAllowed(name,path string)bool{
 for _,contract:=range AdaptiveReadContracts(){if contract.Operation==name&&contract.Path==path{return true}}
 return false
}
func OpenAdaptiveRegistry(dir,account string)(*AdaptiveRegistry,error){
 if !ValidThreadID(account){return nil,ErrAuth}
 a:=&AdaptiveRegistry{path:filepath.Join(dir,"adaptive-"+account+".json"),data:adaptiveDisk{Active:map[string]AdaptiveDocument{}},health:map[string]ProtocolHealth{}}
 f,e:=os.Open(a.path);if os.IsNotExist(e){return a,nil};if e!=nil{return nil,e};defer f.Close()
 info,e:=f.Stat();if e!=nil||info.Size()>256*1024{return nil,ErrDrift}
 var d adaptiveDisk;if json.NewDecoder(f).Decode(&d)!=nil||d.Active==nil||len(d.Active)>len(AdaptiveReadContracts())||len(d.Previous)>len(AdaptiveReadContracts())||len(d.History)>100{return nil,ErrDrift}
 for k,v:=range d.Active{if k!=adaptiveKey(v.Operation,v.Path)||!adaptiveAllowed(v.Operation,v.Path)||!docPattern.MatchString(v.Document)||!validPostFlags(v.Operation,v.ReadFlags)||!autopilot.LayoutAllowed(v.Operation,v.Path,v.ResponseLayout){return nil,ErrDrift}}
 for k,v:=range d.Previous{if k!=adaptiveKey(v.Operation,v.Path)||!adaptiveAllowed(v.Operation,v.Path)||!docPattern.MatchString(v.Document)||!validPostFlags(v.Operation,v.ReadFlags)||!autopilot.LayoutAllowed(v.Operation,v.Path,v.ResponseLayout){return nil,ErrDrift}}
 for _,v:=range d.History{if !adaptiveAllowed(v.Operation,v.Path)||!docPattern.MatchString(v.Document)||!validPostFlags(v.Operation,v.ReadFlags)||!autopilot.LayoutAllowed(v.Operation,v.Path,v.ResponseLayout){return nil,ErrDrift}}
 a.data=d;return a,nil
}
func(a *AdaptiveRegistry) resolve(name,path,id string)string{
 if a==nil{return id};a.mu.Lock();defer a.mu.Unlock()
 if v,ok:=a.data.Active[adaptiveKey(name,path)];ok{return v.Document};return id
}
func(a *AdaptiveRegistry) resolveRead(name,path,id string,vars Object)(string,Object){
 doc,resolved,_:=a.resolveReadTracked(name,path,id,vars);return doc,resolved
}
func(a *AdaptiveRegistry) resolveReadTracked(name,path,id string,vars Object)(string,Object,string){
 doc,v,rev,_:=a.resolveReadContract(name,path,id,vars);return doc,v,rev
}
func(a *AdaptiveRegistry) resolveReadContract(name,path,id string,vars Object)(string,Object,string,string){
 if a==nil{return id,vars,"",""};a.mu.Lock();defer a.mu.Unlock()
 revision:="";if autopilot.RepairAllowed(name,path){revision=a.revisionLocked(name,path)}
 if v,ok:=a.data.Active[adaptiveKey(name,path)];ok{return v.Document,mergePostFlags(name,vars,v.ReadFlags),revision,v.ResponseLayout}
 return id,mergePostFlags(name,vars,autopilot.BaselineFlags(name,path,id)),revision,""
}
func(a *AdaptiveRegistry) activeDocument(name,path string)string{
 if a==nil{return ""};a.mu.Lock();defer a.mu.Unlock()
 return a.data.Active[adaptiveKey(name,path)].Document
}
func(a *AdaptiveRegistry) observe(name,path,id string,e error){a.observeRevision(name,path,id,"",e)}
func(a *AdaptiveRegistry) observeRevision(name,path,id,revision string,e error){
 if a==nil||!captureOperation.MatchString(name)||!docPattern.MatchString(id){return}
 if path!="/api/graphql"&&path!="/graphql/query"&&path!="/api/v1/web/graphql"{return}
 a.mu.Lock();defer a.mu.Unlock();k:=adaptiveKey(name,path);v:=a.health[k]
 if v.Operation==""&&len(a.health)>=250{return}
 v.Operation=name;v.Path=path;v.Document=id;v.At=time.Now().UTC()
 switch{case e==nil:v.OK++;v.State="response_ok"
 case errors.Is(e,ErrAuth):v.Failed++;v.State="authentication"
 case errors.Is(e,ErrRate):v.Failed++;v.State="rate_limited"
 case errors.Is(e,ErrDrift):v.Failed++;v.State="contract_suspect"
 default:v.Failed++;v.State="transport_or_other"}
 a.health[k]=v
 if adaptiveAllowed(name,path)&&e!=nil{
  kind:=ClassifyAutopilotError(e,false)
  a.appendAutopilotObservation(name,path,id,kind,revision)
 }
}
func(a *AdaptiveRegistry) observeSemantic(name,path string,e error){
 if a==nil||!adaptiveAllowed(name,path){return}
 a.mu.Lock();defer a.mu.Unlock();k:=adaptiveKey(name,path);v:=a.health[k]
 if v.Operation==""&&len(a.health)>=250{return}
 v.Operation=name;v.Path=path;v.At=time.Now().UTC()
 if e==nil{v.SemanticOK++;v.State="semantic_ok"}else{v.SemanticFailed++;v.State="semantic_mismatch"}
 a.health[k]=v
 // Generic decoder failures can be identity mismatches or incomplete data;
 // only explicit schema errors are eligible for incident detection.
 kind:=ClassifyAutopilotError(e,true)
 // Exact own-account decoder drift is recorded separately with its revision.
 if errors.Is(e,errOwnReadShape){kind="semantic_unconfirmed"}
 a.appendAutopilotObservation(name,path,v.Document,kind)
}
func(c *Client) observeReadDecode(operation,path string,e error){
 if c.adaptive!=nil{c.adaptive.observeSemantic(operation,path,e)}
}
func(a *AdaptiveRegistry) Snapshot()Object{
 a.mu.Lock();defer a.mu.Unlock()
 health:=make([]ProtocolHealth,0,len(a.health));for _,v:=range a.health{health=append(health,v)}
 sort.Slice(health,func(i,j int)bool{return health[i].Operation<health[j].Operation})
 active:=make([]AdaptiveDocument,0,len(a.data.Active));for _,v:=range a.data.Active{active=append(active,v)}
 return Object{"health":health,"active":active,"history":append([]AdaptiveDocument{},a.data.History...),"policy":"validated_read_contracts_only"}
}
func(a *AdaptiveRegistry) persist(next adaptiveDisk)error{
 f,e:=os.CreateTemp(filepath.Dir(a.path),".adaptive-*");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 if e=json.NewEncoder(f).Encode(next);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 if e=os.Rename(name,a.path);e!=nil{return e};a.data=next;return nil
}
func(a *AdaptiveRegistry) copyDisk()adaptiveDisk{
 next:=adaptiveDisk{Active:map[string]AdaptiveDocument{},Previous:map[string]AdaptiveDocument{},History:append([]AdaptiveDocument{},a.data.History...)}
 for k,v:=range a.data.Active{next.Active[k]=v};for k,v:=range a.data.Previous{next.Previous[k]=v};return next
}
func appendAdaptiveHistory(d *adaptiveDisk,v AdaptiveDocument){
 d.History=append(d.History,v);if len(d.History)>100{d.History=d.History[len(d.History)-100:]}
}
func adaptiveBaseline(name string)string{if name==postReadProfile.Name{return postReadProfile.Document};if name==modernStoryReadProfile.Name{return modernStoryReadProfile.Document};if name==noteTrayProfile.Name{return noteTrayProfile.Document};if name==savedCollectionsProfile.Name{return savedCollectionsProfile.Document};if name==stickerTrayProfile.Name{return stickerTrayProfile.Document};if name==profilePostsProfile.Name{return profilePostsProfile.Document};if name==profileInitialPostsProfile.Name{return profileInitialPostsProfile.Document};return ""}
func(a *AdaptiveRegistry) activate(v AdaptiveDocument)error{
 a.mu.Lock();defer a.mu.Unlock();return a.activateLocked(v)
}
func(a *AdaptiveRegistry) activateLocked(v AdaptiveDocument)error{
 k:=adaptiveKey(v.Operation,v.Path)
 if !autopilot.LayoutAllowed(v.Operation,v.Path,v.ResponseLayout){return ErrDrift}
 if old,ok:=a.data.Active[k];ok&&old.Document==v.Document&&old.ResponseLayout==v.ResponseLayout&&reflect.DeepEqual(old.ReadFlags,v.ReadFlags){return nil}
 if _,ok:=a.data.Active[k];!ok&&adaptiveBaseline(v.Operation)==v.Document&&len(v.ReadFlags)==0&&v.ResponseLayout==""{return nil}
 next:=a.copyDisk()
 if old,ok:=next.Active[k];ok{next.Previous[k]=old}else{delete(next.Previous,k)}
 v.Action="activate";next.Active[k]=v;appendAdaptiveHistory(&next,v);return a.persist(next)
}
func(a *AdaptiveRegistry) rollbackLocked(name,path,expected string)error{
 k:=adaptiveKey(name,path);old,ok:=a.data.Active[k];if !ok||expected!=""&&old.Document!=expected{return nil}
 next:=a.copyDisk();target:=AdaptiveDocument{Operation:name,Path:path,Document:adaptiveBaseline(name),At:time.Now().UTC(),Action:"rollback"}
 if prior,ok:=next.Previous[k];ok{target.Document=prior.Document;next.Active[k]=prior}else{delete(next.Active,k);if target.Document==""{target.Document=old.Document;target.Action="disable"}}
 delete(next.Previous,k);appendAdaptiveHistory(&next,target);return a.persist(next)
}
func(a *AdaptiveRegistry) Rollback(name,path string)error{
 if !adaptiveAllowed(name,path){return ErrDrift}
 a.mu.Lock();defer a.mu.Unlock();return a.rollbackLocked(name,path,"")
}
// Only explicit schema mismatches trigger local rollback. No network retry,
// mutation, session refresh or bypass of account restrictions is performed.
func(a *AdaptiveRegistry) rollbackOnDrift(name,path,id string,e error){a.rollbackOnDriftRevision(name,path,id,"",e)}
func(a *AdaptiveRegistry) rollbackOnDriftRevision(name,path,id,revision string,e error){
 if !adaptiveAllowed(name,path)||!storySchemaFallback(e){return}
 a.mu.Lock();defer a.mu.Unlock()
 if revision!=""&&a.revisionLocked(name,path)!=revision{return}
 _ =a.rollbackLocked(name,path,id)
}
type adaptiveProbeKey struct{}
func(c *Client) AdaptiveSnapshot()Object{if c.adaptive==nil{return Object{"available":false}};return c.adaptive.Snapshot()}
func(c *Client) AdaptiveRollback(name,path string)error{if c.adaptive==nil{return ErrDrift};return c.adaptive.Rollback(name,path)}
func(c *Client) ValidateAdaptive(ctx context.Context,operation,path,doc,ownMedia string,observed ...map[string]bool)error{
 if e:=c.probeAdaptive(ctx,operation,path,doc,ownMedia,false,observed...);e!=nil{return e}
 var flags map[string]bool;if len(observed)>0{flags=observed[0]}
 return c.adaptive.activate(AdaptiveDocument{Operation:operation,Path:path,Document:doc,At:time.Now().UTC(),ReadFlags:flags})
}
func(c *Client) probeAdaptive(ctx context.Context,operation,path,doc,ownMedia string,strict bool,observed ...map[string]bool)error{
 if c.adaptive==nil||!adaptiveAllowed(operation,path)||!docPattern.MatchString(doc){return ErrDrift}
 account:=c.Session().AccountID;if !ValidThreadID(account){return ErrAuth}
 var flags map[string]bool
 if len(observed)>0{flags=observed[0]};if !validPostFlags(operation,flags){return ErrDrift}
 probe:=context.WithValue(ctx,adaptiveProbeKey{},true)
 switch operation{
 case modernStoryReadProfile.Name:
  raw,e:=c.queryAtPath(probe,doc,operation,modernStoryVariables([]string{account}),Origin+"/",path);if e!=nil{return e}
  if _,e=decodeStoryBatch(raw,[]string{account});e!=nil{return e}
 case postReadProfile.Name,postActionReadProfile.Name:
  target,e:=c.resolveOwnedValidationTarget(ctx,account,ownMedia);if e!=nil{return e}
  raw,e:=c.queryAtPath(probe,doc,operation,mergePostFlags(operation,postReadVariables(operation,target.Code),flags),Origin+"/"+target.Path+"/"+target.Code+"/",path);if e!=nil{return e}
  if e=verifyValidationPost(raw,target,account);e!=nil{return e}
 case "PolarisDirectInboxQuery":
  raw,e:=c.queryAtPath(probe,doc,operation,inboxReadVariables(c.Session().DeviceID),InboxURL,path);if e!=nil{return e}
  if _,e=decodeInboxRead(raw);e!=nil{return e}
 case noteTrayProfile.Name:
  raw,e:=c.queryAtPath(probe,doc,operation,Object{},InboxURL,path);if e!=nil{return e}
  if _,e=decodeNotes(raw,account);e!=nil{return e}
 case savedCollectionsProfile.Name:
  raw,e:=c.queryAtPath(probe,doc,operation,savedCollectionVariables(),Origin+"/",path);if e!=nil{return e}
  if _,e=decodeSavedCollections(raw);e!=nil{return e}
 case stickerTrayProfile.Name:
  raw,e:=c.queryAtPath(probe,doc,operation,Object{"search_query":""},InboxURL,path);if e!=nil{return e}
  if _,e=decodeStickerTray(raw);e!=nil{return e}
 case profileReelsProfile.Name:
  username,e:=c.profileUsername(probe,account);if e!=nil{return e}
  raw,e:=c.queryAtPath(probe,doc,operation,mergePostFlags(operation,profileReelsVariables(username,""),flags),Origin+"/"+username+"/reels/",path);if e!=nil{return e}
  decoded,e:=decodeProfileReels(raw,username,account,"");if e!=nil{return e}
  if len(decoded["items"].([]any))==0{return ErrValidationPostRequired}
  if strict{
   if e=checkAutopilotPage(raw,decoded,"xdt_api__v1__clips__user__connection_v2");e!=nil{return e}
   if cursor:=Str(decoded["next_max_id"]);cursor!=""{
    raw2,e:=c.queryAtPath(probe,doc,operation,mergePostFlags(operation,profileReelsVariables(username,cursor),flags),Origin+"/"+username+"/reels/",path);if e!=nil{return e}
    next,e:=decodeProfileReels(raw2,username,account,cursor);if e!=nil{return e}
    if len(next["items"].([]any))==0{return ErrValidationPostRequired}
    if e=checkAutopilotPage(raw2,next,"xdt_api__v1__clips__user__connection_v2");e!=nil{return e}
    if e=checkAutopilotDisjoint(decoded,next);e!=nil{return e}
   }
  }
 case profilePostsProfile.Name,profileInitialPostsProfile.Name:
  username,e:=c.profileUsername(probe,account);if e!=nil{return e}
  if strict&&operation==profilePostsProfile.Name{
   // A pagination document must be validated on a real cursor from the
   // current own initial page, never on a fabricated or empty cursor.
   initial:=profileInitialPostsProfile
   initialDoc,initialVars,initialRevision,initialLayout:=c.adaptive.resolveReadContract(initial.Name,initial.Path,initial.Document,profileInitialPostsVariables(username))
   raw,e:=c.queryAtPath(withReadLayoutProbe(probe,initial.Name,initial.Path,initialDoc,initialLayout),initialDoc,initial.Name,initialVars,Origin+"/"+username+"/",initial.Path);if e!=nil{return e}
   first,e:=decodeProfilePosts(raw,username,account,"");if e!=nil{return e}
   if e=checkAutopilotPage(raw,first,layoutRoot(initial.Name));e!=nil{return e}
   cursor:=Str(first["next_max_id"]);if cursor==""||len(first["items"].([]any))==0{return ErrValidationPostRequired}
   raw2,e:=c.queryAtPath(probe,doc,operation,mergePostFlags(operation,profilePostsVariables(username,cursor),flags),Origin+"/"+username+"/",path);if e!=nil{return e}
   next,e:=decodeProfilePosts(raw2,username,account,cursor);if e!=nil{return e}
   if len(next["items"].([]any))==0{return ErrValidationPostRequired}
   if e=checkAutopilotPage(raw2,next,layoutRoot(operation));e!=nil{return e}
   if e=checkAutopilotDisjoint(first,next);e!=nil{return e}
   if c.AutopilotRevision(initial.Name,initial.Path)!=initialRevision{return ErrDrift}
   break
  }
  vars:=profilePostsVariables(username,"");if operation==profileInitialPostsProfile.Name{vars=profileInitialPostsVariables(username)}
  raw,e:=c.queryAtPath(probe,doc,operation,mergePostFlags(operation,vars,flags),Origin+"/"+username+"/",path);if e!=nil{return e}
  decoded,e:=decodeProfilePosts(raw,username,account,"");if e!=nil{return e}
  if len(decoded["items"].([]any))==0{
   if strict{return ErrValidationPostRequired}
   return errors.New("owned media required to validate profile posts contract")
  }
  if strict{
   if e=checkAutopilotPage(raw,decoded,"xdt_api__v1__feed__user_timeline_graphql_connection");e!=nil{return e}
   // Initial Feed and pagination use distinct compiled operations.
   // Validate the next page using the known pagination contract, never
   // invent cursor variables for the initial-page document.
   if cursor:=Str(decoded["next_max_id"]);cursor!=""{
    pg:=profilePostsProfile;pageVars:=profilePostsVariables(username,cursor)
    pageDoc,pageVars,pageRevision,pageLayout:=c.adaptive.resolveReadContract(pg.Name,pg.Path,pg.Document,pageVars)
    raw2,e:=c.queryAtPath(withReadLayoutProbe(probe,pg.Name,pg.Path,pageDoc,pageLayout),pageDoc,pg.Name,pageVars,Origin+"/"+username+"/",pg.Path);if e!=nil{return e}
    next,e:=decodeProfilePosts(raw2,username,account,cursor);if e!=nil{return e}
    if len(next["items"].([]any))==0{return ErrValidationPostRequired}
    if e=checkAutopilotPage(raw2,next,"xdt_api__v1__feed__user_timeline_graphql_connection");e!=nil{return e}
    if e=checkAutopilotDisjoint(decoded,next);e!=nil{return e}
    if c.AutopilotRevision(pg.Name,pg.Path)!=pageRevision{return ErrDrift}
   }
  }
 default:return ErrDrift
 }
 if c.Session().AccountID!=account{return ErrAuth}
 return ctx.Err()
}

// Configure before the Client is published to other goroutines. A damaged
// optional registry must not take down the established gateway transport.
func(c *Client) EnableAdaptiveRegistry(dir string)error{
 account:=c.Session().AccountID
 c.mediaIndex=openMediaIdentityIndex(dir,account)
 a,e:=OpenAdaptiveRegistry(dir,account);if e!=nil{return e};c.adaptive=a;return nil
}

func(a *AdaptiveRegistry) observeHTTP(method,path string,e error){
 if a==nil||path==""{return}
 a.mu.Lock();defer a.mu.Unlock();name:=method+" "+path;k:=adaptiveKey(name,path);v:=a.health[k]
 if v.Operation==""&&len(a.health)>=250{return}
 v.Operation=name;v.Path=path;v.At=time.Now().UTC()
 switch{case e==nil:v.OK++;v.State="http_response_ok"
 case errors.Is(e,ErrAuth):v.Failed++;v.State="authentication"
 case errors.Is(e,ErrRate):v.Failed++;v.State="rate_limited"
 case errors.Is(e,ErrDrift):v.Failed++;v.State="contract_suspect"
 default:v.Failed++;v.State="transport_or_other"}
 a.health[k]=v
}

// Called with registry mutex held. Only fixed operation/path/document and
// categorical evidence are retained, never request or response content.
func(a *AdaptiveRegistry) appendAutopilotObservation(name,path,id,kind string,revisions ...string){
 now:=time.Now().UTC()
 if n:=len(a.autopilotObservations);n>0&&!now.After(a.autopilotObservations[n-1].At){now=a.autopilotObservations[n-1].At.Add(time.Nanosecond)}
 revision:="";if len(revisions)>0{revision=revisions[0]}
 row:=autopilot.Observation{Operation:name,Path:path,Document:id,Kind:kind,At:now,Revision:revision}
 if !row.Valid(){return}
 if len(a.autopilotObservations)>=autopilot.MaxObservations{
  copy(a.autopilotObservations,a.autopilotObservations[1:])
  a.autopilotObservations=a.autopilotObservations[:autopilot.MaxObservations-1]
 }
 a.autopilotObservations=append(a.autopilotObservations,row)
}
func(c *Client) AutopilotObservations()[]autopilot.Observation{
 if c.adaptive==nil{return nil}
 a:=c.adaptive;a.mu.Lock();defer a.mu.Unlock()
 return append([]autopilot.Observation(nil),a.autopilotObservations...)
}

// Revision includes the active immutable document (including its activation time
// and observed flags). The default sentinel is scoped to operation and path.
func(a *AdaptiveRegistry) revisionLocked(operation,path string)string{
 v,ok:=a.data.Active[adaptiveKey(operation,path)]
 return adaptiveRevision(operation,path,v,ok)
}
func adaptiveRevision(operation,path string,v AdaptiveDocument,ok bool)string{
 baseline:=adaptiveBaseline(operation);if operation==profileReelsProfile.Name&&path==profileReelsProfile.Path{baseline=profileReelsProfile.Document}
 if flags:=autopilot.BaselineFlags(operation,path,baseline);len(flags)>0{b,_:=json.Marshal(flags);h:=sha256.Sum256(b);baseline+=":"+hex.EncodeToString(h[:])}
 b,_:=json.Marshal(struct{Operation,Path,Baseline string;Validator int;Active bool;Document AdaptiveDocument}{operation,path,baseline,autopilot.ValidatorVersion,ok,v})
 h:=sha256.Sum256(b);return hex.EncodeToString(h[:])
}
func(c *Client) AutopilotRevision(operation,path string)string{
 if c.adaptive==nil||!autopilot.RepairAllowed(operation,path){return ""}
 a:=c.adaptive;a.mu.Lock();defer a.mu.Unlock()
 // Do not promote the default Reels route while the alternate route is active.
 if operation==profileReelsProfile.Name&&path==profileReelsProfile.Path&&a.data.Active[adaptiveKey(operation,"/api/graphql")].Document!=""{return ""}
 return a.revisionLocked(operation,path)
}
func(c *Client) AutopilotActive(operation,path,doc string,flags map[string]bool,layouts ...string)bool{
 layout:="";if len(layouts)>0{layout=layouts[0]}
 if c.adaptive==nil||!autopilot.RepairAllowed(operation,path){return false}
 a:=c.adaptive;a.mu.Lock();defer a.mu.Unlock()
 v,ok:=a.data.Active[adaptiveKey(operation,path)]
 return ok&&v.Document==doc&&v.ResponseLayout==layout&&sameReadFlags(v.ReadFlags,flags)
}
func sameReadFlags(a,b map[string]bool)bool{
 if len(a)!=len(b){return false};for k,v:=range a{if x,ok:=b[k];!ok||x!=v{return false}};return true
}
type AutopilotProof struct{
 registry *AdaptiveRegistry
 client *Client
 account,base string
 document AdaptiveDocument
 checked time.Time
}
func(c *Client) ProbeAutopilotRead(ctx context.Context,account,operation,path,doc,base string,flags map[string]bool,layouts ...string)(*AutopilotProof,error){
 layout:="";if len(layouts)>0{layout=layouts[0]};if len(layouts)>1||!autopilot.LayoutAllowed(operation,path,layout){return nil,ErrDrift}
 ctx=withReadLayoutProbe(ctx,operation,path,doc,layout)
 if !autopilot.RepairAllowed(operation,path)||!validPostFlags(operation,flags)||!docPattern.MatchString(doc)||base==""||c.AutopilotRevision(operation,path)!=base{return nil,ErrDrift}
 sess:=c.Session();if sess.AccountID!=account||!ValidThreadID(account)||!sess.Valid()||!sess.CookieExpiresAt.IsZero()&&!time.Now().Before(sess.CookieExpiresAt){return nil,ErrAuth}
 copyFlags:=map[string]bool{};for k,v:=range flags{copyFlags[k]=v};if len(copyFlags)==0{copyFlags=nil}
 if e:=c.probeAdaptive(ctx,operation,path,doc,"",true,copyFlags);e!=nil{return nil,e}
 if c.Session().AccountID!=account{return nil,ErrAuth}
 if c.AutopilotRevision(operation,path)!=base{return nil,ErrDrift}
 now:=time.Now().UTC()
 return &AutopilotProof{registry:c.adaptive,client:c,account:account,base:base,document:AdaptiveDocument{Operation:operation,Path:path,Document:doc,ReadFlags:copyFlags,ResponseLayout:layout,At:now},checked:now},nil
}
// A proof is process-local, fresh, bound to the exact registry and cannot be
// forged by JSON or Doctor. The scheduler must additionally satisfy its
// persistent canary and consent policy before calling this method.
func(c *Client) PromoteAutopilotProof(proof *AutopilotProof)(string,error){
 if proof==nil||proof.client!=c||proof.registry==nil||proof.registry!=c.adaptive||time.Since(proof.checked)<0||time.Since(proof.checked)>2*time.Minute{return "",ErrDrift}
 sess:=c.Session();if proof.account!=sess.AccountID||!sess.Valid()||!sess.CookieExpiresAt.IsZero()&&!time.Now().Before(sess.CookieExpiresAt){return "",ErrAuth}
 a:=c.adaptive;a.mu.Lock();defer a.mu.Unlock();v:=proof.document
 if !autopilot.RepairAllowed(v.Operation,v.Path)||a.revisionLocked(v.Operation,v.Path)!=proof.base{return "",ErrDrift}
 if v.Operation==profileReelsProfile.Name&&v.Path==profileReelsProfile.Path&&a.data.Active[adaptiveKey(v.Operation,"/api/graphql")].Document!=""{return "",ErrDrift}
 if e:=a.activateLocked(v);e!=nil{return "",e}
 return a.revisionLocked(v.Operation,v.Path),nil
}
// Existing decoders deduplicate for ordinary display. Autonomous validation
// is stricter: any skipped/restricted/duplicate item leaves the candidate pending.
func checkAutopilotPage(raw,decoded Object,connection string)error{
 root:=Obj(Obj(raw["data"])[connection]);edges,ok:=root["edges"].([]any)
 items,valid:=decoded["items"].([]any)
 if !ok||!valid||len(edges)!=len(items){return ErrDrift}
 return nil
}
func checkAutopilotDisjoint(a,b Object)error{
 seen:=map[string]bool{}
 for _,page:=range []Object{a,b}{
  rows,ok:=page["items"].([]any);if !ok{return ErrDrift}
  for _,raw:=range rows{v,e:=mediaIdentity(Obj(raw));if e!=nil||seen[v.PK]{return ErrDrift};seen[v.PK]=true}
 }
 return nil
}

type adaptiveReadTraceKey struct{}
type adaptiveReadTrace struct{Operation,Path,Document,Revision string}
func(c *Client) recordOwnAutopilotRead(trace *adaptiveReadTrace,e error){
 if trace==nil||trace.Revision==""||c.adaptive==nil||!autopilot.RepairAllowed(trace.Operation,trace.Path){return}
 kind:="semantic_ok"
 if e!=nil{if !errors.Is(e,errOwnReadShape){return};kind="schema_drift"}
 a:=c.adaptive;a.mu.Lock();defer a.mu.Unlock()
 a.appendAutopilotObservation(trace.Operation,trace.Path,trace.Document,kind,trace.Revision)
}
func(c *Client) RollbackAutopilotRevision(operation,path,revision string)error{
 if c.adaptive==nil||!autopilot.RepairAllowed(operation,path)||revision==""{return ErrDrift}
 a:=c.adaptive;a.mu.Lock();defer a.mu.Unlock()
 if a.revisionLocked(operation,path)!=revision{return ErrDrift}
 if a.data.Active[adaptiveKey(operation,path)].Document==""{return ErrDrift}
 return a.rollbackLocked(operation,path,"")
}

 // TargetRevision is computed from the exact immutable activation record.
 // It lets crash recovery distinguish our promotion from a manual activation
 // of the same document with a different timestamp or flags.
func(p *AutopilotProof) TargetRevision()string{
 if p==nil{return ""}
 v:=p.document;v.Action="activate"
 return adaptiveRevision(v.Operation,v.Path,v,true)
}

type ReadReviewReceipt struct{
 Operation string `json:"operation"`
 Path string `json:"path"`
 Document string `json:"doc_id"`
 Digest string `json:"evidence_digest"`
 BaseRevision string `json:"base_revision"`
 Validator int `json:"validator_version"`
 At time.Time `json:"at"`
 Status string `json:"status"`
}
// ReviewCapturedRead uses existing deterministic semantic validators without
// creating an activation proof or changing an active adaptive document.
func(c *Client) ReviewCapturedRead(ctx context.Context,account string,v autopilot.Candidate,ownMedia string)(ReadReviewReceipt,error){
 if c.adaptive==nil||!adaptiveAllowed(v.Operation,v.Path)||!docPattern.MatchString(v.Document)||!validPostFlags(v.Operation,v.Flags)||v.CapturedAt.IsZero()||v.CapturedAt.After(time.Now())||time.Since(v.CapturedAt)>autopilot.EvidenceLifetime||v.StructureHash==""{return ReadReviewReceipt{},ErrDrift}
 if c.Session().AccountID!=account||!ValidThreadID(account){return ReadReviewReceipt{},ErrAuth}
 a:=c.adaptive;a.mu.Lock();base:=a.revisionLocked(v.Operation,v.Path);a.mu.Unlock()
 if e:=c.probeAdaptive(withReadLayoutProbe(ctx,v.Operation,v.Path,v.Document,v.ResponseLayout),v.Operation,v.Path,v.Document,ownMedia,true,v.Flags);e!=nil{return ReadReviewReceipt{},e}
 if c.Session().AccountID!=account{return ReadReviewReceipt{},ErrAuth}
 a.mu.Lock();unchanged:=a.revisionLocked(v.Operation,v.Path)==base;a.mu.Unlock()
 if !unchanged{return ReadReviewReceipt{},ErrDrift}
 return ReadReviewReceipt{v.Operation,v.Path,v.Document,v.Digest(),base,autopilot.ValidatorVersion,time.Now().UTC(),"review_only"},nil
}
