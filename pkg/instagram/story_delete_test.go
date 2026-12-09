package instagram

import "testing"

func TestOwnedStoryDeletionID(t *testing.T){
 raw:=Object{"items":[]any{Object{"id":"123_456","pk":"123","user":Object{"pk":"456"}}}}
 got,e:=ownedStoryDeletionID(raw,"456","123");if e!=nil||got!="123_456"{t.Fatal(got,e)}
 if _,e=ownedStoryDeletionID(raw,"456","123_999");e==nil{t.Fatal("wrong requested owner")}
 if _,e=ownedStoryDeletionID(raw,"999","123");e==nil{t.Fatal("wrong upstream owner")}
 if _,e=ownedStoryDeletionID(raw,"456","124");e==nil{t.Fatal("wrong media")}
 if adaptiveAllowed(storyDeleteProfile.Name,storyDeleteProfile.Path){t.Fatal("write must not be adaptive")}
}
