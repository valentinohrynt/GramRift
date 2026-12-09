package instagram

import (
 "encoding/json"
 "testing"
)

func TestGraphQLReadFramingAndIdentity(t *testing.T){
 body:=`{"data":{"items":[{"pk":2110901750722920960,"user":{"pk":"123"}}]},"hasNext":true}
{"incremental":[{"path":["items",0],"data":{"caption":{"text":"hello"}}}],"hasNext":false}`
 out,e:=decodeGraphQLRead([]byte(body));if e!=nil{t.Fatal(e)}
 items,ok:=Obj(out["data"])["items"].([]any);if !ok||len(items)!=1{t.Fatal(out)}
 m:=Obj(items[0]);if m["pk"]!=json.Number("2110901750722920960")||Obj(m["caption"])["text"]!="hello"{t.Fatal(m)}
 for _,bad:=range []string{
  `{"data":{"items":[]},"hasNext":true}`,
  `{"data":{"item":{"pk":"123"}},"hasNext":true} {"path":["item"],"data":{"pk":"456"},"hasNext":false}`,
  `{"data":{"items":[]},"hasNext":true} {"incremental":[{"path":["items",2],"items":[{"pk":"123"}]}],"hasNext":false}`,
  `{"data":{"items":[]},"hasNext":true} {"unexpected":"value","hasNext":false}`,
 }{if _,e=decodeGraphQLRead([]byte(bad));e==nil{t.Fatal("accepted invalid stream",bad)}}
}
func TestGraphQLReadMultipartAndAppend(t *testing.T){
 body:="--sample\r\nContent-Type: application/json\r\n\r\n{\"data\":{\"items\":[]},\"hasNext\":true}\r\n--sample\r\nContent-Type: application/json\r\n\r\n{\"incremental\":[{\"path\":[\"items\",0],\"items\":[{\"pk\":\"123\"}]}],\"hasNext\":false}\r\n--sample--\r\n"
 out,e:=decodeGraphQLRead([]byte(body));if e!=nil{t.Fatal(e)}
 rows,ok:=Obj(out["data"])["items"].([]any);if !ok||len(rows)!=1||Obj(rows[0])["pk"]!="123"{t.Fatal(out)}
}
