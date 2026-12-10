package autopilot

import "time"

const Retention=30*24*time.Hour
// Compact only expired maintenance metadata. Preserve active/previous
// contracts (stored separately), pending/unknown proposals and their jobs,
// active incidents, and all in-flight work. No gateway data is deleted.
func(s *State) Compact(now time.Time)bool{
 cutoff:=now.Add(-s.Settings.RetentionPeriod())
 changed:=false
 proposals:=s.Proposals[:0]
 for _,p:=range s.Proposals{
  if oneOf(p.State,"review_closed","blocked","conflict")&&p.Updated.Before(cutoff){changed=true;continue}
  proposals=append(proposals,p)
 }
 s.Proposals=proposals
 pinned:=map[string]bool{}
 for _,p:=range s.Proposals{pinned[p.Job]=true}
 jobs:=s.Jobs[:0]
 for _,j:=range s.Jobs{
  terminal:=oneOf(j.State,"cancelled","resolved_no_change","superseded","rolled_back","quarantined","waiting_fixture","blocked_auth","blocked_rate_limit")
  if terminal&&!pinned[j.ID]&&j.DoctorState!="requesting"&&j.Updated.Before(cutoff){changed=true;continue}
  jobs=append(jobs,j)
 }
 s.Jobs=jobs
 incidents:=map[string]bool{}
 for _,p:=range s.Proposals{if p.Source!=nil{incidents[p.Source.Incident]=true}}
 for _,j:=range s.Jobs{incidents[j.Incident]=true}
 kept:=s.Incidents[:0]
 for _,i:=range s.Incidents{
  // Expire abandoned detection/evidence only after a long quiet period.
  // Active captures and incidents referenced by retained jobs remain pinned.
  if !incidents[i.ID]&&i.Capture.State!="collecting"&&i.Last.Before(cutoff){changed=true;continue}
  kept=append(kept,i)
 }
 s.Incidents=kept
 audit:=s.Audit[:0]
 for _,a:=range s.Audit{if a.At.Before(cutoff){changed=true;continue};audit=append(audit,a)}
 s.Audit=audit
 if changed{s.Revision++;s.addAudit("","retention_compacted",now)}
 return changed
}
// Resource gates are deterministic and fail closed if host capacity is unknown.
// They suspend autonomous network work, not the gateway or passive observation.
type ResourceSample struct{DiskTotal,DiskAvailable,MemoryTotal,MemoryAvailable,Heap uint64}
func ResourceStatus(r ResourceSample)string{
 if r.DiskTotal==0||r.MemoryTotal==0||r.DiskAvailable>r.DiskTotal||r.MemoryAvailable>r.MemoryTotal{return "resource_metrics_unavailable"}
 if r.DiskAvailable<256<<20||r.DiskAvailable<r.DiskTotal/10{return "disk_pressure"}
 if r.MemoryAvailable<128<<20||r.MemoryAvailable<r.MemoryTotal/10||r.Heap>r.MemoryTotal/2{return "memory_pressure"}
 return ""
}
func(s *State) SetResourceBlock(reason string,now time.Time)bool{
 if !oneOf(reason,"","resource_metrics_unavailable","disk_pressure","memory_pressure"){return false}
 if s.ResourceBlock==reason{return false}
 s.ResourceBlock=reason;s.Revision++
 action:="resource_recovered";if reason!=""{action=reason}
 s.addAudit("",action,now);return true
}

// BlockConnection records an explicit gateway-level auth/rate restriction,
// including when no GraphQL observation can be collected because disconnected.
func(s *State) BlockConnection(state string,now time.Time)bool{
 if !s.Settings.Enabled||s.Settings.Paused{return false}
 reason:=""
 switch state{
 case "SESSION_EXPIRED","RELOGIN_REQUIRED","WAITING_FOR_VERIFICATION","WAITING_VERIFICATION","LOGIN_REQUIRED":reason="blocked_auth"
 case "RATE_LIMITED":reason="blocked_rate_limit";s.ExtendRateBlock(now.Add(s.Settings.Cooldown()),now)
 default:return false
 }
 s.Settings.Paused=true
 for i:=range s.Incidents{v:=&s.Incidents[i];if v.State=="detected"||v.State=="waiting_evidence"{v.State=reason}}
 for i:=range s.Jobs{v:=&s.Jobs[i];if activeJob(v.State)&&v.State!="promoting"{v.LeaseUntil=time.Time{};s.updateJob(v,reason,reason,now)}}
 s.RecoverCaptures(now);s.Revision++;s.addAudit("",reason,now);return true
}
