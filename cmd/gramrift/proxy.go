package main

import("errors";"net";"net/http";"net/url";"os";"regexp";"strings")
var publicHostPattern=regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)+$")
func publicURL(raw string)(*url.URL,error){
 if raw==""{return nil,nil}
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||(u.Path!=""&&u.Path!="/")||u.Port()!=""||!publicHostPattern.MatchString(u.Host)||len(u.Host)>253||net.ParseIP(u.Host)!=nil{return nil,errors.New("APP_PUBLIC_URL must be a single HTTPS DNS hostname without port or path")}
 for _,label:=range strings.Split(u.Host,"."){if len(label)>63{return nil,errors.New("invalid public hostname")}}
 return u,nil
}
func trustedProxyRequest(r *http.Request)bool{
 u,e:=publicURL(os.Getenv("APP_PUBLIC_URL"));if e!=nil||u==nil||!strings.EqualFold(u.Host,r.Host)||r.Header.Get("X-Forwarded-Proto")!="https"{return false}
 peer,_,e:=net.SplitHostPort(r.RemoteAddr);return e==nil&&net.ParseIP(peer)!=nil&&net.ParseIP(peer).IsLoopback()
}
func permittedHost(r *http.Request)bool{
 host:=r.Host;if h,_,e:=net.SplitHostPort(host);e==nil{host=h}
 if host=="localhost"||host=="127.0.0.1"||host=="[::1]"||host=="::1"||trustedProxyRequest(r){return true}
 if container,err:=containerModeEnabled();err==nil&&container{
  return strings.EqualFold(host,"host.docker.internal")||strings.EqualFold(host,"gateway.docker.internal")
 }
 return false
}
func validatePublicAuth(raw string)error{
 u,e:=publicURL(os.Getenv("APP_PUBLIC_URL"));if e!=nil{return e};if u==nil{return nil}
 for _,entry:=range strings.Split(raw,","){_,password,ok:=strings.Cut(strings.TrimSpace(entry),":");if !ok||len(password)<16{return errors.New("public HTTPS requires each administrator password to contain at least 16 characters")}}
 return nil
}
