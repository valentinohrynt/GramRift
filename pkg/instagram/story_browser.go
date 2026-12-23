package instagram

import (
 "context"
 "errors"
 "fmt"
 "os"
 "net/url"
 "strings"
 "time"
 "unicode"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
)

// Resolve a single active, accessible Story using the existing web session.
// Browser-backed actions require the exact Story URL, not an ordinary DM.
func(c *Client) StoryActionURL(ctx context.Context,id,action,text string)(string,error){
 p:=strings.Split(id,"_");if len(p)!=2||!ValidSocialID(id)||p[1]==c.Session().AccountID{return "",ErrRecipient}
 if action!="story-reply"&&action!="story-comment"{return "",ErrDrift}
 if strings.TrimSpace(text)!=text||len([]rune(text))<1||len([]rune(text))>2200{return "",errors.New("valid Story text required")}
 for _,r:=range text{if unicode.IsControl(r){return "",errors.New("single-line Story text required")}}
 raw,e:=c.storyWeb(ctx,p[1]);if e!=nil{return "",e}
 for _,v:=range SocialContent(raw,c.Session().AccountID){
  if Str(v["story_action_id"])!=id{continue}
  if action=="story-reply"&&v["can_reply"]==false{return "",&socialProtocolError{"STORY_REPLIES_DISABLED"}}
  name:=Str(v["username"]);if !usernamePattern.MatchString(name){return "",ErrDrift}
  return Origin+"/stories/"+name+"/"+p[0]+"/",nil
 }
 return "",&socialProtocolError{"STORY_UNAVAILABLE"}
}

// The browser uses the matching, already-authorized local gateway session.
func BrowserStoryAction(ctx context.Context,profile,executable string,session Session,storyURL,action,text string)(Object,error){
 account:=session.AccountID
 target,e:=url.Parse(storyURL);if e!=nil||target.Scheme!="https"||target.Host!="www.instagram.com"||target.RawQuery!=""||target.Fragment!=""||target.User!=nil{return nil,ErrDrift}
 p:=strings.Split(strings.Trim(target.Path,"/"),"/");if len(p)!=3||p[0]!="stories"||!usernamePattern.MatchString(p[1])||!ValidThreadID(p[2])||!ValidThreadID(account){return nil,ErrDrift}
 if action!="story-reply"&&action!="story-comment"{return nil,ErrDrift}
 capture:=os.Getenv("GRAMRIFT_PROTOCOL_CAPTURE")=="1"
 debug:=os.Getenv("GRAMRIFT_STORY_BROWSER_DEBUG")=="1"||capture
 opts:=append([]chromedp.ExecAllocatorOption{},chromedp.DefaultExecAllocatorOptions[:]...)
 opts=append(opts,chromedp.UserDataDir(profile),chromedp.Flag("lang","en-US"),chromedp.Flag("headless",!debug),chromedp.WindowSize(1440,900))
 opts=append(opts,egressChromeOptions()...)
 if executable!=""{opts=append(opts,chromedp.ExecPath(executable))}
 limit:=45*time.Second;if capture{limit=50*time.Second};work,cancel:=context.WithTimeout(ctx,limit);defer cancel()
 alloc,stop:=chromedp.NewExecAllocator(work,opts...);defer stop()
 browser,closeBrowser:=chromedp.NewContext(alloc);defer closeBrowser()
 if e=restoreBrowserSession(browser,session);e!=nil{return nil,mediaFailure("browser",e.Error(),false,ErrAuth)}
 var recorder *protocolCapture
 if capture{
  recorder=&protocolCapture{started:time.Now(),requests:map[network.RequestID]int{},sockets:map[network.RequestID]string{}}
  chromedp.ListenTarget(browser,recorder.listen)
  if e=chromedp.Run(browser,network.Enable().WithMaxPostDataSize(65536));e!=nil{return nil,mediaFailure("capture","could not enable network observation; nothing submitted",false,nil)}
 }
 if e=chromedp.Run(browser,chromedp.Navigate(storyURL));e!=nil{return nil,mediaFailure("browser","Story browser navigation failed; nothing submitted",false,nil)}
 verifyAccount:=func()error{return verifyBrowserAccount(browser,account)}
 if e=verifyAccount();e!=nil{return nil,mediaFailure("browser","Instagram rejected restored session; reconnect matching account",false,ErrAuth)}
 if capture{return runStoryProtocolCapture(work,profile,recorder)}
 // A narrow, allowlisted UI contract. Never choose a generic textarea, enter
 // key, ordinary inbox composer, or a send button outside the selected composer.
 config:=JSON(Object{"path":target.Path,"action":action,"username":p[1]})
 setup:=`(() => {
  const cfg = `+config+`;
  if(location.origin!=='https://www.instagram.com'||location.pathname.replace(/\/$/,'')!==cfg.path.replace(/\/$/,''))return 'wrong_story';
  const visible=e=>{
   if(!e||!e.getClientRects().length||e.disabled||e.getAttribute('aria-disabled')==='true'||e.closest('[inert],[aria-hidden="true"]'))return false;
   const st=getComputedStyle(e),r=e.getBoundingClientRect();if(st.visibility!=='visible'||st.display==='none'||r.width<1||r.height<1)return false;
   const left=Math.max(0,r.left),right=Math.min(innerWidth,r.right),top=Math.max(0,r.top),bottom=Math.min(innerHeight,r.bottom);
   if(right<=left||bottom<=top)return false;
   return [0.25,0.5,0.75].some(f=>{const hit=document.elementFromPoint(left+(right-left)*f,(top+bottom)/2);return !!hit&&(hit===e||e.contains(hit))});
  };
  const norm=s=>String(s||'').trim().toLowerCase().replace(/[. …:]+$/g,'').replace(/\s+/g,' ');
  const label=e=>[e.getAttribute('aria-label'),e.getAttribute('placeholder'),e.getAttribute('data-placeholder'),e.getAttribute('aria-placeholder'),...(e.getAttribute('aria-labelledby')||'').split(/\s+/).filter(Boolean).map(id=>document.getElementById(id)?.textContent)].map(norm).filter(Boolean);
  const accepted=cfg.action==='story-reply'?['send message','reply to story','reply to this story','reply to','reply','kirim pesan','balas','balas ke']:['add a comment','write a comment','comment on this story','add comment','tulis komentar','tambahkan komentar'];
  const user=cfg.username.toLowerCase();
  const match=l=>accepted.includes(l)||cfg.action==='story-reply'&&['reply to '+user,'reply to @'+user,'balas ke '+user,'balas ke @'+user,'balas '+user,'balas @'+user].includes(l);
  const displayReply=(e,l)=>cfg.action==='story-reply'&&e.tagName==='TEXTAREA'&&/^(reply to|balas ke) .+$/i.test(l)&&!/(comment|komentar)/i.test(l);
  const fields='textarea,input:not([type]),input[type=text],[contenteditable=true]';
  const candidates=[...document.querySelectorAll(fields)].filter(e=>visible(e)&&!e.readOnly&&label(e).some(l=>match(l)||displayReply(e,l)));
  if(candidates.length===1){const e=candidates[0];if((e.value??e.textContent??'').trim())return 'nonempty';e.setAttribute('data-gramrift-story-input','1');e.focus();return 'ready'}
  if(candidates.length>1)return 'ambiguous';
  if(cfg.action==='story-comment'){
   const buttons=[...document.querySelectorAll('button,[role=button]')].filter(e=>visible(e)&&[e.getAttribute('aria-label'),e.querySelector('svg[aria-label]')?.getAttribute('aria-label')].map(norm).some(l=>['comments','story comments','view comments','komentar'].includes(l)));
   if(buttons.length===1&&!document.documentElement.hasAttribute('data-gramrift-comment-open')){document.documentElement.setAttribute('data-gramrift-comment-open','1');buttons[0].click();return 'waiting'}
  }
  return 'waiting';
 })()`
 ready:=false
 lastState:="waiting"
 deadline:=time.Now().Add(20*time.Second)
 for time.Now().Before(deadline){
  var state string
  if e=chromedp.Run(browser,chromedp.Evaluate(setup,&state));e!=nil{lastState="browser_evaluation_failed";break};lastState=state
  if state=="ready"{ready=true;break}
  if state=="ambiguous"||state=="nonempty"||state=="wrong_story"{break}
  select{case <-work.Done():return nil,mediaFailure("browser","native Story control unavailable; nothing submitted",false,nil);case <-time.After(300*time.Millisecond):}
 }
 if debug{diag:=inspectStoryBrowser(browser,target.Path);select{case <-work.Done():case <-time.After(12*time.Second):};return nil,mediaFailure("browser","diagnostic only; nothing submitted; "+diag,false,ErrDrift)}
 if !ready{reason:="native Story composer unavailable";switch lastState{case "ambiguous":reason="multiple visible Story composers";case "nonempty":reason="native composer already contains text";case "wrong_story":reason="Instagram navigated away from the exact Story";case "browser_evaluation_failed":reason="browser composer inspection failed"};return nil,mediaFailure("browser",reason+"; nothing submitted; "+inspectStoryBrowser(browser,target.Path),false,ErrDrift)}
 if e=chromedp.Run(browser,chromedp.SendKeys(`[data-gramrift-story-input="1"]`,text,chromedp.ByQuery));e!=nil{return nil,mediaFailure("browser","could not fill native Story composer; nothing submitted",false,nil)}
 if e=verifyAccount();e!=nil{return nil,mediaFailure("browser","browser account changed; nothing submitted",false,ErrAuth)}
 args:=JSON(Object{"path":target.Path,"action":action,"text":text})
 click:=`(() => {
 const cfg=`+args+`;
 if(location.origin!=='https://www.instagram.com'||location.pathname.replace(/\/$/,'')!==cfg.path.replace(/\/$/,''))return 'wrong_story';
 const inputs=document.querySelectorAll('[data-gramrift-story-input="1"]');if(inputs.length!==1)return 'missing';
 const input=inputs[0];if((input.value??input.textContent??'')!==cfg.text)return 'text_changed';
 const names=cfg.action==='story-reply'?['send','send message','kirim','kirim pesan']:['post','post comment','send comment','posting','kirim komentar'];
 const visible=e=>{const r=e.getBoundingClientRect(),st=getComputedStyle(e);return !!e.getClientRects().length&&st.visibility==='visible'&&st.display!=='none'&&!e.disabled&&e.getAttribute('aria-disabled')!=='true'&&!e.closest('[inert],[aria-hidden="true"]')&&r.bottom>0&&r.right>0&&r.top<innerHeight&&r.left<innerWidth};
 let scope=input.parentElement;
 for(let i=0;scope&&i<5;i++,scope=scope.parentElement){
  if(scope===document.body||scope===document.documentElement)break;
  const other=[...scope.querySelectorAll('textarea,input:not([type]),input[type=text],[contenteditable=true]')].filter(e=>visible(e)&&e!==input);
  if(other.length)break;
  const buttons=[...scope.querySelectorAll('button,[role=button]')].filter(e=>visible(e)&&[e.getAttribute('aria-label'),e.querySelector('svg[aria-label]')?.getAttribute('aria-label'),e.textContent].some(v=>names.includes(String(v||'').trim().toLowerCase())));
  if(buttons.length>1)return 'ambiguous';
  if(buttons.length===1){buttons[0].click();return 'clicked'}
 }
 return 'missing_button';
 })()`
 var state string
 // Once this evaluation begins, transport failure may mean the button was
 // clicked. Never retry and never claim a successful delivery from DOM alone.
 if e=chromedp.Run(browser,chromedp.Evaluate(click,&state));e!=nil{return nil,mediaFailure("browser","native action outcome unknown; inspect Instagram before retry",true,nil)}
 if state!="clicked"{reason:="native send control not confirmed";switch state{case "wrong_story":reason="Instagram advanced to another Story";case "text_changed":reason="native composer text changed";case "ambiguous":reason="multiple candidate send buttons";case "missing":reason="native composer was replaced"};return nil,mediaFailure("browser",reason+"; nothing submitted",false,ErrDrift)}
 // Allow the native client to finish the actual request before closing.
 select{case <-work.Done():case <-time.After(3*time.Second):}
 return Object{"status":"submitted_unverified","verification_required":true,"outcome_unknown":true,"transport":"native_browser","action":action},nil
}

// Diagnostic output is deliberately structural: no HTML, usernames, text,
// URLs, cookies, page screenshots or account credentials leave the browser.
type storyBrowserInspection struct{
 Route string `json:"route"`
 Fields int `json:"fields"`
 Visible int `json:"visible"`
 ReplyLike int `json:"replyLike"`
 CommentLike int `json:"commentLike"`
 Dialogs int `json:"dialogs"`
 Media int `json:"media"`
 Password bool `json:"password"`
}
func(d storyBrowserInspection)summary()string{
 if d.Route!="exact_story"&&d.Route!="other_story"&&d.Route!="login"&&d.Route!="challenge"&&d.Route!="other"{d.Route="unknown"}
 return fmt.Sprintf("route=%s fields=%d visible=%d reply=%d comment=%d dialogs=%d media=%d login=%t",d.Route,d.Fields,d.Visible,d.ReplyLike,d.CommentLike,d.Dialogs,d.Media,d.Password)
}
func inspectStoryBrowser(ctx context.Context,path string)string{
 var d storyBrowserInspection
 js:=`(() => {
 const expected=`+JSON(path)+`,p=location.pathname.replace(/\/$/,'');
 const visible=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return !!e.getClientRects().length&&s.visibility==='visible'&&s.display!=='none'&&r.width>0&&r.height>0&&r.right>0&&r.bottom>0&&r.left<innerWidth&&r.top<innerHeight&&!e.closest('[inert],[aria-hidden="true"]')};
 const fields=[...document.querySelectorAll('textarea,input:not([type]),input[type=text],[contenteditable=true]')],shown=fields.filter(visible);
 const labels=e=>[e.getAttribute('aria-label'),e.getAttribute('placeholder'),e.getAttribute('data-placeholder'),e.getAttribute('aria-placeholder')].filter(Boolean).join(' ').toLowerCase();
 return {route:location.origin!=='https://www.instagram.com'?'other':p===expected.replace(/\/$/,'')?'exact_story':p.startsWith('/stories/')?'other_story':p.startsWith('/accounts/login')?'login':/challenge|checkpoint/.test(p)?'challenge':'other',fields:fields.length,visible:shown.length,replyLike:shown.filter(e=>/reply|balas|send message|kirim pesan/.test(labels(e))).length,commentLike:shown.filter(e=>/comment|komentar/.test(labels(e))).length,dialogs:[...document.querySelectorAll('[role=dialog],dialog')].filter(visible).length,media:[...document.querySelectorAll('video,img')].filter(visible).length,password:[...document.querySelectorAll('input[type=password]')].some(visible)};
 })()`
 if e:=chromedp.Run(ctx,chromedp.Evaluate(js,&d));e!=nil{return "browser inspection unavailable"}
 return d.summary()
}
