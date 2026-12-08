package instagram

import (
 "encoding/base64"
 "encoding/binary"
 "testing"
)
func TestFrames(t *testing.T){
 raw:=append(EncodeFrame(Frame{Kind:9}),EncodeFrame(Frame{13,42,[]byte("hello")})...)
 fs,e:=DecodeFrames(raw);if e!=nil||len(fs)!=2||fs[1].Stream!=42||string(fs[1].Payload)!="hello"{t.Fatalf("roundtrip: %v %v",fs,e)}
 if _,e=DecodeFrames(raw[:len(raw)-1]);e==nil{t.Fatal("truncated frame accepted")}
}
func TestDeltas(t *testing.T){
 b:=[]byte("{\"data\":{\"slide_delta_processor\":[{\"uq_seq_id\":123,\"__typename\":\"SlideUQPPNewMessage\"}]}}")
 data:=binary.AppendUvarint([]byte{10},uint64(len(b)));data=append(data,b...)
 ds,e:=DecodeDeltas(base64.StdEncoding.EncodeToString(data));if e!=nil||len(ds)!=1||Int(ds[0]["uq_seq_id"])!=123{t.Fatalf("decode: %v %v",ds,e)}
}
func TestSession(t *testing.T){if (Session{}).Valid(){t.Fatal("empty session accepted")};s:=Session{AccountID:"1",Cookies:map[string]string{"sessionid":"test","csrftoken":"test","ds_user_id":"2"}};if s.Valid(){t.Fatal("wrong account accepted")}}
