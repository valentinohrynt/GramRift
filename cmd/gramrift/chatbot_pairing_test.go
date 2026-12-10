package main
import("testing";"strings")
func TestChatbotWebhookFields(t *testing.T){
 original:=strings.Repeat("s",64)
 url,secret,events,e:=chatbotWebhookFields("http://127.0.0.1:8000/api/webhooks/gramrift","https://example.com/events",original,"message.reaction",false)
 if e!=nil||secret!=original||!strings.Contains(url,"https://example.com/events")||!strings.Contains(url,"127.0.0.1:8000")||!strings.Contains(events,"message.reaction")||!strings.Contains(events,"comment.received"){t.Fatal(url,events,e)}
 next,_,_,e:=chatbotWebhookFields("http://127.0.0.1:8000/api/webhooks/gramrift",url,secret,events,false);if e!=nil||next!=url{t.Fatal(next,e)}
 if _,_,_,e=chatbotWebhookFields("http://example.com/webhook",url,secret,events,false);e==nil{t.Fatal("nonloopback HTTP accepted")}
}
