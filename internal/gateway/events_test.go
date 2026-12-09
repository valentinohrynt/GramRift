package gateway
import("testing";"github.com/valentinohrynt/GramRift/pkg/instagram")
func TestExtendedEvents(t *testing.T){
 e,p:=extendedDGW(instagram.Object{"__typename":"SlideUQPPCreateReaction","thread_fbid":"123","message_id":"mid.test","reaction":instagram.Object{"reaction":"heart","sender_fbid":"456"}});if e!="message.reaction"||p["emoji"]!="heart"{t.Fatal(e,p)}
 e,p=extendedIris(instagram.Object{"op":"replace","path":"/direct_v2/threads/123/items/456/text","value":"edited"});if e!="message.edited"||p["text"]!="edited"{t.Fatal(e,p)}
 e,p=extendedIris(instagram.Object{"op":"replace","path":"/direct_v2/threads/123/activity_indicator","value":instagram.Object{"activity_status":"0"}});if e!="chat.typing"||p["active"]!=false{t.Fatal(e,p)}
 e,p=extendedIris(instagram.Object{"op":"replace","path":"/direct_v2/threads/123/last_seen_at/456","value":instagram.Object{"item_id":"789"}});if e!="message.read"||p["item_id"]!="789"{t.Fatal(e,p)}
 if e,_=extendedIris(instagram.Object{"path":"/direct_v2/threads/123/items/456/reactions","value":[]any{}});e!=""{t.Fatal("aggregate reaction misclassified")}
}
