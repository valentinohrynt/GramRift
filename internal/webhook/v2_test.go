package webhook
import("testing";"encoding/json")
func TestV2WebhookProfile(t *testing.T){
 f,e:=NewFilter("message","false");if e!=nil{t.Fatal(e)}
 b,ok,e:=f.format("{\"id\":\"evt\",\"event\":\"message.received\",\"account_id\":\"123\",\"data\":{\"schema_version\":2,\"message_id\":\"mid.1\",\"thread_fbid\":\"1234\",\"text\":\"hi\",\"attachments\":[],\"reply_to\":null,\"links\":[]}}","profile-x")
 if e!=nil||!ok{t.Fatal(e)}
 var v map[string]any;if e=json.Unmarshal([]byte(b),&v);e!=nil{t.Fatal(e)}
 if v["profile_id"]!="profile-x"||v["session_id"]!="default"||v["platform"]!="instagram"{t.Fatalf("%#v",v)}
 p:=v["payload"].(map[string]any);if p["body"]!="hi"||p["chat_id"]!="1234"||p["attachments"]==nil{t.Fatalf("%#v",p)}
}
