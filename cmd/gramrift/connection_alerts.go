package main

import (
 "log"
 "path/filepath"
 "time"
)

type connectionIncident struct {
 ID string `json:"id"`
 Profile string `json:"profile"`
 Status string `json:"status"`
 Severity string `json:"severity"`
 Title string `json:"title"`
 Detail string `json:"detail"`
 Guidance string `json:"guidance"`
 At time.Time `json:"at"`
 ResolvedAt *time.Time `json:"resolved_at,omitempty"`
 Resolution string `json:"resolution,omitempty"`
 Evidence map[string]any `json:"evidence"`
}
func incidentDescription(status string)(severity,title,detail,guidance string){
 switch status{
 case "PROTOCOL_INCOMPATIBLE":return "error","Protocol incompatibility","Instagram protocol response did not match the gateway profile. The exact failing field is not retained.","Check protocol health, transport and gateway version. Inspect the local terminal; report reproducible failures without private data."
 case "SESSION_EXPIRED":return "warning","Session expired","Instagram rejected the saved authentication session.","Complete authorized login in the browser; do not delete the database."
 case "RATE_LIMITED":return "warning","Instagram rate limit","Instagram restricted requests.","Stop affected requests and respect the restriction. Do not repeatedly reconnect."
 case "RELOGIN_REQUIRED":return "warning","Manual login required","The gateway could not recover the stream with the existing session.","Review the session state and complete authorized login if required."
 case "FAILED":return "error","Connection failure","A gateway connection, transport or local storage operation failed.","Inspect current diagnostics and the local terminal before retrying."
 case "DISCONNECTED":return "warning","Connection disconnected","The monitor observed a disconnected state after a connected or reconnecting state. This can include a deliberate disconnect.","Check whether the disconnect was intentional, and review current session status."
 case "VALIDATION_FAILED":return "warning","Session validation failed","The scheduled inbox/session validation returned an error. The exact upstream error is not retained.","Review session health and perform a controlled validation if appropriate."
 default:return "warning","Connection alert","An unexpected connection condition was recorded.","Inspect local diagnostics."
 }
}
func incidentEvidence(diag map[string]any)map[string]any{
 out:=map[string]any{}
 // No upstream strings, credentials, IDs, cursor or message payloads are stored.
 if v,ok:=diag["transport"].(string);ok&&(v=="DGW"||v=="Iris"||v=="IRIS"){out["transport"]=v}
 for _,k:=range []string{"deltas","unhandled_deltas","reconnects","last_stream_ready","last_delta"}{
  switch v:=diag[k].(type){case int:out[k]=v;case int64:out[k]=v;case uint64:out[k]=v;case uint:out[k]=v;case time.Time:out[k]=v}
 }
 return out
}
func(o *operations) trimIncidents(){
 cutoff:=time.Now().Add(-time.Duration(o.config.LogHours)*time.Hour)
 out:=make([]connectionIncident,0,len(o.incidents))
 for _,v:=range o.incidents{if v.ResolvedAt==nil||v.ResolvedAt.After(cutoff){out=append(out,v)}}
 if len(out)>500{out=out[len(out)-500:]}
 o.incidents=out
}
func(o *operations) persistIncidents(){
 o.trimIncidents()
 if e:=atomicJSON(filepath.Join(o.dir,"connection-alerts.json"),o.incidents);e!=nil{log.Print("could not persist connection alert history")}
}
func(o *operations) observeAlert(id,status string,diag map[string]any){
 o.mu.Lock();defer o.mu.Unlock()
 if a,ok:=o.alerts[id];ok&&a.Status==status{return}
 if o.alerts==nil{o.alerts=map[string]auditEntry{}}
 now:=time.Now().UTC()
 for i:=range o.incidents{v:=&o.incidents[i];if v.Profile==id&&v.ResolvedAt==nil{v.ResolvedAt=&now;v.Resolution="Superseded by a different observed alert"}}
 severity,title,detail,guidance:=incidentDescription(status)
 o.alerts[id]=auditEntry{now,id,"session_alert",status}
 o.incidents=append(o.incidents,connectionIncident{ID:id+"-"+now.Format("20060102T150405.000000000Z"),Profile:id,Status:status,Severity:severity,Title:title,Detail:detail,Guidance:guidance,At:now,Evidence:incidentEvidence(diag)})
 o.persistIncidents()
}
func(o *operations) resolveIncident(id,reason string){
 o.mu.Lock();defer o.mu.Unlock()
 if _,ok:=o.alerts[id];!ok{return}
 delete(o.alerts,id)
 now:=time.Now().UTC()
 for i:=range o.incidents{v:=&o.incidents[i];if v.Profile==id&&v.ResolvedAt==nil{v.ResolvedAt=&now;v.Resolution=reason}}
 o.persistIncidents()
}
func(o *operations) reconcileAlert(id,state string){
 if state!="CONNECTED"{return}
 o.mu.Lock();a,ok:=o.alerts[id];o.mu.Unlock()
 // A connected stream alone does not prove scheduled inbox validation recovered.
 if ok&&a.Status!="VALIDATION_FAILED"{o.resolveIncident(id,"Connected state observed")}
}
func(o *operations) incidentHistory()[]connectionIncident{
 o.mu.Lock();defer o.mu.Unlock();o.trimIncidents()
 out:=make([]connectionIncident,len(o.incidents))
 for i:=range o.incidents{out[len(out)-1-i]=o.incidents[i]}
 return out
}
