package instagram

import (
 "encoding/json"
 "strings"
 "testing"
)
func TestDoctorPrioritizesMediaContractEvidence(t *testing.T){
 v:=WebCaptureReport{}
 for i:=0;i<90;i++{v.Records=append(v.Records,captureRecord{Method:"GET",Endpoint:"/api/v1/feed/timeline",HTTPStatus:200})}
 v.Records=append(v.Records,captureRecord{Method:"POST",Endpoint:"/api/v1/web/{resource}/delete",HTTPStatus:200,DeletePath:ownedDeleteTemplate,DeleteHost:"www.instagram.com",DeletePathEnding:"slash",MediaIDFormat:"numeric_with_owner",ResponseStatus:"ok",ResponseShape:map[string]any{"payload":map[string]any{"id":"SECRET"}}})
 rows:=v.DoctorEvidence();if len(rows)==0||rows[0]["delete_path_template"]!=ownedDeleteTemplate||rows[0]["response_status"]!="ok"||rows[0]["media_id_format"]!="numeric_with_owner"{t.Fatal(rows)}
 b,_:=json.Marshal(rows);if strings.Contains(string(b),"SECRET"){t.Fatal("raw payload value leaked")}
 if v.Records[0].Method!="GET"{t.Fatal("original capture reordered")}
}
