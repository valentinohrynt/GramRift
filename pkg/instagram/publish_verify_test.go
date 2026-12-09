package instagram
import "testing"

func TestPublishedReadbackIdentity(t *testing.T){
 raw:=Object{"items":[]any{Object{"pk":"123","media_type":1,"user":Object{"pk":"456","username":"fixture"}}}}
 ok:=publishedReadback(raw,"story","123","456")
 if ok["status"]!="verified"||ok["verification_required"]!=false||ok["permalink"]!=Origin+"/stories/fixture/123/"{t.Fatal(ok)}
 for _,v:=range []Object{publishedReadback(raw,"story","124","456"),publishedReadback(raw,"story","123","999"),publishedReadback(raw,"reel","123","456")}{if v["status"]=="verified"||v["verification_required"]!=true{t.Fatal("unmatched media verified",v)}}
}
func TestStoryVideoPoster(t *testing.T){
 raw:=Object{"items":[]any{Object{"pk":"123","media_type":2,"user":Object{"pk":"456","username":"fixture"},"video_versions":[]any{},"image_versions2":Object{"candidates":[]any{Object{"url":"https://scontent.cdninstagram.com/v/poster.jpg"}}}}}}
 out:=SocialContent(raw,"456");if len(out)!=1||out[0]["preview_url"]!="https://scontent.cdninstagram.com/v/poster.jpg"{t.Fatal(out)}
}

func TestPendingPublicationPreservesAcknowledgement(t *testing.T){
 v:=pendingPublication("feed","123","456","POST_UNAVAILABLE_OR_ID_MISMATCH")
 if v["status"]!="acknowledged"||v["verification_required"]!=true||v["media_id"]!="123"||v["verification_reason"]!="POST_UNAVAILABLE_OR_ID_MISMATCH"{t.Fatal(v)}
}

func TestPublicationPreservesObservedCode(t *testing.T){
 code:="Dabcdefghijklmnopqrstuvwxyz0123456789"
 out,e:=decodePhotoPublish(Object{"status":"ok","media":Object{"pk":"123","code":code,"user":Object{"pk":"456"}}},"456")
 if e!=nil||out["media_code"]!=code{t.Fatal(out,e)}
 raw:=Object{"items":[]any{Object{"pk":"123","code":code,"media_type":1,"user":Object{"pk":"456"}}}}
 got:=publishedReadback(raw,"feed","123","456")
 if got["status"]!="verified"||got["permalink"]!=Origin+"/p/"+code+"/"{t.Fatal(got)}
}

func TestPublishedReadbackRejectsConflictingCompositeOwner(t *testing.T){
 raw:=Object{"items":[]any{Object{"id":"123_999","media_type":1,"user":Object{"pk":"456"}}}}
 if publishedReadback(raw,"feed","123","456")["status"]=="verified"{t.Fatal("conflicting owner accepted")}
}

func TestOwnedProfileMediaPresenceIsNotPublicationReceipt(t *testing.T){
 raw:=Object{"items":[]any{Object{"pk":"123","media_type":8,"user":Object{"pk":"456"},"code":"B"}}}
 for _,tc:=range []struct{account,id,want string}{{"456","123","visible"},{"456","124","not_observed"},{"999","123","not_observed"}}{
  v:=ownedProfileMediaPresence(raw,tc.account,tc.id)
  if v["status"]!=tc.want||v["request_id"]!=nil||v["verification_required"]!=nil{t.Fatal(v)}
 }
}
