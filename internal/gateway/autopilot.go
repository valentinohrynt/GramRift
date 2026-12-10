package gateway

import (
 "context"
 "errors"

 "github.com/valentinohrynt/GramRift/internal/autopilot"
 "github.com/valentinohrynt/GramRift/pkg/instagram"
)

var ErrAutopilotBusy=errors.New("gateway browser operation in progress")
func(g *Gateway) AutopilotCurrent(c *instagram.Client,account string)bool{
 g.mu.RLock();defer g.mu.RUnlock()
 return g.client==c&&g.account==account&&g.state=="CONNECTED"&&!g.retired
}
func(g *Gateway) AutopilotProbe(ctx context.Context,c *instagram.Client,account string,v autopilot.Candidate,base string)(*instagram.AutopilotProof,error){
 if !g.browserMu.TryLock(){return nil,ErrAutopilotBusy};defer g.browserMu.Unlock()
 if !g.AutopilotCurrent(c,account){return nil,instagram.ErrAuth}
 proof,e:=c.ProbeAutopilotRead(ctx,account,v.Operation,v.Path,v.Document,base,v.Flags)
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
