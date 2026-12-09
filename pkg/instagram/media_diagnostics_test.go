package instagram
import("testing";"strings")
func TestMediaAttachmentParsing(t *testing.T){
 for _,v:=range []string{"for (;;);{\"payload\":{\"metadata\":{\"0\":{\"image_id\":9007199254740993}}}}","{\"payload\":{\"metadata\":[{\"fbid\":\"9007199254740993\"}]}}"}{id,e:=parseAttachment([]byte(v));if e!=nil||id!="9007199254740993"{t.Fatal(id,e)}}
 _,e:=parseAttachment([]byte("{\"error\":123,\"errorSummary\":\"secret token must not be printed\"}"));stage,reason,unknown:=ExplainMediaError(e);if stage!="upload"||unknown||!strings.Contains(reason,"123")||strings.Contains(reason,"secret"){t.Fatal(stage,reason,unknown)}
 _,e=parseAttachment([]byte("<html>private session page</html>"));_,reason,unknown=ExplainMediaError(e);if unknown||strings.Contains(reason,"private session"){t.Fatal(reason)}
}
