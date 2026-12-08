package webhook
import("testing";"strings")
func TestExtendedEventFilter(t *testing.T){f,e:=NewFilter("message.reaction,message.edited,chat.typing,message.read","false");if e!=nil||len(f.Events())!=4{t.Fatal(e)};out,allowed,e:=f.Format("{\"id\":\"x\",\"event\":\"message.edited\",\"account_id\":\"1\",\"data\":{\"message_id\":\"m\",\"thread_fbid\":\"t\",\"text\":\"updated\"}}");if e!=nil||!allowed||!strings.Contains(out,"updated"){t.Fatal(out,allowed,e)}}
