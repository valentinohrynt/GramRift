package main

import (
 "bufio"
 "crypto/sha256"
 "crypto/subtle"
 "errors"
 "fmt"
 "net"
 "net/http"
 "net/url"
 "os"
 "strconv"
 "strings"
)

func loadDotEnv(path string) error {
 file,err:=os.Open(path)
 if os.IsNotExist(err){return nil}
 if err!=nil{return err}
 defer file.Close()
 scanner:=bufio.NewScanner(file)
 for scanner.Scan(){
  line:=strings.TrimSpace(scanner.Text())
  if line==""||strings.HasPrefix(line,"#"){continue}
  k,v,ok:=strings.Cut(line,"=")
  k=strings.TrimSpace(k);v=strings.TrimSpace(v)
  if !ok||k==""||strings.ContainsAny(k," \t"){return errors.New("invalid .env entry")}
  if len(v)>=2&&((v[0]=='"'&&v[len(v)-1]=='"')||(v[0]=='\''&&v[len(v)-1]=='\'')){v=v[1:len(v)-1]}
  if _,exists:=os.LookupEnv(k);!exists{if err=os.Setenv(k,v);err!=nil{return err}}
 }
 return scanner.Err()
}

type credentials struct{username,password [32]byte}
func parseAuth(raw string)([]credentials,error){
 var accounts []credentials
 for _,entry:=range strings.Split(raw,","){
  user,pass,ok:=strings.Cut(strings.TrimSpace(entry),":")
  if !ok||user==""||pass==""{return nil,errors.New("APP_BASIC_AUTH must use username:password")}
  accounts=append(accounts,credentials{sha256.Sum256([]byte(user)),sha256.Sum256([]byte(pass))})
 }
 return accounts,nil
}
func (a credentials) match(user,pass [32]byte) int {
 return subtle.ConstantTimeCompare(a.username[:],user[:])&subtle.ConstantTimeCompare(a.password[:],pass[:])
}
func authorized(r *http.Request,accounts []credentials)bool{
 u,p,ok:=r.BasicAuth();if !ok{return false}
 uh,ph:=sha256.Sum256([]byte(u)),sha256.Sum256([]byte(p))
 matched:=0
 for _,a:=range accounts{matched|=a.match(uh,ph)}
 return matched==1
}
func sameOrigin(r *http.Request)bool{
 if r.Method=="GET"||r.Method=="HEAD"||r.Method=="OPTIONS"{return true}
 if r.Header.Get("Sec-Fetch-Site")=="cross-site"{return false}
 if origin:=r.Header.Get("Origin");origin!=""{
  scheme:="http";if trustedProxyRequest(r){scheme="https"};u,e:=url.Parse(origin);if e!=nil||u.Scheme!=scheme||!strings.EqualFold(u.Host,r.Host){return false}
 }
 return true
}
func containerModeEnabled()(bool,error){
 raw,ok:=os.LookupEnv("GRAMRIFT_CONTAINER_MODE")
 if !ok||strings.TrimSpace(raw)==""{return false,nil}
 enabled,e:=strconv.ParseBool(strings.TrimSpace(raw))
 if e!=nil{return false,errors.New("GRAMRIFT_CONTAINER_MODE must be true or false")}
 return enabled,nil
}
func listenerHostAllowed(host string,container bool)bool{
 switch host{
 case "127.0.0.1","localhost","::1":return true
 case "0.0.0.0":return container
 default:return false
 }
}
func localAddr()(string,error){
 container,e:=containerModeEnabled();if e!=nil{return "",e}
 addr:=os.Getenv("GRAMRIFT_ADDR")
 if addr==""{addr=net.JoinHostPort(env("APP_HOST","127.0.0.1"),env("APP_PORT","18743"))}
 h,_,e:=net.SplitHostPort(addr)
 if e!=nil||!listenerHostAllowed(h,container){
  if container{return "",fmt.Errorf("container mode only supports loopback or 0.0.0.0 APP_HOST/GRAMRIFT_ADDR")}
  return "",fmt.Errorf("initial release only supports loopback APP_HOST/GRAMRIFT_ADDR")
 }
 return addr,nil
}
func basicMiddleware(next http.Handler,accounts []credentials)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/health"&&!authorized(r,accounts){
   w.Header().Set("WWW-Authenticate", "Basic realm=\"GramRift\", charset=\"UTF-8\"")
   fail(w,401,"authentication required");return
  }
  if !sameOrigin(r){fail(w,403,"cross-origin mutation denied");return}
  next.ServeHTTP(w,r)
 })
}
