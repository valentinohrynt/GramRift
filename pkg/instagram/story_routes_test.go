package instagram
import "testing"
func TestStoryLikeRouteNames(t *testing.T){if storyLikePath("story-like")!="/api/v1/story_interactions/send_story_like/"||storyLikePath("story-unlike")!="/api/v1/story_interactions/unsend_story_like/"{t.Fatal("incorrect story mutation route")}}
