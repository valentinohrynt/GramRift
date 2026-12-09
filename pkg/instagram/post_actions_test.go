package instagram
import "testing"
func TestPostActionReadback(t *testing.T){
 raw:=Object{"items":[]any{Object{"pk":"123","has_liked":true,"has_viewer_saved":true}}}
 if postActionResult(raw,"123","like")["status"]!="verified"||postActionResult(raw,"123","unlike")["status"]!="not_confirmed"||postActionResult(raw,"123","save")["status"]!="verified"{t.Fatal("state mismatch")}
 if postActionResult(raw,"456","like")["status"]!="unverified"{t.Fatal("wrong post confirmed")}
 if postActionResult(Object{"items":[]any{Object{"pk":"123","has_viewer_saved":true,"has_saved":false}}},"123","save")["status"]!="unverified"{t.Fatal("conflicting state confirmed")}
 if !isSocialQuery(postSaveProfile.Name)||!isSocialQuery(postCommentProfile.Name){t.Fatal("social errors not isolated")}
}
