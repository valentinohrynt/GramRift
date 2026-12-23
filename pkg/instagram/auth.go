package instagram

import (
 "context"
 "errors"
 "fmt"
 "net/url"
 "os"
 "strings"
 "time"
 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
)

// Session is private account data. Never serialize it to a gateway response.
type Session struct { Cookies map[string]string; UserAgent, DeviceID, AccountID string; AuthenticatedAt, CookieExpiresAt, LastValidatedAt time.Time }
func (s Session) Valid() bool {return s.Cookies["sessionid"]!="" && s.Cookies["csrftoken"]!="" && s.Cookies["ds_user_id"]!="" && s.AccountID==s.Cookies["ds_user_id"]}

// BrowserLogin leaves the visible browser open until the user completes the
// official login/verification flow or cancels. A missing cookie is NOT an error.
func BrowserLogin(ctx context.Context, profile, executable string, state func(string)) (Session,error) {
 opts:=append([]chromedp.ExecAllocatorOption{},chromedp.DefaultExecAllocatorOptions[:]...)
 opts=append(opts,chromedp.Flag("enable-automation",false),chromedp.Flag("headless",false),chromedp.UserDataDir(profile),chromedp.Flag("lang","en-US"))
 opts=append(opts,egressChromeOptions()...)
 if strings.EqualFold(strings.TrimSpace(os.Getenv("GRAMRIFT_REMOTE_BROWSER")),"true") {opts=append(opts,chromedp.Flag("disable-blink-features","AutomationControlled"),chromedp.WindowSize(1280,800))}
 if executable!="" {opts=append(opts,chromedp.ExecPath(executable))}
 alloc,stop:=chromedp.NewExecAllocator(ctx,opts...);defer stop()
 browser,closeBrowser:=chromedp.NewContext(alloc);defer closeBrowser()
 state("LAUNCHING_BROWSER")
 if err:=chromedp.Run(browser,network.Enable(),chromedp.Navigate(Origin+"/"));err!=nil{if strings.Contains(err.Error(),"ERR_HTTP_RESPONSE_CODE_FAILURE"){return Session{},fmt.Errorf("%w: browser navigation received an HTTP error; check egress IP or rate limit",ErrRate)};return Session{},fmt.Errorf("browser launch or navigation failed: %w",err)}
 state("WAITING_FOR_LOGIN")
 t:=time.NewTicker(2*time.Second);defer t.Stop()
 last:=""
 for {
  select {case <-ctx.Done():return Session{},ctx.Err();case <-browser.Done():return Session{},errors.New("browser closed before login completed");case <-t.C:}
  var href,ua,ready string
  cookies:=map[string]string{};var expires time.Time
  check,cancel:=context.WithTimeout(browser,12*time.Second)
  err:=chromedp.Run(check,chromedp.Location(&href),chromedp.Evaluate("navigator.userAgent",&ua),chromedp.Evaluate("document.readyState",&ready),chromedp.ActionFunc(func(c context.Context) error {
   all,e:=network.GetCookies().Do(c);if e!=nil{return e}
   for _,v:=range all {d:=strings.TrimPrefix(v.Domain,".");if d=="instagram.com"||d=="www.instagram.com"{cookies[v.Name]=v.Value;if v.Name=="sessionid"&&v.Expires>0{expires=time.Unix(int64(v.Expires),0).UTC()}}}
   return nil
  }))
  cancel()
  if err!=nil {if browser.Err()!=nil{return Session{},errors.New("browser closed before login completed")};continue}
  u,e:=url.Parse(href)
  if e!=nil || u.Scheme!="https" || (u.Hostname()!="www.instagram.com"&&u.Hostname()!="instagram.com"){continue}
  if strings.Contains(u.Path,"challenge")||strings.Contains(u.Path,"checkpoint")||strings.Contains(u.Path,"two_factor"){state("WAITING_FOR_VERIFICATION");continue}
  state("WAITING_FOR_LOGIN")
  s:=Session{Cookies:cookies,UserAgent:ua,DeviceID:cookies["ig_did"],AccountID:cookies["ds_user_id"],AuthenticatedAt:time.Now().UTC(),CookieExpiresAt:expires}
  if ready=="loading"||!s.Valid(){continue}
  if s.DeviceID=="" {s.DeviceID=ID()}
  // Validate once per changed session, not on every polling tick.
  if last==cookies["sessionid"]{continue};last=cookies["sessionid"]
  state("VALIDATING_SESSION")
  client,e:=NewClient(s,DefaultProfile)
  if e!=nil{return Session{},fmt.Errorf("browser login client: %w",e)}
  _,e=client.Inbox(ctx)
  if e==nil {validated:=client.Session();_ =chromedp.Cancel(browser);return validated,nil}
  if errors.Is(e,ErrAuth){state("WAITING_FOR_VERIFICATION");continue}
  return Session{},fmt.Errorf("browser login validation: %w",e)
 }
}
