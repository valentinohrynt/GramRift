package instagram

import (
 "encoding/json"
 "strings"
 "testing"
)
func TestMixedMediaCaptureShapes(t *testing.T){
 raw:=`{"data":{"items":[{"media_type":1,"image_versions2":{"candidates":[{"url":"PRIVATE"}]}},{"media_type":2,"video_versions":[{"url":"SECRET"}]}]}}`
 _,shape,_,issue:=captureResponse([]byte(raw));if issue!=""{t.Fatal(issue)}
 b,_:=json.Marshal(shape);s:=string(b)
 if !strings.Contains(s,"image_versions2")||!strings.Contains(s,"video_versions")||strings.Contains(s,"PRIVATE")||strings.Contains(s,"SECRET"){t.Fatal(s)}
}
