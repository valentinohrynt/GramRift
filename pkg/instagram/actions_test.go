package instagram
import("context";"testing")
func TestActionInputValidation(t *testing.T){
 c:=&Client{}
 for _,a:=range []MessageAction{{Action:"edit",ChatID:"1",MessageID:"mid.test",Text:" "},{Action:"unsend",ChatID:"../1",MessageID:"mid.test"},{Action:"reaction",ChatID:"1",MessageID:"item123"},{Action:"unknown",ChatID:"1",MessageID:"mid.test"}}{if _,e:=c.MessageAction(context.Background(),a);e==nil{t.Fatal("invalid action accepted")}}
 for _,a:=range []GroupAction{{Action:"create",RecipientIDs:[]string{"1","1"}},{Action:"rename",ThreadID:"1",Title:" "},{Action:"add",ThreadID:"1",UserID:"bad"}}{if _,e:=c.GroupAction(context.Background(),a);e==nil{t.Fatal("invalid group action accepted")}}
}
