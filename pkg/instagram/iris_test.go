package instagram
import("testing";"encoding/json")
func TestMQTTPackets(t *testing.T){
 b:=mqttPublish("/test",[]byte("data"),123);p,e:=mqttDecode(append(b,0xd0,0));if e!=nil||len(p)!=2{t.Fatalf("decode %v %v",p,e)}
 topic,body,id,e:=mqttReadPublish(p[0]);if e!=nil||topic!="/test"||string(body)!="data"||id!=123{t.Fatalf("publish %s %s %d %v",topic,body,id,e)}
 for _,raw:=range [][]byte{{0x30,0xff,0xff,0xff,0xff,1},{0x30,3,1},{0x30}}{if _,e=mqttDecode(raw);e==nil{t.Fatal("malformed MQTT accepted")}}
}
func TestIrisPatchPrecision(t *testing.T){
 raw:=[]byte("[{\"event\":\"patch\",\"seq_id\":123,\"data\":[{\"op\":\"add\",\"path\":\"/direct_v2/threads/1/items/2\",\"value\":{\"user_id\":9007199254740993}}]}]")
 p,e:=parseIrisPatches(raw);if e!=nil||len(p)!=1||p[0].Seq!=123{t.Fatalf("patch %v %v",p,e)}
 if Obj(p[0].Operations[0]["value"])["user_id"].(json.Number).String()!="9007199254740993"{t.Fatal("ID precision lost")}
}
