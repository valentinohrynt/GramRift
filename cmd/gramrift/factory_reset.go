package main

import (
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "sync/atomic"
 "time"
)

const resetMarker = ".gramrift-reset-pending.json"
const resetConfirmation = "RESET ALL"
type resetIntent struct{
 Confirmation string `json:"confirmation"`
 At time.Time `json:"at"`
}

// Refuse reset of a filesystem root, working directory, home directory, or
// their ancestors. The configured data root must be a real directory.
func validateResetRoot(dir string)error{
 if !filepath.IsAbs(dir){return errors.New("reset requires an absolute data directory")}
 info,e:=os.Lstat(dir);if e!=nil||!info.IsDir()||info.Mode()&os.ModeSymlink!=0{return errors.New("unsafe reset data directory")}
 if filepath.Dir(dir)==dir{return errors.New("cannot reset filesystem root")}
 for _,get:=range []func()(string,error){os.Getwd,os.UserHomeDir}{
  p,e:=get();if e!=nil||p==""{continue};if resolved,e:=filepath.EvalSymlinks(p);e==nil{p=resolved}
  rel,e:=filepath.Rel(dir,p);if e==nil&&(rel=="."||rel!=".."&&!strings.HasPrefix(rel,".."+string(filepath.Separator))){return errors.New("data directory overlaps a protected directory")}
 }
 return nil
}

// Only GramRift-owned names are removed. Unrelated files, deployment .env,
// and the data-directory lock are not reset. No request-supplied paths.
var resetNames=map[string]bool{
 "gateway.db":true,"gateway.db-wal":true,"gateway.db-shm":true,"gateway.db-journal":true,
 "settings.json":true,"webhook-secret":true,"profiles":true,"browser-profile":true,
 "session.enc":true,"session.json":true,"session.key":true,
 "protocol.json":true,"auto-read.txt":true,"recovery.txt":true,"transport.txt":true,
 "api-keys.json":true,"operators.json":true,"doctor.enc":true,"doctor.key":true,
 "operations.json":true,"audit.json":true,"connection-alerts.json":true,"maintenance.json":true,
 "backups":true,"meta.key":true,"meta.enc":true,"web-commerce.json":true,"media-settings.json":true,
 "publisher.json":true,"web-publish":true,"web-delete":true,
}
var resetGenerated=regexp.MustCompile(`^autopilot-read-(feed|feed-page|reels)-[0-9]{1,40}\.json$|^\.(autopilot-browser|autopilot-capture)-[0-9]+$|^(adaptive|capture-latest|capture-candidates|media-identity)-[0-9]{1,40}\.json$|^capture-history-[0-9]{1,40}-[0-9]{13}\.json$|^protocol-capture-[0-9]+\.json$|^\.(session|adaptive|capture|capture-candidates|media-identity|settings|ops|profile|doctor|registry)-[0-9]+$`)
func resetManagedName(name string)bool{return resetNames[name]||resetGenerated.MatchString(name)}

func scheduleFactoryReset(dir string)error{
 if e:=validateResetRoot(dir);e!=nil{return e}
 p:=filepath.Join(dir,resetMarker)
 f,e:=os.OpenFile(p,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
 e=json.NewEncoder(f).Encode(resetIntent{resetConfirmation,time.Now().UTC()});if e==nil{e=f.Sync()};closeErr:=f.Close();if e==nil{e=closeErr}
 if e!=nil{_ =os.Remove(p)};return e
}

// Run under the exclusive data-directory lock, before any stores, browser
// sessions or workers open. Retain the marker if any removal fails.
func applyFactoryReset(dir string)(bool,error){
 p:=filepath.Join(dir,resetMarker)
 info,e:=os.Lstat(p);if os.IsNotExist(e){return false,nil};if e!=nil{return false,e}
 if e=validateResetRoot(dir);e!=nil{return false,e}
 if !info.Mode().IsRegular()||info.Size()>4096{return false,errors.New("invalid reset marker")}
 f,e:=os.Open(p);if e!=nil{return false,e};var v resetIntent
 d:=json.NewDecoder(io.LimitReader(f,4097));d.DisallowUnknownFields();e=d.Decode(&v);var extra any
 if e==nil&&d.Decode(&extra)!=io.EOF{e=errors.New("invalid reset marker content")};f.Close()
 if e!=nil||v.Confirmation!=resetConfirmation||v.At.IsZero(){return false,errors.New("invalid reset marker")}
 entries,e:=os.ReadDir(dir);if e!=nil{return false,e}
 for _,entry:=range entries{if resetManagedName(entry.Name()){if e=os.RemoveAll(filepath.Join(dir,entry.Name()));e!=nil{return false,e}}}
 if e=os.Remove(p);e!=nil{return false,e};return true,nil
}
func factoryResetHandler(dir string,pending *atomic.Bool,shutdown func(),admin func(*http.Request)bool)http.HandlerFunc{
 return func(w http.ResponseWriter,r *http.Request){
  if !admin(r)||!sameOrigin(r){fail(w,403,"administrator Basic Auth required");return}
  var in struct{Confirmation string `json:"confirmation"`}
  if safeInput(r,&in)!=nil||in.Confirmation!=resetConfirmation{fail(w,400,"type RESET ALL to confirm permanent local reset");return}
  if !pending.CompareAndSwap(false,true){fail(w,409,"factory reset already scheduled");return}
  if e:=scheduleFactoryReset(dir);e!=nil{pending.Store(false);fail(w,409,"factory reset could not be scheduled; no deletion started");return}
  // Send acknowledgement before stopping the process. A new process will
  // finish the reset before starting workers, including on Windows.
  defer shutdown()
  w.Header().Set("Connection","close");write(w,202,map[string]any{"status":"reset_scheduled","restart_required":true})
 }
}
