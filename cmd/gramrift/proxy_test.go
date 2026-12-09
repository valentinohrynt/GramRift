package main
import("testing";"net/http/httptest")
func TestTrustedProxy(t *testing.T){
 t.Setenv("APP_PUBLIC_URL","https://gateway.example.test")
 r:=httptest.NewRequest("POST","http://gateway.example.test/send/message",nil);r.RemoteAddr="127.0.0.1:12345";r.Header.Set("X-Forwarded-Proto","https");r.Header.Set("Origin","https://gateway.example.test")
 if !permittedHost(r)||!sameOrigin(r){t.Fatal("configured proxy refused")}
 r.Header.Set("Origin","https://evil.example.test");if sameOrigin(r){t.Fatal("foreign origin accepted")}
 r.RemoteAddr="192.0.2.10:12345";if permittedHost(r){t.Fatal("untrusted peer accepted")}
 if validatePublicAuth("admin:admin")==nil{t.Fatal("weak public password accepted")}
 if _,e:=publicURL("https://example.test/path");e==nil{t.Fatal("path accepted")}
}
