// autopilot-acceptance collects passive, sanitized local gateway observations.
// It never calls Instagram directly, enables repair, creates fixtures or writes
// to the gateway. A completed report is a stability sample, not live feature proof.
package main

import (
 "context"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/signal"
 "regexp"
 "runtime"
 "strings"
 "time"
)

var shaPattern=regexp.MustCompile(`^[a-f0-9]{40}$`)
var profilePattern=regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
var digestPattern=regexp.MustCompile(`^[a-f0-9]{64}$`)
type repair struct{
 State string `json:"state"`
 Digest string `json:"evidence_digest"`
 Candidate struct{Operation string `json:"operation"`} `json:"candidate"`
}
type reply struct{
 Status string `json:"status"`
 Mode string `json:"mode"`
 State struct{
  Revision uint64 `json:"revision"`
  ResourceBlock string `json:"resource_block"`
  Incidents []struct{State string `json:"state"`} `json:"incidents"`
  Jobs []repair `json:"jobs"`
  Proposals []struct{State string `json:"state"`} `json:"proposals"`
 } `json:"state"`
}
type jobSample struct{Operation string `json:"operation"`;Digest string `json:"evidence_digest"`;State string `json:"state"`}
type sample struct{
 Kind string `json:"kind"`
 At time.Time `json:"at"`
 Status string `json:"status"`
 Mode string `json:"mode,omitempty"`
 Revision uint64 `json:"revision,omitempty"`
 Resource string `json:"resource_block,omitempty"`
 Incidents int `json:"incidents"`
 Jobs int `json:"jobs"`
 Proposals int `json:"proposals"`
 JobSamples []jobSample `json:"job_samples,omitempty"`
}
func known(v string,allowed ...string)string{for _,s:=range allowed{if s==v{return v}};return "unknown"}
func localURL(raw string)(string,error){
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="http"||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/")||u.Port()==""{return "",errors.New("explicit loopback HTTP origin required")}
 ip:=net.ParseIP(u.Hostname());if ip==nil||!ip.IsLoopback(){return "",errors.New("only a literal loopback address is permitted")}
 return strings.TrimSuffix(u.String(),"/"),nil
}
func summarize(v reply,now time.Time)sample{
 s:=sample{Kind:"sample",At:now.UTC(),Status:known(v.Status,"disabled","observing","paused","blocked_auth","blocked_policy"),Mode:known(v.Mode,"observe_only","read_repair"),Revision:v.State.Revision,Resource:known(v.State.ResourceBlock,"","memory_pressure","disk_pressure","resource_metrics_unavailable"),Incidents:len(v.State.Incidents),Jobs:len(v.State.Jobs),Proposals:len(v.State.Proposals)}
 for _,j:=range v.State.Jobs{
  if !digestPattern.MatchString(j.Digest)||known(j.Candidate.Operation,"PolarisProfilePostsQuery","PolarisProfilePostsTabContentQuery_connection","PolarisProfileReelsTabContentQuery")=="unknown"{continue}
  s.JobSamples=append(s.JobSamples,jobSample{j.Candidate.Operation,j.Digest,known(j.State,"candidate_ready","validating","canary","retry_scheduled","ready","promoting","promoted","stable","quarantined","blocked_auth","blocked_rate_limit","waiting_fixture","cancelled","resolved_no_change","superseded","rolled_back")})
 }
 return s
}
func collect(ctx context.Context,client *http.Client,base,profile,user,pass string,now time.Time)sample{
 unavailable:=sample{Kind:"sample",At:now.UTC(),Status:"unavailable"}
 r,e:=http.NewRequestWithContext(ctx,http.MethodGet,base+"/app/autopilot",nil);if e!=nil{return unavailable}
 r.SetBasicAuth(user,pass);r.Header.Set("X-GramRift-Profile",profile)
 res,e:=client.Do(r);if e!=nil{return unavailable};defer res.Body.Close()
 if res.StatusCode==401||res.StatusCode==403{unavailable.Status="access_denied";return unavailable}
 if res.StatusCode!=200{return unavailable}
 b,e:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1));if e!=nil||len(b)>2<<20{return unavailable}
 var v reply;if json.Unmarshal(b,&v)!=nil||v.Status==""||v.Mode==""||len(v.State.Incidents)>128||len(v.State.Jobs)>64||len(v.State.Proposals)>32{return unavailable}
 return summarize(v,now)
}
func run()error{
 base:=flag.String("url","http://127.0.0.1:18743","local gateway origin")
 profile:=flag.String("profile","default","authorized local profile")
 commit:=flag.String("commit","","tested source commit (40 hex characters; operator supplied)")
 duration:=flag.Duration("duration",24*time.Hour,"observation duration, 24–72 hours")
 interval:=flag.Duration("interval",time.Minute,"sample spacing, 1–5 minutes")
 output:=flag.String("output","autopilot-acceptance.jsonl","new report file")
 once:=flag.Bool("once",false,"one preflight sample only, never stability acceptance")
 flag.Parse()
 origin,e:=localURL(*base);if e!=nil{return e}
 if !profilePattern.MatchString(*profile)||!shaPattern.MatchString(*commit)||*duration<24*time.Hour||*duration>72*time.Hour||*interval<time.Minute||*interval>5*time.Minute{return errors.New("invalid profile, commit, duration or interval")}
 user,pass,ok:=strings.Cut(os.Getenv("GRAMRIFT_ACCEPTANCE_AUTH"),":");if !ok||user==""||pass==""{return errors.New("set GRAMRIFT_ACCEPTANCE_AUTH to the local admin credentials")}
 out,e:=os.OpenFile(*output,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return errors.New("report must be a new writable file")};defer out.Close()
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt);defer stop()
 client:=&http.Client{Timeout:10*time.Second,Transport:&http.Transport{Proxy:nil},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 defer client.CloseIdleConnections()
 enc:=json.NewEncoder(out);started:=time.Now().UTC()
 if e=enc.Encode(map[string]any{"kind":"start","at":started,"commit_operator_supplied":*commit,"os":runtime.GOOS,"architecture":runtime.GOARCH,"duration_seconds":duration.Seconds(),"interval_seconds":interval.Seconds(),"preflight_only":*once,"notice":"Passive local observations only; no individual operation or mutation is certified."});e!=nil{return e}
 count,unavailable:=0,0
 completed:=false
 for{
  s:=collect(ctx,client,origin,*profile,user,pass,time.Now())
  count++;if s.Status=="unavailable"||s.Status=="access_denied"||s.Status=="unknown"{unavailable++}
  if e=enc.Encode(s);e!=nil{return e};if e=out.Sync();e!=nil{return e}
  if *once||s.Status=="access_denied"||ctx.Err()!=nil{break}
  if time.Since(started)>=*duration{completed=true;break}
  timer:=time.NewTimer(*interval)
  select{case <-ctx.Done():timer.Stop();case <-timer.C:}
  if ctx.Err()!=nil{break}
 }
 if e=enc.Encode(map[string]any{"kind":"end","at":time.Now().UTC(),"window_completed":completed,"samples":count,"unavailable_samples":unavailable,"live_feature_acceptance":"pending_review"});e!=nil{return e}
 if e=out.Sync();e!=nil{return e}
 if unavailable>0||(!*once&&!completed){return errors.New("observation incomplete or unavailable samples; inspect report")}
 return nil
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,e.Error());os.Exit(1)}}
