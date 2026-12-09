package instagram

import (
 "context"
 "errors"
 "strings"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
)

// LocalBrowserCall is a visible Chrome window owned by the gateway. The
// native Instagram client, not GramRift, handles all signaling and media.
type LocalBrowserCall struct{
 Close context.CancelFunc
 Done <-chan struct{}
}
func(c *Client) BrowserCallThread(ctx context.Context,key string)(string,error){
 if !ValidThreadID(key){return "",ErrRecipient}
 t,e:=c.Thread(ctx,key,1);if e!=nil{return "",e}
 id:=Str(t["thread_id"]);if !ValidThreadID(id){return "",ErrDrift}
 if t["is_group"]==true{return "",errors.New("browser calling supports one-to-one chats")}
 users,ok:=t["users"].([]any);if !ok{return "",ErrDrift}
 self:=c.Session().AccountID;others:=map[string]bool{}
 for _,v:=range users{u:=Obj(v);id:=messageString(u["pk"],u["id"],u["pk_id"],u["igid"]);if !ValidThreadID(id){return "",ErrDrift};if id!=self{others[id]=true}}
 if len(others)!=1{return "",ErrRecipient}
 if viewer:=Str(t["viewer_id"]);viewer!=""&&viewer!=self{return "",ErrAuth}
 return id,nil
}
func StartLocalBrowserCall(root,request context.Context,profile,executable,account,thread,mode string)(*LocalBrowserCall,error){
 if !ValidThreadID(account)||!ValidThreadID(thread)||(mode!="voice"&&mode!="video"){return nil,ErrDrift}
 opts:=append([]chromedp.ExecAllocatorOption{},chromedp.DefaultExecAllocatorOptions[:]...)
 opts=append(opts,chromedp.UserDataDir(profile),chromedp.Flag("headless",false),chromedp.Flag("lang","en-US"),chromedp.Flag("mute-audio",false))
 if executable!=""{opts=append(opts,chromedp.ExecPath(executable))}
 life,cancel:=context.WithTimeout(root,2*time.Hour)
 alloc,stop:=chromedp.NewExecAllocator(life,opts...)
 browser,closeBrowser:=chromedp.NewContext(alloc)
 cleanup:=func(){cancel();closeBrowser();stop()}
 success:=false;defer func(){if !success{cleanup()}}()
 start,stopStart:=context.WithTimeout(request,30*time.Second);defer stopStart()
 abort:=context.AfterFunc(start,cancel);defer abort()
 path:="/direct/t/"+thread+"/"
 if e:=chromedp.Run(browser,network.Enable(),chromedp.Navigate(Origin+path));e!=nil{return nil,errors.New("visible Chrome could not open the native conversation; use a desktop host")}
 if e:=chromedp.Run(browser,chromedp.ActionFunc(func(ctx context.Context)error{
  all,e:=network.GetCookies().Do(ctx);if e!=nil{return e};got:=""
  for _,v:=range all{d:=strings.TrimPrefix(v.Domain,".");if v.Name=="ds_user_id"&&(d=="instagram.com"||d=="www.instagram.com"){if got!=""&&got!=v.Value{return ErrAuth};got=v.Value}}
  if got!=account{return ErrAuth};return nil
 }));e!=nil{return nil,errors.New("native browser account not confirmed; reconnect through GramRift")}
 cfg:=JSON(Object{"path":path,"mode":mode})
 js:=`(() => {const cfg=`+cfg+`;if(location.origin!=='https://www.instagram.com'||location.pathname.replace(/\/$/,'')!==cfg.path.replace(/\/$/,''))return 'wrong_thread';
 const names=cfg.mode==='voice'?['audio call','voice call','start audio call','start voice call']:['video call','start video call'];
 const buttons=[...document.querySelectorAll('button,[role=button]')].filter(e=>e.getClientRects().length&&!e.disabled&&e.getAttribute('aria-disabled')!=='true'&&names.includes((e.getAttribute('aria-label')||e.getAttribute('title')||e.textContent||'').trim().toLowerCase()));
 if(buttons.length===1){buttons[0].click();return 'clicked'}return buttons.length>1?'ambiguous':'waiting';})()`
 for {
  var state string
  // Once evaluation begins, a transport failure may conceal an actual call.
  if e:=chromedp.Run(browser,chromedp.Evaluate(js,&state));e!=nil{return nil,mediaFailure("call","native call outcome unknown; check Instagram before retry",true,nil)}
  if state=="clicked"{break}
  if state=="ambiguous"||state=="wrong_thread"{return nil,errors.New("native call control or conversation not confirmed")}
  select{case <-start.Done():return nil,errors.New("native call control unavailable");case <-time.After(300*time.Millisecond):}
 }
 if !abort(){return nil,mediaFailure("call","native call may have started; check Instagram before retry",true,nil)}
 success=true
 done:=make(chan struct{})
 go func(){defer close(done);defer cleanup();b:=chromedp.FromContext(browser).Browser;if b==nil{return};select{case <-life.Done():case <-b.LostConnection:}}()
 return &LocalBrowserCall{Close:cancel,Done:done},nil
}
