package instagram

import "testing"

func TestCapturedStoryReplyVariables(t *testing.T){
 v:=storyReplyVariables("123","456","hello","789")
 d,s:=Obj(v["data"]),Obj(v["send_data"])
 if storyReplyProfile.Document!="29327482173525974"||storyReplyProfile.Name!="IGDirectStoryShareReplyMutation"||storyReplyProfile.Path!="/api/graphql"{t.Fatal("wrong observed mutation")}
 if d["media_id"]!="123"||d["reel_id"]!="456"||d["share_client_context"]!="789"||s["offline_threading_id"]!="789"||s["recipient_users"]!="[\"456\"]"||s["thread_id"]!=nil||Obj(d["text"])["sensitive_string_value"]!="hello"{t.Fatal("captured variable contract changed")}
}
func TestNativeStoryReplyReceipt(t *testing.T){
 raw:=Object{"data":Object{"direct_story_share_reply_with_slide_message_response":Object{"message_id":"mid.example","timestamp_ms":"123"}}}
 v,e:=decodeStoryReplyReceipt(raw,"789");if e!=nil||v["message_id"]!="mid.example"||v["status"]!="acknowledged"||v["verification_required"]!=true{t.Fatal(v,e)}
 for _,r:=range []Object{{},{"data":Object{"direct_story_share_reply_with_slide_message_response":Object{"id":"123"}}},{"errors":[]any{Object{"message":"rejected"}},"data":raw["data"]}}{if _,e:=decodeStoryReplyReceipt(r,"789");e==nil{t.Fatal("missing or erroneous acknowledgement accepted")}}
}
