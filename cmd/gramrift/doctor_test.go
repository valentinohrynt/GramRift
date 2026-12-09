package main
import("context";"encoding/json";"io";"net/http";"os";"path/filepath";"strings";"testing")
type doctorTransport func(*http.Request)(*http.Response,error)
func(f doctorTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestDoctorConfig(t *testing.T){
 dir:=t.TempDir();d:=openDoctor(dir);if d.public()["enabled"]!=false{t.Fatal("enabled by default")}
 if d.update(doctorInput{doctorConfig:doctorConfig{true,"paid/model",5,"test-key"}})==nil{t.Fatal("paid model accepted")}
 if e:=d.update(doctorInput{doctorConfig:doctorConfig{true,doctorDefault,1,"test-key"}});e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(filepath.Join(dir,"doctor.enc"));if e!=nil||strings.Contains(string(b),"test-key"){t.Fatal("key not encrypted")}
 d=openDoctor(dir);pub,_:=json.Marshal(d.public());if strings.Contains(string(pub),"test-key")||d.public()["key_set"]!=true{t.Fatal("bad public config")}
 if _,e:=d.reserve();e!=nil{t.Fatal(e)};if _,e:=d.reserve();e==nil{t.Fatal("daily limit ignored")}
 if e:=d.update(doctorInput{doctorConfig:doctorConfig{Model:doctorDefault,DailyLimit:1},RemoveKey:true});e!=nil{t.Fatal(e)}
 if d.public()["key_set"]!=false||d.public()["enabled"]!=false{t.Fatal("key not removed")}
}
func TestDoctorAnalysis(t *testing.T){
 d:=openDoctor(t.TempDir());if e:=d.update(doctorInput{doctorConfig:doctorConfig{true,"vendor/model:free",2,"test-key"}});e!=nil{t.Fatal(e)}
 d.recordMedia("default","upload","rejected code 1357031 confidential payload",false);if d.media["default"].Code!="1357031"{t.Fatal("code missing")}
 d.client.Transport=doctorTransport(func(r *http.Request)(*http.Response,error){if r.URL.String()!=doctorBase+"/chat/completions"||r.Header.Get("Authorization")!="Bearer test-key"{t.Fatal("wrong request")};b,_:=io.ReadAll(r.Body);if strings.Contains(string(b),"test-key")||strings.Contains(string(b),"confidential payload")||!strings.Contains(string(b),"vendor/model:free"){t.Fatal("unsafe payload")};return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"model":"vendor/model:free","choices":[{"message":{"content":"Check session"}}]}`)),Header:make(http.Header)},nil})
 v,e:=d.analyze(context.Background(),doctorReport{Evidence:map[string]any{"media":d.media["default"]}},"Why?");if e!=nil||v["analysis"]!="Check session"{t.Fatal(v,e)}
}
