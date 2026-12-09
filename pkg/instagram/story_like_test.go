package instagram
import "testing"
func TestStoryLikeVerification(t *testing.T){raw:=Object{"items":[]any{Object{"pk":"123","has_liked":true}}};if verifyStoryLike(raw,"123",true)["status"]!="verified"{t.Fatal("expected confirmed like")};if verifyStoryLike(raw,"123",false)["status"]!="not_confirmed"{t.Fatal("incorrect unlike confirmation")};if verifyStoryLike(raw,"456",true)["status"]!="unverified"{t.Fatal("wrong story confirmed")};if verifyStoryLike(Object{"items":[]any{Object{"pk":"123"}}},"123",true)["status"]!="unverified"{t.Fatal("missing state confirmed")}}
