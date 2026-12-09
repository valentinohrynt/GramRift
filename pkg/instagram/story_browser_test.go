package instagram

import (
 "strings"
 "testing"
)

func TestStoryBrowserInspectionSummary(t *testing.T){
 d:=storyBrowserInspection{Route:"exact_story",Fields:3,Visible:1,ReplyLike:1,Media:2}
 if got:=d.summary();got!="route=exact_story fields=3 visible=1 reply=1 comment=0 dialogs=0 media=2 login=false"{t.Fatal(got)}
 d.Route="https://example.com/private"
 if got:=d.summary();!strings.Contains(got,"route=unknown")||strings.Contains(got,"example.com"){t.Fatal("unexpected route disclosure")}
}
