package instagram
import("testing";"errors";"strings")
func TestSocialPostIdentity(t *testing.T){
 code,e:=socialShortcode("2110901750722920960");if e!=nil||code!="B1LbfVPlwIA"{t.Fatal(code,e)}
 pk,e:=shortcodeNumber(code);if e!=nil||pk!="2110901750722920960"{t.Fatal(pk,e)}
 fixture:=Object{"data":Object{"xdt_api__v1__media__shortcode__web_info":Object{"items":[]any{Object{"pk":pk,"code":code,"media_type":"2","user":Object{"pk":"123","username":"owner"},"video_versions":[]any{Object{"url":"https://video.fbcdn.net/sample.mp4"}}}}}}}
 data,e:=decodePostWeb(fixture,pk+"_123",code);if e!=nil{t.Fatal(e)}
 rows:=SocialContent(data,"a");if len(rows)!=1||rows[0]["type"]!="video"||len(rows[0]["attachments"].([]map[string]any))!=1{t.Fatalf("%#v",rows)}
 if _,e=decodePostWeb(fixture,pk+"_999",code);e==nil{t.Fatal("wrong owner accepted")}
 if _,e=decodePostWeb(fixture,"123",code);e==nil{t.Fatal("wrong media accepted")}
 if _,e=decodePostWeb(Object{"data":Object{}},pk,code);!errors.Is(e,ErrDrift){t.Fatal("missing schema not detected")}
}
func TestSocialGraphQLErrorCategories(t *testing.T){
 e:=classifySocialGraphQLError(Object{"errors":[]any{Object{"message":"missing_required_variable_value PRIVATE_SENTINEL"}}})
 if SocialErrorCategory(e)!="GRAPHQL_REQUIRED_VARIABLE_CHANGED"||strings.Contains(e.Error(),"PRIVATE_SENTINEL")||!errors.Is(e,ErrDrift){t.Fatal(e)}
}
