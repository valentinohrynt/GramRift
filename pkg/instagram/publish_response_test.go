package instagram

import (
 "strings"
 "testing"
)
func TestWebPublishConfigureResponses(t *testing.T){
 for _,body:=range []string{
 `{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}`,
 `for (;;);{"error":0,"payload":{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}}`,
 `{"medias":[{"status":"COMPLETED","media_dict":{"pk":"123","user":{"pk":"456"}}}]}`,
 }{v,e:=decodeWebPublishResponse([]byte(body),"456");if e!=nil||v["media_id"]!="123"||v["verification_required"]!=true{t.Fatal(v,e)}}
 for _,body:=range []string{
 `{"error":"rejected","payload":{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}}`,
 `{"status":"fail","payload":{"status":"ok","media":{"pk":"123","user":{"pk":"456"}}}}`,
 `{"payload":{"statusCode":202}}`,
 `{"medias":[{"status":"PENDING"}]}`,
 `{"status":"ok","media":{"pk":"123","user":{"pk":"999"}}}`,
 }{if _,e:=decodeWebPublishResponse([]byte(body),"456");e==nil{t.Fatal("accepted invalid result")}}
 _,e:=decodeWebPublishResponse([]byte("<html>private-content</html>"),"456")
 _,reason,unknown:=ExplainMediaError(e);if !unknown||!strings.Contains(reason,"HTML")||strings.Contains(reason,"private-content"){t.Fatal(reason,unknown)}
}
