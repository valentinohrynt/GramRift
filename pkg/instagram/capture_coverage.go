package instagram

import (
 "net/url"
 "strings"
)

const maxCaptureRows=480
const maxCaptureReportBytes=12<<20

// Counts only: no unknown endpoint names or raw values are persisted.
type captureCoverage struct{
 ObservedHTTP int `json:"observed_http"`
 DroppedRecords int `json:"dropped_records"`
 DroppedWebSocket int `json:"dropped_websocket"`
 UnclassifiedAPI int `json:"unclassified_api"`
 PostBodyAttempts int `json:"post_body_attempts"`
 PostBodyRecovered int `json:"post_body_recovered"`
 MissingRequestBodies int `json:"missing_request_bodies"`
 ResponseShapes int `json:"response_shapes"`
 ResponseGaps int `json:"response_gaps"`
 AttachedPages int `json:"attached_pages"`
 PageAttachFailures int `json:"page_attach_failures"`
 UnobservedWorkers int `json:"unobserved_workers"`
 AttachedWorkers int `json:"attached_workers"`
 WorkerAttachFailures int `json:"worker_attach_failures"`
 SkippedPages int `json:"skipped_pages"`
}
func firstPartyAPI(raw string)bool{
 u,e:=url.Parse(raw);if e!=nil||u.User!=nil||u.Scheme!="https"{return false}
 if u.Host!="www.instagram.com"&&u.Host!="instagram.com"&&u.Host!="i.instagram.com"{return false}
 return strings.HasPrefix(u.Path,"/api/")||strings.HasPrefix(u.Path,"/graphql/")||strings.HasPrefix(u.Path,"/rupload_")
}
func capturePriority(r captureRecord)bool{
 p:=r.Endpoint
 return strings.HasSuffix(p,"/delete")||strings.Contains(p,"/rupload_")||strings.HasPrefix(p,"/api/v1/media/configure")||strings.HasSuffix(r.Operation,"Mutation")||adaptiveAllowed(r.Operation,p)||p=="/api/graphql"&&r.BodyMissing
}
func summarizeCoverage(c captureCoverage,rows []captureRecord)captureCoverage{
 for _,r:=range rows{
  if strings.HasPrefix(r.Method,"WS_"){continue}
  if r.BodyMissing&&r.Method!="GET"{c.MissingRequestBodies++}
  if r.ResponseShape!=nil{c.ResponseShapes++}else{c.ResponseGaps++}
 }
 return c
}
