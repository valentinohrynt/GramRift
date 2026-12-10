package instagram

import (
 "context"
 "net/url"
 "sync"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/cdp"
 "github.com/chromedp/cdproto/network"
 "github.com/chromedp/cdproto/target"
)

// Observe additional first-party pages and workers in the dedicated capture browser.
// Attachment is best effort: early navigation and worker traffic may precede
// Network.enable. Skipped/failed targets are counted.
type captureTargets struct{
 browser context.Context
 recorder *protocolCapture
 mu sync.Mutex
 pages map[target.ID]context.CancelFunc
 workers map[target.ID]context.CancelFunc
 skipped map[target.ID]bool
 closed bool
}
func newCaptureTargets(browser context.Context,r *protocolCapture)*captureTargets{return &captureTargets{browser:browser,recorder:r,pages:map[target.ID]context.CancelFunc{},workers:map[target.ID]context.CancelFunc{},skipped:map[target.ID]bool{}}}
func capturePageURL(raw string)bool{
 u,e:=url.Parse(raw);return e==nil&&u.Scheme=="https"&&u.User==nil&&(u.Host=="www.instagram.com"||u.Host=="instagram.com"||u.Host=="i.instagram.com")
}
func(t *captureTargets) observe(ev any){
 var info *target.Info
 switch e:=ev.(type){case *target.EventTargetCreated:info=e.TargetInfo;case *target.EventTargetInfoChanged:info=e.TargetInfo}
 if info!=nil{t.consider(info)}
}
func(t *captureTargets) scan(){
 ctx,done:=context.WithTimeout(t.browser,2*time.Second);defer done()
 rows,e:=chromedp.Targets(ctx);if e!=nil{return}
 for _,r:=range rows{t.consider(r)}
}
func(t *captureTargets) consider(info *target.Info){
 if info==nil||!capturePageURL(info.URL){return}
 root:=chromedp.FromContext(t.browser);if root==nil||root.Target==nil||root.Target.TargetID==info.TargetID{return}
 t.mu.Lock();defer t.mu.Unlock();if t.closed{return}
 isWorker:=info.Type=="worker"||info.Type=="service_worker"||info.Type=="shared_worker"
 if info.Type!="page"&&!isWorker{return}
 pool:=t.pages;if isWorker{pool=t.workers}
 if _,ok:=pool[info.TargetID];ok{return}
 if len(pool)>=4{
  if !t.skipped[info.TargetID]&&len(t.skipped)<64{
   t.skipped[info.TargetID]=true;t.recorder.mu.Lock()
   if isWorker{t.recorder.coverage.UnobservedWorkers++}else{t.recorder.coverage.SkippedPages++}
   t.recorder.mu.Unlock()
  };return
 }
 id:=info.TargetID;child,cancel:=chromedp.NewContext(t.browser,chromedp.WithTargetID(id));pool[id]=cancel
 response:=func(rid network.RequestID)([]byte,error){
  c:=chromedp.FromContext(child);if c==nil||c.Target==nil{return nil,ErrDrift}
  ctx,done:=context.WithTimeout(child,3*time.Second);defer done()
  return network.GetResponseBody(rid).Do(cdp.WithExecutor(ctx,c.Target))
 }
 post:=func(rid network.RequestID)(string,error){
  c:=chromedp.FromContext(child);if c==nil||c.Target==nil{return "",ErrDrift}
  ctx,done:=context.WithTimeout(child,3*time.Second);defer done()
  return network.GetRequestPostData(rid).Do(cdp.WithExecutor(ctx,c.Target))
 }
 chromedp.ListenTarget(child,func(ev any){t.recorder.listenFrom(string(id),ev,response,post);t.observe(ev)})
 go func(){
  e:=chromedp.Run(child,network.Enable().WithMaxPostDataSize(65536))
  t.recorder.mu.Lock();defer t.recorder.mu.Unlock()
  if isWorker{if e!=nil{t.recorder.coverage.WorkerAttachFailures++;t.recorder.coverage.UnobservedWorkers++}else{t.recorder.coverage.AttachedWorkers++}}else{if e!=nil{t.recorder.coverage.PageAttachFailures++}else{t.recorder.coverage.AttachedPages++}}
 }()
}
func(t *captureTargets) close(){
 t.mu.Lock();t.closed=true;rows:=[]context.CancelFunc{};for _,c:=range t.pages{rows=append(rows,c)};for _,c:=range t.workers{rows=append(rows,c)};t.mu.Unlock()
 for _,c:=range rows{c()}
}
