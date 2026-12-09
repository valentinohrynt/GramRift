package instagram
import "testing"
func TestStoryWebRoute(t *testing.T){
 for _,raw:=range []Object{
 {"reels":Object{"123":Object{"id":"123","user":Object{"pk":"123","username":"friend"},"items":[]any{Object{"pk":"456","media_type":"1","image_versions2":Object{"candidates":[]any{Object{"url":"https://x.fbcdn.net/photo.jpg"}}}}}},"999":Object{"id":"999","items":[]any{Object{"pk":"111"}}}}},
 {"reels_media":[]any{Object{"id":"123","user":Object{"pk":"123","username":"friend"},"items":[]any{Object{"pk":"456","media_type":"1","image_versions2":Object{"candidates":[]any{Object{"url":"https://x.fbcdn.net/photo.jpg"}}}}}}}},
 }{
  v,e:=selectStoryReel(raw,"123");if e!=nil{t.Fatal(e)};rows:=SocialContent(v,"a");if len(rows)!=1||rows[0]["id"]!="456"||rows[0]["username"]!="friend"{t.Fatalf("%#v",rows)}
 }
 v,e:=selectStoryReel(Object{"reels":Object{"123":Object{"id":"999","items":[]any{Object{"pk":"456"}}}}},"123");if e==nil{t.Fatal("wrong reel accepted",v,e)}
}

func TestStoryGraphQLResponse(t *testing.T){
 raw:=Object{"data":Object{"xdt_api__v1__feed__reels_media":Object{"reels_media":[]any{Object{"id":"123","user":Object{"pk":"123","username":"friend"},"items":[]any{Object{"pk":"456","media_type":"1","image_versions2":Object{"candidates":[]any{Object{"url":"https://x.fbcdn.net/photo.jpg"}}}}}}}}}}
 v,e:=decodeStoryWeb(raw,"123");if e!=nil{t.Fatal(e)};rows:=SocialContent(v,"a");if len(rows)!=1||rows[0]["username"]!="friend"{t.Fatal(rows)}
 if _,e=decodeStoryWeb(Object{"data":Object{}},"123");e==nil{t.Fatal("missing GraphQL response accepted")}
}

func TestStoryPartialUserIdentity(t *testing.T){
 raw:=Object{"reels_media":[]any{Object{"id":"123","user":Object{"pk":"123","username":"friend"},"items":[]any{
 Object{"pk":"456","user":Object{"pk":"123"},"media_type":"2"},
 Object{"pk":"457","user":Object{"id":"123","pk":"999"},"media_type":"2"},
 Object{"pk":"458","id":"458_999","user":Object{"pk":"999"},"media_type":"2"},
 Object{"pk":"459","user":Object{},"media_type":"1"},
 }}}}
 v,e:=selectStoryReel(raw,"123");if e!=nil{t.Fatal(e)};rows:=SocialContent(v,"a");if len(rows)!=2{t.Fatal(rows)}
 for _,row:=range rows{if row["username"]!="friend"||row["user_id"]!="123"||Str(row["story_action_id"])==""{t.Fatal(row)}}
}
func TestStoryWithoutUsernamePreservesNumericOwner(t *testing.T){
 raw:=Object{"reels_media":[]any{Object{"id":"123","items":[]any{Object{"pk":"456","media_type":"2","user":Object{"pk":"123"}}}}}}
 v,e:=selectStoryReel(raw,"123");if e!=nil{t.Fatal(e)};rows:=SocialContent(v,"a");if len(rows)!=1||rows[0]["story_action_id"]!="456_123"{t.Fatal(rows)}
}
