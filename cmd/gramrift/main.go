package main

import(
 "context"
 "crypto/rand"
 "crypto/subtle"
 "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "log"
 "net"
 "net/http"
 "os"
 "os/signal"
 "path/filepath"
 "strings"
 "time"
 "github.com/valentinohrynt/GramRift/internal/gateway"
 "github.com/valentinohrynt/GramRift/internal/store"
 "github.com/valentinohrynt/GramRift/internal/webhook"
)

//go:embed index.html
var web embed.FS
func env(k,fallback string)string{if v:=os.Getenv(k);v!=""{return v};return fallback}
func key(dir string)(string,error){
 if v:=os.Getenv("GRAMRIFT_API_KEY");v!=""{if len(v)<32{return "",errors.New("API key must contain at least 32 characters")};return v,nil}
 p:=filepath.Join(dir,"api-key");if b,e:=os.ReadFile(p);e==nil{v:=strings.TrimSpace(string(b));if len(v)<32{return "",errors.New("invalid API key file")};return v,nil}else if !os.IsNotExist(e){return "",e}
 var b [32]byte;if _,e:=rand.Read(b[:]);e!=nil{return "",e};v:=hex.EncodeToString(b[:]);return v,os.WriteFile(p,[]byte(v+"\n"),0600)
}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,status int,msg string){write(w,status,map[string]string{"error":msg})}
func safeInput(r *http.Request,v any)error{d:=json.NewDecoder(io.LimitReader(r.Body,64<<10));d.DisallowUnknownFields();if e:=d.Decode(v);e!=nil{return e};var extra any;if d.Decode(&extra)!=io.EOF{return errors.New("unexpected trailing JSON")};return nil}
func main(){
 dir,e:=filepath.Abs(env("GRAMRIFT_DATA","data"));if e!=nil{log.Fatal(e)};if e=os.MkdirAll(dir,0700);e!=nil{log.Fatal(e)}
 token,e:=key(dir);if e!=nil{log.Fatal(e)}
 target:=os.Getenv("GRAMRIFT_WEBHOOK_URL");secret:=os.Getenv("GRAMRIFT_WEBHOOK_SECRET");if e=webhook.Validate(target,secret);e!=nil{log.Fatal(e)}
 s,e:=store.Open(filepath.Join(dir,"gateway.db"));if e!=nil{log.Fatal(e)};defer s.DB.Close()
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt);defer cancel()
 g:=gateway.New(ctx,dir,os.Getenv("GRAMRIFT_CHROME"),target,s)
 go webhook.Run(ctx,s,target,secret)
 if _,e=os.Stat(filepath.Join(dir,"session.json"));e==nil{_ =g.Start(false)}
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /{$}",func(w http.ResponseWriter,r *http.Request){b,_:=web.ReadFile("index.html");w.Header().Set("Content-Type","text/html; charset=utf-8");w.Write(b)})
 mux.HandleFunc("GET /health",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]string{"status":"ok"})})
 api:=http.NewServeMux()
 api.HandleFunc("GET /api/v1/status",func(w http.ResponseWriter,r *http.Request){write(w,200,g.Status())})
 api.HandleFunc("POST /api/v1/session/login",func(w http.ResponseWriter,r *http.Request){if e:=g.Start(true);e!=nil{fail(w,409,e.Error());return};write(w,202,g.Status())})
 api.HandleFunc("POST /api/v1/session/reconnect",func(w http.ResponseWriter,r *http.Request){if e:=g.Start(false);e!=nil{fail(w,409,e.Error());return};write(w,202,g.Status())})
 api.HandleFunc("POST /api/v1/session/disconnect",func(w http.ResponseWriter,r *http.Request){g.Stop();write(w,202,g.Status())})
 api.HandleFunc("GET /api/v1/events",func(w http.ResponseWriter,r *http.Request){ev,e:=s.Recent(r.Context(),g.Account());if e!=nil{fail(w,500,"event store unavailable");return};write(w,200,ev)})
 api.HandleFunc("GET /api/v1/inbox",func(w http.ResponseWriter,r *http.Request){c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.Inbox(r.Context());if e!=nil{fail(w,502,"inbox request failed; check session and protocol");return};write(w,200,v)})
 api.HandleFunc("GET /api/v1/threads/{key}",func(w http.ResponseWriter,r *http.Request){c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.Thread(r.Context(),r.PathValue("key"),20);if e!=nil{fail(w,502,"thread request failed");return};write(w,200,v)})
 api.HandleFunc("POST /api/v1/messages/text",func(w http.ResponseWriter,r *http.Request){
  var in struct{Thread string "json:\"thread_fbid\"";Text string "json:\"text\"";Reply string "json:\"reply_to_message_id\""}
  if e:=safeInput(r,&in);e!=nil||strings.TrimSpace(in.Thread)==""||strings.TrimSpace(in.Text)==""||len(in.Text)>10000{fail(w,400,"valid thread_fbid and text required");return}
  c,e:=g.Client();if e!=nil{fail(w,409,e.Error());return};v,e:=c.SendText(r.Context(),in.Thread,in.Text,in.Reply);if e!=nil{fail(w,502,"send failed or outcome unknown; check inbox before retrying");return};write(w,200,v)
 })
 mux.Handle("/api/",http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+token))!=1{fail(w,401,"unauthorized");return};api.ServeHTTP(w,r)
 }))
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  // Protect local browser endpoints from cross-origin form submissions and DNS rebinding.
  host:=r.Host;if h,_,e:=net.SplitHostPort(host);e==nil{host=h}
  if host!="localhost"&&host!="127.0.0.1"&&host!="[::1]"&&host!="::1"{fail(w,403,"local host required");return}
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("X-Frame-Options","DENY");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'")
  mux.ServeHTTP(w,r)
 })
 addr:=env("GRAMRIFT_ADDR","127.0.0.1:18743");h,_,e:=net.SplitHostPort(addr);if e!=nil||(h!="127.0.0.1"&&h!="localhost"&&h!="::1"){log.Fatal("initial release only supports loopback bind")}
 server:=&http.Server{Addr:addr,Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:20*time.Second,WriteTimeout:60*time.Second,IdleTimeout:60*time.Second}
 go func(){<-ctx.Done();g.Stop();c,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ =server.Shutdown(c)}()
 listener,e:=net.Listen("tcp",addr);if e!=nil{log.Fatalf("Cannot bind GramRift to %s: %v. Stop the conflicting service or set GRAMRIFT_ADDR to another loopback port (example: 127.0.0.1:18744).",addr,e)}
 defer listener.Close()
 fmt.Printf("GramRift: http://%s\nAPI key: read %s or GRAMRIFT_API_KEY\n",listener.Addr(),filepath.Join(dir,"api-key"))
 if e=server.Serve(listener);e!=nil&&e!=http.ErrServerClosed{log.Fatal(e)}
}
