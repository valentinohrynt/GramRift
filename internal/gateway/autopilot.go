package gateway

import (
 "context"
 "errors"
 "time"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

var ErrAutopilotBusy=errors.New("gateway browser operation in progress")
func(g *Gateway) AutopilotCurrent(c *instagram.Client,account string)bool{
 g.mu.RLock();defer g.mu.RUnlock()
 return g.client==c&&g.account==account&&g.state=="CONNECTED"&&!g.retired
}
func(g *Gateway) beginAutopilot(ctx context.Context,c *instagram.Client,account string)(context.Context,func(),error){
 if !g.browserMu.TryLock(){return nil,nil,ErrAutopilotBusy}
 g.mu.Lock()
 if g.client!=c||g.account!=account||g.state!="CONNECTED"||g.retired{g.mu.Unlock();g.browserMu.Unlock();return nil,nil,instagram.ErrAuth}
 work,cancel:=context.WithCancel(ctx);g.autopilotCancel=cancel;g.mu.Unlock()
 done:=func(){cancel();g.mu.Lock();g.autopilotCancel=nil;g.mu.Unlock();g.browserMu.Unlock()}
 return work,done,nil
}
func(g *Gateway) CancelAutopilot(){g.mu.RLock();cancel:=g.autopilotCancel;g.mu.RUnlock();if cancel!=nil{cancel()}}
func(g *Gateway) AutopilotProbe(ctx context.Context,c *instagram.Client,account string,v autopilot.Candidate,base string)(*instagram.AutopilotProof,error){
 work,done,e:=g.beginAutopilot(ctx,c,account);if e!=nil{return nil,e};defer done()
 proof,e:=c.ProbeAutopilotRead(work,account,v.Operation,v.Path,v.Document,base,v.Flags,v.ResponseLayout)
 if !g.AutopilotCurrent(c,account){return nil,instagram.ErrAuth}
 return proof,e
}
func(g *Gateway) AutopilotPromote(c *instagram.Client,account string,proof *instagram.AutopilotProof)(string,error){
 if !g.browserMu.TryLock(){return "",ErrAutopilotBusy};defer g.browserMu.Unlock()
 g.mu.RLock();defer g.mu.RUnlock()
 if g.client!=c||g.account!=account||g.state!="CONNECTED"||g.retired{return "",instagram.ErrAuth}
 return c.PromoteAutopilotProof(proof)
}
func(g *Gateway) AutopilotRollback(c *instagram.Client,account,op,path,revision string)error{
 g.mu.RLock();defer g.mu.RUnlock()
 if g.client!=c||g.account!=account||g.state!="CONNECTED"||g.retired{return instagram.ErrAuth}
 return c.RollbackAutopilotRevision(op,path,revision)
}

func(g *Gateway) AutopilotCapture(ctx context.Context,c *instagram.Client,account,op,path,base string)error{
 work,done,e:=g.beginAutopilot(ctx,c,account);if e!=nil{return e};defer done()
 if c.AutopilotRevision(op,path)!=base{return instagram.ErrDrift}
 g.mu.RLock();dir,browser:=g.dir,g.browser;g.mu.RUnlock()
 e=c.CaptureAutopilotRead(work,dir,browser,account,op,path)
 if !g.AutopilotCurrent(c,account){return instagram.ErrAuth}
 if c.AutopilotRevision(op,path)!=base{return instagram.ErrDrift}
 return e
}

func(g *Gateway) ReviewCapturedDocument(ctx context.Context,account,operation,path,doc,ownMedia string)(instagram.ReadReviewReceipt,error){
 c,e:=g.Client();if e!=nil{return instagram.ReadReviewReceipt{},e}
 work,done,e:=g.beginAutopilot(ctx,c,account);if e!=nil{return instagram.ReadReviewReceipt{},e};defer done()
 if c.RateLimitUntil().After(time.Now()){return instagram.ReadReviewReceipt{},instagram.ErrRate}
 g.mu.RLock();dir:=g.dir;g.mu.RUnlock()
 report,e:=instagram.ReadWebCapture(dir,account);if e!=nil{return instagram.ReadReviewReceipt{},instagram.ErrDrift}
 candidate,ok:=report.FreshReadReviewEvidence(operation,path,time.Now().UTC())
 if !ok||candidate.Document!=doc{return instagram.ReadReviewReceipt{},instagram.ErrDrift}
 receipt,e:=c.ReviewCapturedRead(work,account,candidate,ownMedia)
 if !g.AutopilotCurrent(c,account){return instagram.ReadReviewReceipt{},instagram.ErrAuth}
 return receipt,e
}
