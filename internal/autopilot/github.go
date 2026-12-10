package autopilot

import (
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
)

const githubAPI="https://api.github.com/repos/"+ProposalRepository

type GitHubClient struct{token string;client *http.Client}
func NewGitHubClient(token string)*GitHubClient{
 if len(token)>512||strings.ContainsAny(token," \t\r\n\x00"){token=""}
 return &GitHubClient{token:token,client:&http.Client{Timeout:10*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
}
func(g *GitHubClient) Configured()bool{return g!=nil&&g.token!=""}
type gitResponse struct{status int;retry time.Duration;err error}
func(g *GitHubClient) call(ctx context.Context,method,path string,body,out any)gitResponse{
 if !g.Configured()||!strings.HasPrefix(path,"/"){return gitResponse{status:401}}
 var reader io.Reader
 if body!=nil{b,e:=json.Marshal(body);if e!=nil||len(b)>65536{return gitResponse{err:errors.New("invalid proposal payload")}};reader=bytes.NewReader(b)}
 r,e:=http.NewRequestWithContext(ctx,method,githubAPI+path,reader);if e!=nil{return gitResponse{err:e}}
 r.Header.Set("Authorization","Bearer "+g.token);r.Header.Set("Accept","application/vnd.github+json");r.Header.Set("X-GitHub-Api-Version","2022-11-28");r.Header.Set("Content-Type","application/json")
 res,e:=g.client.Do(r);if e!=nil{return gitResponse{err:errors.New("GitHub request unavailable")}};defer res.Body.Close()
 result:=gitResponse{status:res.StatusCode}
 if res.StatusCode==429||res.StatusCode==403&&res.Header.Get("X-RateLimit-Remaining")=="0"||res.StatusCode==403&&res.Header.Get("Retry-After")!=""{
  result.retry=30*time.Minute
  if n,e:=strconv.ParseInt(res.Header.Get("Retry-After"),10,64);e==nil&&n>0&&n<=86400{result.retry=time.Duration(n)*time.Second}
  if n,e:=strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"),10,64);e==nil&&time.Until(time.Unix(n,0))>result.retry{result.retry=time.Until(time.Unix(n,0))}
 }
 if res.StatusCode<200||res.StatusCode>=300{return result}
 if out!=nil{
  b,e:=io.ReadAll(io.LimitReader(res.Body,(1<<20)+1));if e!=nil||len(b)>1<<20||json.Unmarshal(b,out)!=nil{result.err=errors.New("GitHub response invalid")}
 }
 return result
}
func(r gitResponse) ok()bool{return r.err==nil&&r.status>=200&&r.status<300}
func(r gitResponse) failure(write bool)ProposalResult{
 if r.retry>0{return ProposalResult{State:"retry_scheduled",Reason:"github_rate_limit",Retry:r.retry}}
 if r.status==401||r.status==403{return ProposalResult{State:"blocked",Reason:"credential_or_permission"}}
 if r.status==409||r.status==422{return ProposalResult{State:"conflict",Reason:"branch_conflict"}}
 if write{return ProposalResult{State:"unknown",Reason:"write_outcome_unknown"}}
 return ProposalResult{State:"retry_scheduled",Reason:"github_unavailable"}
}
type gitRef struct{Object struct{SHA string `json:"sha"`} `json:"object"`}
type gitObject struct{SHA string `json:"sha"`}
func(g *GitHubClient) ref(ctx context.Context,branch string)(string,gitResponse){
 var v gitRef
 r:=g.call(ctx,"GET","/git/ref/heads/"+branch,nil,&v)
 if r.ok()&&!gitSHA.MatchString(v.Object.SHA){r.err=errors.New("invalid GitHub ref")}
 return v.Object.SHA,r
}
func(g *GitHubClient) MainSHA(ctx context.Context)(string,ProposalResult){
 sha,r:=g.ref(ctx,ProposalBase);if !r.ok(){return "",r.failure(false)}
 return sha,ProposalResult{}
}
type gitPull struct{
 Number int `json:"number"`
 State string `json:"state"`
 Head struct{Ref string `json:"ref"`;Repo *struct{FullName string `json:"full_name"`} `json:"repo"`} `json:"head"`
 Base struct{Ref string `json:"ref"`} `json:"base"`
}
func(g *GitHubClient) findReview(ctx context.Context,p Proposal)(ProposalResult,bool){
 if !p.Valid(){return ProposalResult{State:"conflict",Reason:"branch_conflict"},true}
 q:=url.Values{"state":{"all"},"head":{"valentinohrynt:"+p.Branch()},"base":{ProposalBase},"per_page":{"10"}}
 var rows []gitPull
 r:=g.call(ctx,"GET","/pulls?"+q.Encode(),nil,&rows)
 if !r.ok(){return r.failure(false),true}
 if len(rows)==0{return ProposalResult{},false}
 if len(rows)>1{return ProposalResult{State:"conflict",Reason:"branch_conflict"},true}
 v:=rows[0]
 if v.Number<=0||v.Head.Ref!=p.Branch()||v.Base.Ref!=ProposalBase||v.Head.Repo!=nil&&v.Head.Repo.FullName!=ProposalRepository||!oneOf(v.State,"open","closed"){return ProposalResult{State:"conflict",Reason:"branch_conflict"},true}
 state:="review_open";if v.State=="closed"{state="review_closed"}
 return ProposalResult{State:state,Reason:"review_exists",PR:v.Number},true
}
func(g *GitHubClient) Reconcile(ctx context.Context,p Proposal)ProposalResult{
 r,found:=g.findReview(ctx,p);if found&&oneOf(r.State,"review_open","review_closed"){return r}
 return ProposalResult{State:"unknown",Reason:"write_outcome_unknown"}
}
func(g *GitHubClient) verifyCommit(ctx context.Context,p Proposal,head string,payload []byte)(bool,ProposalResult){
 var v struct{
  Parents []gitObject `json:"parents"`
  Files []struct{Filename string `json:"filename"`;Status string `json:"status"`} `json:"files"`
 }
 r:=g.call(ctx,"GET","/commits/"+head,nil,&v);if !r.ok(){return false,r.failure(false)}
 conflict:=ProposalResult{State:"conflict",Reason:"branch_conflict"}
 if len(v.Parents)!=1||v.Parents[0].SHA!=p.BaseSHA||len(v.Files)!=1||v.Files[0].Filename!=p.File()||v.Files[0].Status!="added"{return false,conflict}
 var file struct{Encoding string `json:"encoding"`;Content string `json:"content"`}
 r=g.call(ctx,"GET","/contents/"+p.File()+"?ref="+head,nil,&file)
 if !r.ok(){return false,r.failure(false)}
 b,e:=base64.StdEncoding.DecodeString(file.Content);if e!=nil||file.Encoding!="base64"||!bytes.Equal(b,payload){return false,conflict}
 return true,ProposalResult{}
}
// Submit creates only a deterministic JSON review artifact on a proposal
// branch. Every write checks consent; refs are never forced or moved on main.
func(g *GitHubClient) Submit(ctx context.Context,p Proposal,authorized func()bool)ProposalResult{
 conflict:=ProposalResult{State:"conflict",Reason:"branch_conflict"}
 baseChanged:=ProposalResult{State:"conflict",Reason:"base_changed"}
 denied:=ProposalResult{State:"blocked",Reason:"consent_changed"}
 if !p.Valid()||!gitSHA.MatchString(p.BaseSHA)||p.State!="sending"||authorized==nil{return conflict}
 if !authorized(){return denied}
 if r,found:=g.findReview(ctx,p);found{return r}
 main,r:=g.ref(ctx,ProposalBase);if !r.ok(){return r.failure(false)};if main!=p.BaseSHA{return baseChanged}
 payload,e:=p.Payload();if e!=nil{return conflict}
 head,r:=g.ref(ctx,p.Branch())
 if r.status==404&&r.err==nil{
  if !authorized(){return denied}
  var created gitRef
  r=g.call(ctx,"POST","/git/refs",map[string]any{"ref":"refs/heads/"+p.Branch(),"sha":p.BaseSHA},&created)
  if !r.ok(){return r.failure(true)}
  if created.Object.SHA!=p.BaseSHA{return ProposalResult{State:"unknown",Reason:"write_outcome_unknown"}}
  head=p.BaseSHA
 }else if !r.ok(){return r.failure(false)}
 if head==p.BaseSHA{
  var base struct{Tree gitObject `json:"tree"`}
  r=g.call(ctx,"GET","/git/commits/"+p.BaseSHA,nil,&base);if !r.ok(){return r.failure(false)};if !gitSHA.MatchString(base.Tree.SHA){return conflict}
  var blob,tree,commit gitObject
  if !authorized(){return denied}
  r=g.call(ctx,"POST","/git/blobs",map[string]string{"content":base64.StdEncoding.EncodeToString(payload),"encoding":"base64"},&blob);if !r.ok(){return r.failure(true)};if !gitSHA.MatchString(blob.SHA){return conflict}
  if !authorized(){return denied}
  r=g.call(ctx,"POST","/git/trees",map[string]any{"base_tree":base.Tree.SHA,"tree":[]map[string]string{{"path":p.File(),"mode":"100644","type":"blob","sha":blob.SHA}}},&tree);if !r.ok(){return r.failure(true)};if !gitSHA.MatchString(tree.SHA){return conflict}
  if !authorized(){return denied}
  r=g.call(ctx,"POST","/git/commits",map[string]any{"message":"Record validated read contract proposal "+p.ID[:12],"tree":tree.SHA,"parents":[]string{p.BaseSHA}},&commit);if !r.ok(){return r.failure(true)};if !gitSHA.MatchString(commit.SHA){return conflict}
  current,r:=g.ref(ctx,p.Branch());if !r.ok(){return r.failure(false)};if current!=p.BaseSHA{return conflict}
  main,r=g.ref(ctx,ProposalBase);if !r.ok(){return r.failure(false)};if main!=p.BaseSHA{return baseChanged}
  if !authorized(){return denied}
  var moved gitRef
  r=g.call(ctx,"PATCH","/git/refs/heads/"+p.Branch(),map[string]any{"sha":commit.SHA,"force":false},&moved)
  if !r.ok(){return r.failure(true)};if moved.Object.SHA!=commit.SHA{return ProposalResult{State:"unknown",Reason:"write_outcome_unknown"}}
  head=commit.SHA
 }
 if ok,result:=g.verifyCommit(ctx,p,head,payload);!ok{return result}
 current,r:=g.ref(ctx,p.Branch());if !r.ok(){return r.failure(false)};if current!=head{return conflict}
 main,r=g.ref(ctx,ProposalBase);if !r.ok(){return r.failure(false)};if main!=p.BaseSHA{return baseChanged}
 if !authorized(){return denied}
 var review gitPull
 title:="Autopilot read contract review "+p.ID[:12]
 body:=fmt.Sprintf("Deterministic metadata proposal: %s. Validator version %d. Local semantic validation is not universal live acceptance. No executable code or runtime configuration is changed. Human review and CI are required.",p.File(),p.Validator)
 if p.Source!=nil{title="Autopilot source review required "+p.ID[:12];body=fmt.Sprintf("Unresolved confirmed read drift. Review task: %s. No validated repair is claimed. No executable code or runtime configuration changed. Independent evidence, review and CI required.",p.File())}
 r=g.call(ctx,"POST","/pulls",map[string]any{"title":title,"head":p.Branch(),"base":ProposalBase,"draft":true,"body":body},&review)
 if !r.ok(){return r.failure(true)}
 if review.Number<=0||review.Head.Ref!=p.Branch()||review.Base.Ref!=ProposalBase{return ProposalResult{State:"unknown",Reason:"write_outcome_unknown"}}
 return ProposalResult{State:"review_open",Reason:"review_created",PR:review.Number}
}

func(g *GitHubClient) ReviewStatus(ctx context.Context,p Proposal)ProposalResult{
 if p.State!="review_open"||p.PR<=0{return ProposalResult{State:"conflict",Reason:"branch_conflict"}}
 r,found:=g.findReview(ctx,p)
 if !found{return ProposalResult{State:"unknown",Reason:"write_outcome_unknown"}}
 if r.PR>0&&r.PR!=p.PR{return ProposalResult{State:"conflict",Reason:"branch_conflict"}}
 return r
}
