package instagram

import("errors";"regexp";"strings")
type Registry struct {
 Version string `json:"version"`
 Documents map[string]string `json:"documents"`
}
func(p Profile) Registry()Registry{return Registry{Version:p.Version,Documents:map[string]string{
 "inbox":p.Inbox,"inbox_page":p.InboxPage,"thread":p.Thread,"history":p.History,"text":p.Text,"delta":p.Delta,"media":p.MediaSend,"mark_read":p.MarkRead,"mute":p.Mute,"user_profile":p.UserProfile,"edit":p.Edit,"unsend":p.Unsend,"reaction":p.Reaction,"create_group":p.CreateGroup,"rename_group":p.RenameGroup,"add_member":p.AddMember,"remove_member":p.RemoveMember,"make_admin":p.MakeAdmin,"remove_admin":p.RemoveAdmin,"edit_nickname":p.EditNickname,"nickname_setting":p.NicknameSetting,
}}}
var docPattern=regexp.MustCompile("^[0-9]{10,25}$")
var versionPattern=regexp.MustCompile("^[A-Za-z0-9._-]{1,80}$")
func(r Registry) Profile()(Profile,error){
 p:=DefaultProfile
 if !versionPattern.MatchString(r.Version){return p,errors.New("invalid protocol version")}
 expected:=p.Registry().Documents
 // New operation keys inherit built-in defaults for older saved registries.
 for _,key:=range []string{"inbox","inbox_page","thread","history","text","delta","media","mark_read","mute","user_profile","edit","unsend","reaction","create_group","rename_group","add_member","remove_member"}{if _,ok:=r.Documents[key];!ok{return p,errors.New("missing document key: "+key)}}
 for key,value:=range r.Documents{if _,ok:=expected[key];!ok||!docPattern.MatchString(value){return p,errors.New("invalid document key or ID: "+key)}}
 p.Version=strings.TrimSpace(r.Version);d:=expected;for k,v:=range r.Documents{d[k]=v}
 p.Inbox=d["inbox"];p.InboxPage=d["inbox_page"];p.Thread=d["thread"];p.History=d["history"];p.Text=d["text"];p.Delta=d["delta"];p.MediaSend=d["media"];p.MarkRead=d["mark_read"];p.Mute=d["mute"];p.UserProfile=d["user_profile"];p.Edit=d["edit"];p.Unsend=d["unsend"];p.Reaction=d["reaction"];p.CreateGroup=d["create_group"];p.RenameGroup=d["rename_group"];p.AddMember=d["add_member"];p.RemoveMember=d["remove_member"];p.MakeAdmin=d["make_admin"];p.RemoveAdmin=d["remove_admin"];p.EditNickname=d["edit_nickname"];p.NicknameSetting=d["nickname_setting"]
 return p,nil
}
