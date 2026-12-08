package webhook
import("context";"encoding/json";"io";"net/http";"net/http/httptest";"strings";"testing")
func TestFormatAndSignature(t *testing.T){
 f,e:=NewFilter("message","false");if e!=nil{t.Fatal(e)}
 raw:="{\"id\":\"evt\",\"event\":\"message.received\",\"account_id\":\"1\",\"data\":{\"message_id\":\"2\",\"thread_fbid\":\"3\",\"sender_id\":\"4\",\"text\":\"hi\"}}"
 b,ok,e:=f.Format(raw);if e!=nil||!ok{t.Fatal(e)}
 var v map[string]any;if e=json.Unmarshal([]byte(b),&v);e!=nil{t.Fatal(e)}
 p:=v["payload"].(map[string]any);if v["event"]!="message"||p["chat_id"]!="3"||p["body"]!="hi"||p["is_from_me"]!=false{t.Fatalf("%v",v)}
 if _,ok,e=f.Format(strings.Replace(raw,"message.received","message.sent",1));e!=nil||ok{t.Fatal("outgoing should be excluded")}
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  body,_:=io.ReadAll(r.Body);if r.Header.Get("X-Hub-Signature-256")!=Signature("test-secret",string(body)){t.Error("bad signature")};w.WriteHeader(204)
 }));defer srv.Close()
 if e=Test(context.Background(),srv.URL,"test-secret");e!=nil{t.Fatal(e)}
}
