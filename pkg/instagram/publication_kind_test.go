package instagram

import "testing"

func TestPublicationVerificationRejectsWrongMediaKind(t *testing.T){
 raw:=Object{"items":[]any{Object{"pk":"123","code":"B","media_type":8,"user":Object{"pk":"456"}}}}
 if publishedReadback(raw,"carousel","123","456")["status"]!="verified"{t.Fatal("carousel not verified")}
 if publishedReadback(raw,"feed","123","456")["status"]=="verified"{t.Fatal("wrong publication kind verified")}
 if ownedProfileMediaPresence(raw,"456","123")["status"]!="visible"{t.Fatal("presence confused with publication kind")}
}
