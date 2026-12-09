package instagram
import "testing"
func TestStoryWebLikeVariables(t *testing.T){v:=Obj(storyLikeVariables("123_456","789")["input"]);if v["media_id"]!="123_456"||v["actor_id"]!="789"||v["container_module"]!="reel_feed_timeline"||Str(v["client_mutation_id"])==""{t.Fatal(v)};if !isSocialQuery(storyLikeProfile.Name)||!isSocialQuery(storyUnlikeProfile.Name){t.Fatal("mutation errors must use social diagnostics")}}
