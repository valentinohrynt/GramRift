package instagram
import "testing"
func TestSocialNormalize(t *testing.T){
 id,e:=SocialMediaID("https://www.instagram.com/reel/B/");if e!=nil||id!="1"{t.Fatal(id,e)}
 if _,e=SocialMediaID("https://evil.test/p/B/");e==nil{t.Fatal("foreign link accepted")}
 rows:=SocialContent(Object{"items":[]any{Object{"pk":"123","media_type":"2","video_versions":[]any{Object{"url":"https://scontent.fbcdn.net/test.mp4"}}}}},"a")
 if len(rows)!=1||rows[0]["type"]!="video"||len(rows[0]["attachments"].([]map[string]any))!=1{t.Fatalf("%#v",rows)}
}
