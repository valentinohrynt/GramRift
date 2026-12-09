package instagram
import "testing"
func TestSocialUsernameInput(t *testing.T){for _,v:=range []string{"@example.user","https://www.instagram.com/example.user/","example.user"}{if s,e:=SocialUsername(v);e!=nil||s!="example.user"{t.Fatal(v,s,e)}};for _,v:=range []string{"","https://evil.test/example.user","https://instagram.com/reel/abc/","../foo"}{if _,e:=SocialUsername(v);e==nil{t.Fatal("invalid username accepted",v)}}}
