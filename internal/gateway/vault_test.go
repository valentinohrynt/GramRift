package gateway
import("testing";"os";"path/filepath";"encoding/json";"bytes";"github.com/valentinohrynt/GramRift/pkg/instagram")
func TestSessionVault(t *testing.T){
 dir:=t.TempDir();s:=instagram.Session{AccountID:"1",Cookies:map[string]string{"sessionid":"synthetic-cookie-value","csrftoken":"test","ds_user_id":"1"}}
 b,_:=json.Marshal(s);if e:=os.WriteFile(filepath.Join(dir,"session.json"),b,0600);e!=nil{t.Fatal(e)}
 old,e:=unseal(dir);if e!=nil||!old.Valid(){t.Fatal("legacy migration read failed")}
 if e=seal(dir,old);e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(dir,"session.json"));!os.IsNotExist(e){t.Fatal("legacy file retained")}
 data,e:=os.ReadFile(filepath.Join(dir,"session.enc"));if e!=nil||bytes.Contains(data,[]byte("synthetic-cookie-value")){t.Fatal("plaintext secret exposed")}
 restored,e:=unseal(dir);if e!=nil||restored.Cookies["sessionid"]!=s.Cookies["sessionid"]{t.Fatal("round trip failed")}
 data[len(data)-1]^=1;if e=os.WriteFile(filepath.Join(dir,"session.enc"),data,0600);e!=nil{t.Fatal(e)}
 if _,e=unseal(dir);e==nil{t.Fatal("tampered session accepted")}
}
