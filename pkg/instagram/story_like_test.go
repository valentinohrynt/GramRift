package instagram
import "testing"
func TestStoryLikeVerification(t *testing.T){raw:=Object{"items":[]any{Object{"pk":"123","has_liked":true}}};if verifyStoryLike(raw,"123",true)["status"]!="verified"{t.Fatal("expected confirmed like")};if verifyStoryLike(raw,"123",false)["status"]!="not_confirmed"{t.Fatal("incorrect unlike confirmation")};if verifyStoryLike(raw,"456",true)["status"]!="unverified"{t.Fatal("wrong story confirmed")};if verifyStoryLike(Object{"items":[]any{Object{"pk":"123"}}},"123",true)["status"]!="unverified"{t.Fatal("missing state confirmed")}}

func TestStoryUnlikeUsesNativeContract(t *testing.T){
 if storyUnlikeProfile.Document!="26510485515280697"||storyUnlikeProfile.Name!="usePolarisStoriesV4LikeMutationUnlikeMutation"{t.Fatal("unexpected unlike profile")}
 v:=Obj(storyUnlikeVariables("123","456")["input"]);if v["media_id"]!="123"||v["actor_id"]!="456"||v["client_mutation_id"]!="1"||v["container_module"]!=nil{t.Fatal(v)}
 if storyLikeProfile.Document!="27182485238052618"{t.Fatal("working like path changed")}
}
