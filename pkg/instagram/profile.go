// Package instagram implements GramRift's experimental Instagram web DM transport.
package instagram

import (
 "errors"
 "fmt"
 "strconv"
 "encoding/json"
 "crypto/rand"
 "encoding/hex"
)

var (
 ErrAuth = errors.New("Instagram authentication required")
 ErrRate = errors.New("Instagram rate limited this account")
 ErrDrift = errors.New("Instagram protocol incompatible")
 ErrRejected = errors.New("Instagram stream rejected")
)

const Origin = "https://www.instagram.com"
const InboxURL = Origin+"/direct/inbox/"
const StreamURL = "wss://gateway.instagram.com/ws/lightspeed"

// Profile is versioned separately from the gateway's public API. Document
// identifiers are observed protocol values, not a promise of compatibility.
type Profile struct {
 Version, AppID, Inbox, InboxPage, Thread, History, Text, Delta, MediaSend, MarkRead, Mute, UserProfile, Edit, Unsend, Reaction, CreateGroup, RenameGroup, AddMember, RemoveMember, MakeAdmin, RemoveAdmin, EditNickname, NicknameSetting string
 Database int
}
var DefaultProfile = Profile{
 Version:"web-slide-2026-10-10", AppID:"936619743392459",
 Inbox:"27909866362025854", InboxPage:"28774058922187457",
 Thread:"29432273173041378", History:"29380270148264352",
 Text:"26911679871773184", Delta:"28859056920377149", Database:223, MediaSend:"25766288509716264", MarkRead:"27399783383056109", Mute:"26360506043651125", UserProfile:"28036671149327607", Edit:"32480262318254796", Unsend:"26948700068153789", Reaction:"24374451552236906", CreateGroup:"27529949946640544", RenameGroup:"26508340268868683", AddMember:"28505413572388771", RemoveMember:"27974649738797533", MakeAdmin:"35563011113312213", RemoveAdmin:"26688907887428172", EditNickname:"26698632706416151", NicknameSetting:"26600555296271156",
}

type Object = map[string]any
func Obj(v any) Object { m,_:=v.(map[string]any);return m }
func Str(v any) string {
 switch x:=v.(type) {case string:return x;case json.Number:return x.String();case float64:return strconv.FormatFloat(x,'f',-1,64);case int64:return strconv.FormatInt(x,10);case int:return strconv.Itoa(x);default:return ""}
}
func Int(v any) int64 { n,_:=strconv.ParseInt(Str(v),10,64);return n }
func JSON(v any) string { b,_:=json.Marshal(v);return string(b) }
func Decode(b []byte) (Object,error) {
 var m Object
 err:=decode(b,&m)
 if err!=nil || m==nil {return nil,fmt.Errorf("%w: invalid object",ErrDrift)}
 return m,nil
}
func ID() string { var b [16]byte; if _,err:=rand.Read(b[:]);err!=nil{panic(err)}; b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128;s:=hex.EncodeToString(b[:]);return s[:8]+"-"+s[8:12]+"-"+s[12:16]+"-"+s[16:20]+"-"+s[20:] }
