package main

import(
 "context"
 "errors"
 "net/url"
 "os"
 "path/filepath"
 "encoding/json"
 "strings"
 "time"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)
type publishAsset struct{Type string `json:"type"`;URL string `json:"url"`}
type publishInput struct{
 Kind string `json:"kind"`
 Caption string `json:"caption"`
 Assets []publishAsset `json:"assets"`
 ScheduledAt time.Time `json:"scheduled_at"`
 Confirm bool `json:"confirm"`
}
type publishJob struct{
 ID string `json:"id"`
 UserID string `json:"user_id"`
 Input publishInput `json:"input"`
 State string `json:"state"`
 Children []string `json:"children"`
 Container string `json:"container"`
 MediaID string `json:"media_id"`
 Detail string `json:"detail"`
 Created time.Time `json:"created_at"`
 Updated time.Time `json:"updated_at"`
 Next time.Time `json:"next_at"`
}
func validPublish(in publishInput)bool{
 if len(in.Caption)>2200||len(in.Assets)==0||len(in.Assets)>10{return false}
 switch in.Kind{case "image","reel","story":if len(in.Assets)!=1{return false};case "carousel":if len(in.Assets)<2{return false};default:return false}
 if in.Kind=="image"&&in.Assets[0].Type!="image"||in.Kind=="reel"&&in.Assets[0].Type!="video"{return false}
 for _,v:=range in.Assets{u,e:=url.Parse(v.URL);if e!=nil||len(v.URL)>4096||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Fragment!=""||(v.Type!="image"&&v.Type!="video"){return false}}
 return true
}
func jobsPath(p *runtimeProfile)string{return filepath.Join(p.dir,"publisher.json")}
func loadJobs(p *runtimeProfile)([]publishJob,error){v:=[]publishJob{};b,e:=os.ReadFile(jobsPath(p));if os.IsNotExist(e){return v,nil};if e!=nil{return nil,e};if len(b)>8<<20||json.Unmarshal(b,&v)!=nil{return nil,errors.New("publisher storage invalid")};return v,nil}
func saveJobs(p *runtimeProfile,v []publishJob)error{return atomicJSON(jobsPath(p),v)}
func terminalJob(state string)bool{return state=="published"||state=="failed"||state=="cancelled"||state=="unknown"}
func(s *socialService) createJob(p *runtimeProfile,c metaConfig,in publishInput)(publishJob,error){
 var j publishJob;if !validPublish(in){return j,errors.New("invalid publishing input; use HTTPS media URLs and a supported format")}
 if in.ScheduledAt.IsZero(){in.ScheduledAt=time.Now().UTC()};if in.ScheduledAt.After(time.Now().Add(30*24*time.Hour)){return j,errors.New("schedule at most 30 days ahead")}
 rows,e:=loadJobs(p);if e!=nil{return j,e};if len(rows)>=100{return j,errors.New("publisher limit reached; clear completed jobs")}
 state:="draft";if in.Confirm{state="queued"}
 j=publishJob{ID:instagram.ID(),UserID:c.UserID,Input:in,State:state,Created:time.Now().UTC(),Updated:time.Now().UTC(),Next:in.ScheduledAt}
 rows=append(rows,j);return j,saveJobs(p,rows)
}
func assetForm(a publishAsset)url.Values{v:=url.Values{};v.Set(a.Type+"_url",a.URL);return v}
func(s *socialService) container(ctx context.Context,c metaConfig,v url.Values)(string,error){
 r,e:=s.graph(ctx,c,"POST",c.UserID+"/media",v);if e!=nil{return "",e};id:=instagram.Str(r["id"]);if !instagram.ValidThreadID(id){return "",errors.New("container ID unavailable; verify before retry")};return id,nil
}
func(s *socialService) advance(ctx context.Context,p *runtimeProfile,c metaConfig,rows []publishJob,i int){
 j:=&rows[i];now:=time.Now().UTC()
 finish:=func(state,detail string){j.State=state;j.Detail=detail;j.Updated=now;_ =saveJobs(p,rows)}
 // A crash while a mutation was in flight must never cause automatic replay.
 if j.State=="creating"||j.State=="publishing"{finish("unknown","Interrupted mutation; verify Instagram before retry");return}
 if c.UserID!=j.UserID||(c.WebAccount!=""&&p.g.Account()!=c.WebAccount){finish("failed","Configured Meta account changed");return}
 if j.State!="queued"&&j.State!="processing"{return}
 if now.Before(j.Next){return}
 if now.Sub(j.Created)>31*24*time.Hour{finish("failed","Job expired");return}
 if j.Container==""{
  var v url.Values;child:=false
  if j.Input.Kind=="carousel"&&len(j.Children)<len(j.Input.Assets){v=assetForm(j.Input.Assets[len(j.Children)]);v.Set("is_carousel_item","true");if j.Input.Assets[len(j.Children)].Type=="video"{v.Set("media_type","VIDEO")};child=true
  }else if j.Input.Kind=="carousel"{for _,id:=range j.Children{raw,e:=s.graph(ctx,c,"GET",id,url.Values{"fields":{"status_code"}});if e!=nil{j.Next=now.Add(time.Minute);finish("processing","Child status unavailable");return};switch instagram.Str(raw["status_code"]){case "FINISHED":case "ERROR","EXPIRED":finish("failed","Carousel child failed or expired");return;default:j.Next=now.Add(30*time.Second);finish("processing","Waiting for carousel children");return}};v=url.Values{"media_type":{"CAROUSEL"},"children":{strings.Join(j.Children,",")},"caption":{j.Input.Caption}}
  }else{v=assetForm(j.Input.Assets[0]);switch j.Input.Kind{case "reel":v.Set("media_type","REELS");case "story":v.Set("media_type","STORIES")};if j.Input.Kind!="story"{v.Set("caption",j.Input.Caption)}}
  j.State="creating";j.Updated=now;if saveJobs(p,rows)!=nil{return}
  id,e:=s.container(ctx,c,v);if e!=nil{finish("unknown",e.Error());return}
  if child{j.Children=append(j.Children,id)}else{j.Container=id};j.Next=now.Add(10*time.Second);finish("processing","Container accepted; waiting for processing");return
 }
 // Check every child before attempting the final carousel container publish.
 for _,id:=range append(append([]string{},j.Children...),j.Container){
  raw,e:=s.graph(ctx,c,"GET",id,url.Values{"fields":{"status_code"}});if e!=nil{j.Next=now.Add(time.Minute);finish("processing","Status check unavailable; no mutation retried");return}
  switch instagram.Str(raw["status_code"]){case "FINISHED":case "ERROR","EXPIRED":finish("failed","Meta container failed or expired");return;case "PUBLISHED":finish("unknown","Container already published; verify media ID manually");return;default:j.Next=now.Add(30*time.Second);finish("processing","Meta is processing content");return}
 }
 j.State="publishing";j.Updated=now;if saveJobs(p,rows)!=nil{return}
 raw,e:=s.graph(ctx,c,"POST",c.UserID+"/media_publish",url.Values{"creation_id":{j.Container}});if e!=nil{finish("unknown",e.Error());return}
 id:=instagram.Str(raw["id"]);if !instagram.ValidThreadID(id){finish("unknown","Publication ID unavailable; verify Instagram");return}
 j.MediaID=id;finish("published","Meta returned published media ID")
}
func(s *socialService) run(ctx context.Context,profiles *profileManager){
 tick:=time.NewTicker(10*time.Second);defer tick.Stop()
 for{select{case <-ctx.Done():return;case <-tick.C:
  for _,row:=range profiles.list(){id,_:=row["id"].(string);p:=profiles.lookup(id);if p==nil||!s.lock(id){continue};func(){defer s.unlock(id)
   c,e:=loadMeta(p.dir);if e!=nil||!c.Enabled{return}
   rows,e:=loadJobs(p);if e!=nil{return}
   for i:=range rows{if rows[i].State=="creating"||rows[i].State=="publishing"||(!terminalJob(rows[i].State)&&rows[i].State!="draft"&&!time.Now().Before(rows[i].Next)){q,cancel:=context.WithTimeout(ctx,45*time.Second);s.advance(q,p,c,rows,i);cancel();break}}
  }()}
 }}
}
