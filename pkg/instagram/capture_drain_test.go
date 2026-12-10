package instagram

import (
 "testing"
 "time"
 "github.com/chromedp/cdproto/network"
)
func TestCaptureStopDrainsObservedRequest(t *testing.T){
 id:=network.RequestID("fixture")
 c:=&protocolCapture{rows:[]captureRecord{{Method:"POST",Endpoint:"/api/v1/web/{resource}/delete",HTTPStatus:200}},requests:map[network.RequestID]int{id:0}}
 c.loadResponse=func(network.RequestID)([]byte,error){return []byte(`{"status":"ok"}`),nil}
 done:=make(chan struct{});go func(){c.finishResponses();close(done)}()
 until:=time.Now().Add(time.Second)
 for{c.mu.Lock();ready:=c.draining;c.mu.Unlock();if ready{break};if time.Now().After(until){t.Fatal("drain not started")};time.Sleep(time.Millisecond)}
 c.listen(&network.EventLoadingFinished{RequestID:id})
 <-done
 c.mu.Lock();defer c.mu.Unlock()
 if !c.sealed||c.rows[0].ResponseStatus!="ok"||c.rows[0].ResponseShape==nil{t.Fatal(c.rows)}
}
