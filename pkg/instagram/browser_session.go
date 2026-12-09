package instagram

import (
 "context"
 "errors"
 "strings"
 "time"

 "github.com/chromedp/chromedp"
 "github.com/chromedp/cdproto/network"
)

// Restore only the current, already authorized account into the dedicated
// local browser profile. Never replace a different account, extend an expired
// session, export cookies or send them anywhere except Instagram.
func restoreBrowserSession(ctx context.Context,s Session)error{
 if !s.Valid()||(!s.CookieExpiresAt.IsZero()&&!time.Now().Before(s.CookieExpiresAt)){return ErrAuth}
 return chromedp.Run(ctx,network.Enable(),chromedp.ActionFunc(func(c context.Context)error{
  all,e:=network.GetCookies().WithURLs([]string{Origin+"/",InboxURL}).Do(c);if e!=nil{return errors.New("cannot inspect local Instagram browser session")}
  for _,v:=range all{
   d:=strings.TrimPrefix(v.Domain,".")
   if (d=="instagram.com"||d=="www.instagram.com")&&v.Name=="ds_user_id"&&v.Value!=""&&v.Value!=s.AccountID{return errors.New("different Instagram account in browser profile; reconnect the matching account")}
  }
  for _,name:=range []string{"sessionid","ds_user_id","csrftoken","mid","ig_did","rur","dpr","datr","wd"}{
   value:=s.Cookies[name];if value==""{continue}
   p:=network.SetCookie(name,value).WithURL(Origin+"/").WithDomain(".instagram.com").WithPath("/").WithSecure(true).WithHTTPOnly(name=="sessionid")
   if e=p.Do(c);e!=nil{return errors.New("could not restore local Instagram session")}
  }
  return nil
 }))
}
func verifyBrowserAccount(ctx context.Context,account string)error{
 return chromedp.Run(ctx,chromedp.ActionFunc(func(c context.Context)error{
  all,e:=network.GetCookies().WithURLs([]string{Origin+"/",InboxURL}).Do(c);if e!=nil{return ErrAuth}
  got:="";session:=false
  for _,v:=range all{d:=strings.TrimPrefix(v.Domain,".");if d!="instagram.com"&&d!="www.instagram.com"{continue};if v.Name=="ds_user_id"{if got!=""&&got!=v.Value{return ErrAuth};got=v.Value};if v.Name=="sessionid"&&v.Value!=""{session=true}}
  if got!=account||!session{return ErrAuth};return nil
 }))
}
