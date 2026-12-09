package instagram
import "testing"
func TestStoryWebRoute(t *testing.T){
 if got:=storyMediaPath("123");got!="/api/v1/feed/reels_media/?reel_ids=123"{t.Fatal(got)}
 for _,raw:=range []Object{
 {"reels":Object{"123":Object{"id":"123","user":Object{"pk":"123","username":"friend"},"items":[]any{Object{"pk":"456","media_type":"1","image_versions2":Object{"candidates":[]any{Object{"url":"https://x.fbcdn.net/photo.jpg"}}}}}},"999":Object{"id":"999","items":[]any{Object{"pk":"111"}}}}},
 {"reels_media":[]any{Object{"id":"123","user":Object{"pk":"123","username":"friend"},"items":[]any{Object{"pk":"456","media_type":"1","image_versions2":Object{"candidates":[]any{Object{"url":"https://x.fbcdn.net/photo.jpg"}}}}}}}},
 }{
  v,e:=selectStoryReel(raw,"123");if e!=nil{t.Fatal(e)};rows:=SocialContent(v,"a");if len(rows)!=1||rows[0]["id"]!="456"||rows[0]["username"]!="friend"{t.Fatalf("%#v",rows)}
 }
 v,e:=selectStoryReel(Object{"reels":Object{"123":Object{"id":"999","items":[]any{Object{"pk":"456"}}}}},"123");if e!=nil||len(v["items"].([]any))!=0{t.Fatal("wrong reel accepted",v,e)}
}
