package main

import(
 "context"
 "encoding/json"
 "errors"
 "io/fs"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "sync"
 "time"
)

type opsConfig struct {
 HealthMinutes int `json:"health_minutes"`
 LogHours int `json:"log_hours"`
}
type auditEntry struct {
 At time.Time `json:"at"`
 Profile string `json:"profile"`
 Event string `json:"event"`
 Status string `json:"status"`
}
type checkResult struct {
 At time.Time `json:"at"`
 State string `json:"state"`
 Validation string `json:"validation"`
}
type operations struct{
 mu sync.Mutex
 dir string
 started time.Time
 config opsConfig
 logs []auditEntry
 health map[string]checkResult
 alerts map[string]auditEntry
 incidents []connectionIncident
 storageAt time.Time
 storageBytes int64
 storagePartial bool
}
func atomicJSON(path string,value any)error{
 b,e:=json.MarshalIndent(value,"","  ");if e!=nil{return e}
 t,e:=os.CreateTemp(filepath.Dir(path),".ops-*");if e!=nil{return e}
 name:=t.Name();defer os.Remove(name)
 if _,e=t.Write(b);e!=nil{t.Close();return e};if e=t.Sync();e!=nil{t.Close();return e};if e=t.Close();e!=nil{return e};return os.Rename(name,path)
}
func validOps(c opsConfig)bool{return (c.HealthMinutes==0||c.HealthMinutes>=15&&c.HealthMinutes<=1440)&&c.LogHours>=1&&c.LogHours<=168}
func openOperations(dir string)(*operations,error){
 o:=&operations{dir:dir,started:time.Now(),config:opsConfig{HealthMinutes:0,LogHours:24},health:map[string]checkResult{},alerts:map[string]auditEntry{}}
 b,e:=os.ReadFile(filepath.Join(dir,"operations.json"));if e==nil{if e=json.Unmarshal(b,&o.config);e!=nil||!validOps(o.config){return nil,errors.New("invalid operations settings")}}else if !os.IsNotExist(e){return nil,e}
 if b,e:=os.ReadFile(filepath.Join(dir,"audit.json"));e==nil&&len(b)<=2<<20{if json.Unmarshal(b,&o.logs)!=nil{o.logs=nil};o.trim()}
 if b,e:=os.ReadFile(filepath.Join(dir,"connection-alerts.json"));e==nil&&len(b)<=2<<20{if json.Unmarshal(b,&o.incidents)!=nil{o.incidents=nil}}
 o.trimIncidents()
 // A restart ends the observation window; do not claim the previous incident recovered.
 for i:=range o.incidents{if o.incidents[i].ResolvedAt==nil{now:=time.Now().UTC();o.incidents[i].ResolvedAt=&now;o.incidents[i].Resolution="Observation ended on gateway restart; recovery not verified"}}
 return o,nil
}
func(o *operations) get()opsConfig{o.mu.Lock();defer o.mu.Unlock();return o.config}
func(o *operations) update(c opsConfig)error{
 if !validOps(c){return errors.New("health interval must be 0 or 15–1440 minutes; log retention 1–168 hours")}
 o.mu.Lock();defer o.mu.Unlock();if e:=atomicJSON(filepath.Join(o.dir,"operations.json"),c);e!=nil{return e};o.config=c;o.trim();o.trimIncidents();return nil
}
func(o *operations) trim(){
 cutoff:=time.Now().Add(-time.Duration(o.config.LogHours)*time.Hour)
 i:=0;for i<len(o.logs)&&o.logs[i].At.Before(cutoff){i++}
 if len(o.logs)-i>2000{i=len(o.logs)-2000}
 if i>0{o.logs=append([]auditEntry(nil),o.logs[i:]...)}
}
func(o *operations) record(profile,event,status string){o.mu.Lock();defer o.mu.Unlock();o.logs=append(o.logs,auditEntry{time.Now().UTC(),profile,event,status});o.trim()}
func(o *operations) recent()[]auditEntry{o.mu.Lock();defer o.mu.Unlock();o.trim();out:=make([]auditEntry,len(o.logs));for i:=range o.logs{out[len(out)-i-1]=o.logs[i]};return out}
func(o *operations) checks()map[string]checkResult{o.mu.Lock();defer o.mu.Unlock();out:=map[string]checkResult{};for k,v:=range o.health{out[k]=v};return out}
func(o *operations) monitor(ctx context.Context,p *profileManager){
 tick:=time.NewTicker(time.Minute);defer tick.Stop();defer o.flush()
 previous:=map[string]string{}
 last:=map[string]time.Time{}
 for{select{case <-ctx.Done():return;case <-tick.C:
  o.flush();cfg:=o.get()
  for _,row:=range p.list(){
   if row["archived"]==true{continue};id,_:=row["id"].(string);v:=p.lookup(id);if v==nil{continue}
   st:=v.g.Status();state,_:=st["state"].(string);active,_:=st["active"].(bool)
   if previous[id]!=state{
    o.record(id,"session_state",state)
    switch state{case "SESSION_EXPIRED","FAILED","RATE_LIMITED","PROTOCOL_INCOMPATIBLE","RELOGIN_REQUIRED":o.observeAlert(id,state,v.g.Diagnostics());case "DISCONNECTED":if previous[id]=="CONNECTED"||previous[id]=="RECONNECTING"{o.observeAlert(id,state,v.g.Diagnostics())};case "CONNECTED":o.clearAlert(id)}
    previous[id]=state
   }
   o.reconcileAlert(id,state)
   o.autoReconnect(p,id,v,state,active)
   if cfg.HealthMinutes==0||state!="CONNECTED"||time.Since(last[id])<time.Duration(cfg.HealthMinutes)*time.Minute{continue}
   last[id]=time.Now();c,cancel:=context.WithTimeout(ctx,20*time.Second);e:=v.g.Validate(c);cancel()
   result:="passed";if e!=nil{result="failed"}
   o.mu.Lock();o.health[id]=checkResult{time.Now().UTC(),state,result};o.mu.Unlock();o.record(id,"session_validation",result);if e!=nil{o.observeAlert(id,"VALIDATION_FAILED",v.g.Diagnostics())}else if v.g.Status()["state"]=="CONNECTED"{o.clearAlert(id)}
  }
 }}
}
func(o *operations) autoReconnect(p *profileManager,id string,v *runtimeProfile,state string,active bool){
 if state=="FAILED"&&!active&&p.autoReconnectEnabled(id,v)&&v.g.Start(false)==nil{o.record(id,"session_reconnect","automatic")}
}
func(o *operations) system()map[string]any{
 var m runtime.MemStats;runtime.ReadMemStats(&m)
 out:=map[string]any{"os":runtime.GOOS,"architecture":runtime.GOARCH,"logical_cpus":runtime.NumCPU(),"uptime_seconds":int64(time.Since(o.started).Seconds()),"go_heap_bytes":m.HeapAlloc,"go_runtime_bytes":m.Sys,"goroutines":runtime.NumGoroutine()}
 for k,v:=range platformMetrics(o.dir){out[k]=v};size,partial:=o.storageUsage();out["data_directory_bytes"]=size;out["data_scan_partial"]=partial;return out
}
func(o *operations) audit(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 // Store only bounded, predefined operation categories, never paths, query strings or bodies.
 if r.Method!="GET"&&r.Method!="HEAD"&&r.Method!="OPTIONS"{
  cat:="configuration";switch{case strings.HasPrefix(r.URL.Path,"/send/")||strings.HasPrefix(r.URL.Path,"/api/v1/messages/"):cat="message_action";case strings.HasPrefix(r.URL.Path,"/chat/"):cat="chat_action";case strings.Contains(r.URL.Path,"session")||r.URL.Path=="/app/login"||r.URL.Path=="/app/reconnect"||r.URL.Path=="/app/disconnect":cat="session_action"}
  id:=r.Header.Get("X-GramRift-Profile");if id==""{id="default"};if id=="default"||profileID.MatchString(id){o.record(id,cat,"requested")}
 }
 next.ServeHTTP(w,r)
})}

func(o *operations) setAlert(id,status string){o.observeAlert(id,status,nil)}
func(o *operations) clearAlert(id string){o.resolveIncident(id,"Connection or session validation recovered")}
func(o *operations) activeAlerts(p *profileManager)[]auditEntry{
 // Filter deleted and archived profiles without holding both manager locks.
 for _,row:=range p.list(){id,_:=row["id"].(string);if row["archived"]==true{o.resolveIncident(id,"Profile archived; observation ended");continue};if v:=p.lookup(id);v!=nil{state,_:=v.g.Status()["state"].(string);o.reconcileAlert(id,state)}}
 o.mu.Lock();a:=[]auditEntry{};for _,v:=range o.alerts{a=append(a,v)};o.mu.Unlock()
 out:=[]auditEntry{};for _,v:=range a{if p.lookup(v.Profile)!=nil{out=append(out,v)}};return out
}

func(o *operations) flush(){
 o.mu.Lock();defer o.mu.Unlock();o.trim()
 if e:=atomicJSON(filepath.Join(o.dir,"audit.json"),o.logs);e!=nil{log.Print("could not persist operations audit")}
 o.persistIncidents()
}
func(o *operations) storageUsage()(int64,bool){
 o.mu.Lock();if time.Since(o.storageAt)<time.Minute{b,p:=o.storageBytes,o.storagePartial;o.mu.Unlock();return b,p};o.mu.Unlock()
 var total int64;count:=0;partial:=false
 err:=filepath.WalkDir(o.dir,func(path string,d fs.DirEntry,e error)error{
  if e!=nil{partial=true;return nil};count++;if count>20000{partial=true;return fs.SkipAll}
  if d.Type().IsRegular(){if info,e:=d.Info();e==nil{total+=info.Size()}else{partial=true}}
  return nil
 });if err!=nil{partial=true}
 o.mu.Lock();defer o.mu.Unlock();o.storageAt=time.Now();o.storageBytes=total;o.storagePartial=partial;return total,partial
}
