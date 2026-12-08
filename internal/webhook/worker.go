package webhook
import (
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/hex"
 "errors"
 "io"
 "log"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "time"
 "database/sql"
 "github.com/valentinohrynt/GramRift/internal/store"
)
func Validate(target,secret string)error{
 if target==""{return nil};u,e:=url.Parse(target)
 if e!=nil||u.Hostname()==""||u.User!=nil||u.Fragment!=""||(u.Scheme!="https"&&!(u.Scheme=="http"&&(u.Hostname()=="localhost"||u.Hostname()=="127.0.0.1"||u.Hostname()=="::1"))){return errors.New("webhook requires HTTPS or loopback HTTP")}
 if len(secret)<32{return errors.New("webhook secret must contain at least 32 characters")};return nil
}
func Signature(secret,ts,body string)string{m:=hmac.New(sha256.New,[]byte(secret));m.Write([]byte(ts+"."+body));return "sha256="+hex.EncodeToString(m.Sum(nil))}
func Run(ctx context.Context,s *store.Store,target,secret string){
 if target==""{return}
 client:=&http.Client{Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 t:=time.NewTicker(time.Second);defer t.Stop()
 for {select{case <-ctx.Done():return;case <-t.C:}
  d,e:=s.Due(ctx);if e!=nil{if e!=sql.ErrNoRows{log.Print("webhook queue read error")};continue}
  // Never send historical messages to a newly configured endpoint without review.
  if d.Target!=target{if e=s.Complete(ctx,d,false);e!=nil{log.Print("webhook queue update error")};continue}
  ts:=strconv.FormatInt(time.Now().Unix(),10)
  r,e:=http.NewRequestWithContext(ctx,"POST",target,strings.NewReader(d.Body));if e!=nil{continue}
  r.Header.Set("Content-Type","application/json");r.Header.Set("X-GramRift-Event-ID",d.ID);r.Header.Set("X-GramRift-Timestamp",ts);r.Header.Set("X-GramRift-Signature",Signature(secret,ts,d.Body))
  res,e:=client.Do(r);ok:=false;if e==nil{ok=res.StatusCode>=200&&res.StatusCode<300;_,_=io.Copy(io.Discard,io.LimitReader(res.Body,4096));res.Body.Close()}
  if e=s.Complete(ctx,d,ok);e!=nil{log.Print("webhook queue update error")}
 }
}
