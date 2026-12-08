package main
import("testing";"strings";"encoding/json")
func TestSettingsPersistence(t *testing.T){
 dir:=t.TempDir()
 initial:=Settings{Host:"127.0.0.1",Port:18743,Auth:"admin:admin",UIEnabled:true,AutoReconnect:true}
 m,e:=OpenSettings(dir,initial);if e!=nil{t.Fatal(e)}
 in:=SettingsInput{Host:"127.0.0.1",Port:18743,UIEnabled:true,AutoReconnect:true,Auth:"",WebhookURL:"http://127.0.0.1:8000/webhook",WebhookEvents:[]string{"message"},WebhookSecret:strings.Repeat("x",32)}
 saved,e:=m.Update(in,initial.Address());if e!=nil{t.Fatal(e)}
 if saved.Auth!="admin:admin"{t.Fatal("blank auth should preserve existing")}
 m2,e:=OpenSettings(dir,initial);if e!=nil{t.Fatal(e)}
 if m2.Get().WebhookURL!=in.WebhookURL{t.Fatal("settings not persisted")}
 b,_:=json.Marshal(m2.Get().Public(initial.Address(),true));if strings.Contains(string(b),saved.WebhookSecret)||strings.Contains(string(b),"admin:admin"){t.Fatal("secret leaked in public settings")}
 in.Host="0.0.0.0";if _,e=m2.Update(in,initial.Address());e==nil{t.Fatal("public bind allowed")}
 if m2.Get().Host!="127.0.0.1"{t.Fatal("invalid setting applied")}
 in.Host="127.0.0.1";in.WebhookSecret="";in.WebhookURL="";if _,e=m2.Update(in,initial.Address());e!=nil{t.Fatal(e)}
 if m2.Get().WebhookSecret!=saved.WebhookSecret{t.Fatal("blank secret must preserve existing")}
}
