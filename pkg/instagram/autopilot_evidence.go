package instagram

import (
 "time"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
)

// AutopilotCandidate uses only complete local capture evidence. A candidate
// with a missing request/response shape, conflicting document/flags, or
// unsuccessful observation is never eligible for an autonomous probe.
func(v WebCaptureReport) AutopilotCandidate(operation,path string,now time.Time)(autopilot.Candidate,bool){
 if len(v.Records)>maxCaptureRows||!v.Complete||!supportedWebCaptureSchema(v.Schema)||!autopilot.RepairAllowed(operation,path){return autopilot.Candidate{},false}
 doc:=v.UniqueDocument(operation,path);if doc==""{return autopilot.Candidate{},false}
 c:=autopilot.Candidate{Operation:operation,Path:path,Document:doc,CapturedAt:v.At.UTC()}
 seen:=false
 hash:=sha256.New()
 enc:=json.NewEncoder(hash)
 for _,r:=range v.Records{
  if r.Operation!=operation||r.Endpoint!=path{continue}
  if r.Document!=doc||r.Method!="POST"||r.HTTPStatus!=200||r.BodyMissing||r.Shape==nil||r.ResponseShape==nil||r.ResponseIssue!=""||!validPostFlags(operation,r.ReadFlags){return autopilot.Candidate{},false}
  if r.ResponseStatus!=""&&r.ResponseStatus!="ok"&&r.ResponseStatus!="completed"{return autopilot.Candidate{},false}
  if seen&&!sameReadFlags(c.Flags,r.ReadFlags){return autopilot.Candidate{},false}
  // Hash the existing sanitized structural metadata locally; do not export
  // capture bodies or shapes to external providers.
  if e:=enc.Encode(struct{Shape,Response any;Status string;At int64}{r.Shape,r.ResponseShape,r.ResponseStatus,r.AtMS});e!=nil{return autopilot.Candidate{},false}
  if !seen{c.Flags=map[string]bool{};for k,b:=range r.ReadFlags{c.Flags[k]=b};if len(c.Flags)==0{c.Flags=nil};seen=true}
 }
 if seen{c.StructureHash=hex.EncodeToString(hash.Sum(nil))}
 return c,seen&&c.Valid(now)
}
