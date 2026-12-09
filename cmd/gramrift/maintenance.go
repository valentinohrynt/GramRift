package main

import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "sync"
 "time"
 "github.com/valentinohrynt/GramRift/internal/webhook"
)
type maintenanceConfig struct{
 AlertURL string `json:"alert_url"`
 AlertSecret string `json:"alert_secret"`
 BackupHours int `json:"backup_hours"`
 Keep int `json:"keep"`
}
type maintenance struct{
 mu sync.Mutex
 backupMu sync.Mutex
 dir string
 config maintenanceConfig
 lastBackup time.Time
 result string
 alertSent map[string]string
 alertAttempt map[string]time.Time
}
type backupItem struct{
 Name string `json:"name"`
 Size int64 `json:"size"`
}
var snapshotName=regexp.MustCompile("^[0-9]{8}T[0-9]{6}Z-[0-9a-f]{16}\\.db$")
func openMaintenance(dir string)(*maintenance,error){
 m:=&maintenance{dir:dir,config:maintenanceConfig{Keep:3},alertSent:map[string]string{},alertAttempt:map[string]time.Time{}}
 b,e:=os.ReadFile(filepath.Join(dir,"maintenance.json"));if e==nil{if e=json.Unmarshal(b,&m.config);e!=nil{return nil,e};if e=validateMaintenance(m.config);e!=nil{return nil,e}}else if !os.IsNotExist(e){return nil,e}
 if e=os.MkdirAll(filepath.Join(dir,"backups"),0700);e!=nil{return nil,e};return m,nil
}
func validateMaintenance(c maintenanceConfig)error{
 if c.BackupHours!=0&&(c.BackupHours<6||c.BackupHours>168){return errors.New("backup interval must be 0 or 6–168 hours")}
 if c.Keep<1||c.Keep>14{return errors.New("retain 1–14 snapshots per profile")}
 if strings.ContainsAny(c.AlertURL,",\r\n") {return errors.New("one alert URL required")}
 return webhook.Validate(c.AlertURL,c.AlertSecret)
}
func(m *maintenance) get()maintenanceConfig{m.mu.Lock();defer m.mu.Unlock();return m.config}
func(m *maintenance) update(c maintenanceConfig)error{
 m.mu.Lock();defer m.mu.Unlock();c.AlertURL=strings.TrimSpace(c.AlertURL)
 if c.AlertSecret==""{c.AlertSecret=m.config.AlertSecret}
 if c.AlertURL!=""&&c.AlertSecret==""{v,e:=randomSecret();if e!=nil{return e};c.AlertSecret=v}
 if e:=validateMaintenance(c);e!=nil{return e}
 if e:=atomicJSON(filepath.Join(m.dir,"maintenance.json"),c);e!=nil{return e}
 if m.config.AlertURL!=c.AlertURL||m.config.AlertSecret!=c.AlertSecret{m.alertSent=map[string]string{};m.alertAttempt=map[string]time.Time{}}
 m.config=c;return nil
}
func(m *maintenance) public()map[string]any{
 m.mu.Lock();defer m.mu.Unlock();c:=m.config
 return map[string]any{"alert_url":c.AlertURL,"alert_secret_set":c.AlertSecret!="","backup_hours":c.BackupHours,"keep":c.Keep,"last_backup":m.lastBackup,"result":m.result}
}
func(m *maintenance) backupDir(id string)string{return filepath.Join(m.dir,"backups",id)}
func(m *maintenance) list(id string)([]backupItem,error){
 out:=[]backupItem{};entries,e:=os.ReadDir(m.backupDir(id));if os.IsNotExist(e){return out,nil};if e!=nil{return nil,e}
 for _,entry:=range entries{if !snapshotName.MatchString(entry.Name())||!entry.Type().IsRegular(){continue};info,e:=entry.Info();if e!=nil{return nil,e};out=append(out,backupItem{entry.Name(),info.Size()})}
 sort.Slice(out,func(i,j int)bool{return out[i].Name>out[j].Name});return out,nil
}
func(m *maintenance) snapshot(ctx context.Context,p *runtimeProfile)(string,error){
 m.backupMu.Lock();defer m.backupMu.Unlock()
 c:=m.get();dir:=m.backupDir(p.id);if e:=os.MkdirAll(dir,0700);e!=nil{return "",e}
 // Limit each online snapshot to 256 MiB. VACUUM INTO requires temporary space.
 if info,e:=os.Stat(filepath.Join(p.dir,"gateway.db"));e!=nil||info.Size()>256<<20{return "",errors.New("database unavailable or too large for online backup")}
 if info,e:=os.Stat(filepath.Join(p.dir,"gateway.db-wal"));e==nil&&info.Size()>256<<20{return "",errors.New("WAL too large for online backup")}
 tmp,e:=os.MkdirTemp(dir,".snapshot-*");if e!=nil{return "",e};defer os.RemoveAll(tmp)
 path,e:=p.s.Snapshot(ctx,tmp);if e!=nil{return "",e}
 info,e:=os.Stat(path);if e!=nil||info.Size()>256<<20{return "",errors.New("snapshot exceeds 256 MiB")}
 secret,e:=randomSecret();if e!=nil{return "",e};name:=time.Now().UTC().Format("20060102T150405Z")+"-"+secret[:16]+".db"
 if e=os.Rename(path,filepath.Join(dir,name));e!=nil{return "",e}
 list,e:=m.list(p.id);if e!=nil{return name,e}
 if len(list)>c.Keep{for _,old:=range list[c.Keep:]{if e=os.Remove(filepath.Join(dir,old.Name));e!=nil{return name,e}}}
 return name,nil
}
func(m *maintenance) run(ctx context.Context,p *profileManager,o *operations){
 tick:=time.NewTicker(time.Minute);defer tick.Stop()
 for{select{case <-ctx.Done():return;case <-tick.C:
  cfg:=m.get()
  if cfg.AlertURL!=""{
   active:=o.activeAlerts(p);seen:=map[string]bool{}
   for _,a:=range active{
    if ctx.Err()!=nil{return};seen[a.Profile]=true;fingerprint:=a.Status+" "+a.At.String()
    m.mu.Lock();sent:=m.alertSent[a.Profile]==fingerprint;recent:=time.Since(m.alertAttempt[a.Profile])<15*time.Minute;if !sent&&!recent{m.alertAttempt[a.Profile]=time.Now()};m.mu.Unlock()
    if sent||recent{continue}
    c,cancel:=context.WithTimeout(ctx,15*time.Second);e:=webhook.SessionAlert(c,cfg.AlertURL,cfg.AlertSecret,a.Profile,a.Status);cancel()
    if e==nil{m.mu.Lock();if m.config.AlertURL==cfg.AlertURL&&m.config.AlertSecret==cfg.AlertSecret{m.alertSent[a.Profile]=fingerprint};m.mu.Unlock();o.record(a.Profile,"external_alert","delivered")}else{o.record(a.Profile,"external_alert","failed")}
   }
   m.mu.Lock();for id:=range m.alertAttempt{if !seen[id]{delete(m.alertAttempt,id);delete(m.alertSent,id)}};m.mu.Unlock()
  }
  if cfg.BackupHours==0{continue}
  for _,row:=range p.list(){
   if ctx.Err()!=nil{return};id,_:=row["id"].(string);v:=p.lookup(id);if v==nil{continue}
   list,e:=m.list(id);if e!=nil{continue}
   if len(list)>0{if t,e:=time.Parse("20060102T150405Z",list[0].Name[:16]);e==nil&&time.Since(t)<time.Duration(cfg.BackupHours)*time.Hour{continue}}
   // Persisted attempt marker prevents repeated heavy backups on failure/restart.
   marker:=filepath.Join(m.backupDir(id),".last-attempt")
   if stat,e:=os.Stat(marker);e==nil&&time.Since(stat.ModTime())<time.Duration(cfg.BackupHours)*time.Hour{continue}
   if e=os.MkdirAll(m.backupDir(id),0700);e!=nil{continue}
   if e=os.WriteFile(marker,[]byte("attempted\n"),0600);e!=nil{continue}
   c,cancel:=context.WithTimeout(ctx,90*time.Second);_,e=m.snapshot(c,v);cancel()
   result:="completed";if e!=nil{result="failed"}
   m.mu.Lock();m.lastBackup=time.Now().UTC();m.result=result;m.mu.Unlock();o.record(id,"scheduled_backup",result)
  }
 }}
}
