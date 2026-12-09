package webhook
import("testing";"encoding/json")
func TestWebhookProfileEnvelope(t *testing.T){
 f,e:=NewFilter("message","false");if e!=nil{t.Fatal(e)}
 b,ok,e:=f.format("{\"id\":\"evt\",\"event\":\"message.received\",\"account_id\":\"123\",\"data\":{\"schema_version\":2,\"message_id\":\"mid.1\",\"thread_fbid\":\"1234\",\"text\":\"hi\",\"attachments\":[],\"reply_to\":null,\"links\":[]}}","profile-x")
 if e!=nil||!ok{t.Fatal(e)}
 var v map[string]any;if e=json.Unmarshal([]byte(b),&v);e!=nil{t.Fatal(e)}
 if v["profile_id"]!="profile-x"||v["session_id"]!="default"||v["platform"]!="instagram"{t.Fatalf("%#v",v)}
 p:=v["payload"].(map[string]any);if p["body"]!="hi"||p["chat_id"]!="1234"||p["attachments"]==nil{t.Fatalf("%#v",p)}
}

func TestSharedCommerceWebhook(t *testing.T){
 p:=map[string]any{"message_id":"mid.abc","thread_key":"123","thread_fbid":"456","type":"link","links":[]any{"https://www.instagram.com/p/B/"},"reply_to":map[string]any{"available":true,"type":"share","share":map[string]any{"metadata_available":true}}}
 addSharedContextURLs(p);if p["shared_context_url"]!="/social/shared/mid.abc?thread_fbid=456&thread_key=123"{t.Fatal(p)}
 q:=p["reply_to"].(map[string]any);if q["shared_context_url"]!="/social/shared/mid.abc?quoted=true&thread_fbid=456&thread_key=123"{t.Fatal(q)}
 q["type"]="ephemeral";delete(q,"shared_context_url");addSharedContextURLs(p);if q["shared_context_url"]!=nil{t.Fatal("ephemeral context exposed")}
}
