package instagram

import("errors";"regexp";"strings")
type Registry struct {
 Version string `json:"version"`
 Documents map[string]string `json:"documents"`
}
func(p Profile) Registry()Registry{return Registry{Version:p.Version,Documents:map[string]string{
 "inbox":p.Inbox,"inbox_page":p.InboxPage,"thread":p.Thread,"history":p.History,"text":p.Text,"delta":p.Delta,"media":p.MediaSend,"mark_read":p.MarkRead,"mute":p.Mute,"user_profile":p.UserProfile,"edit":p.Edit,"unsend":p.Unsend,"reaction":p.Reaction,"create_group":p.CreateGroup,"rename_group":p.RenameGroup,"add_member":p.AddMember,"remove_member":p.RemoveMember,
}}}
var docPattern=regexp.MustCompile("^[0-9]{10,25}$")
var versionPattern=regexp.MustCompile("^[A-Za-z0-9._-]{1,80}$")
func(r Registry) Profile()(Profile,error){
 p:=DefaultProfile
 if !versionPattern.MatchString(r.Version){return p,errors.New("invalid protocol version")}
 expected:=p.Registry().Documents
 if len(r.Documents)!=len(expected){return p,errors.New("registry must contain every supported document key")}
 for key,value:=range r.Documents{if _,ok:=expected[key];!ok||!docPattern.MatchString(value){return p,errors.New("invalid document key or ID: "+key)}}
 p.Version=strings.TrimSpace(r.Version);d:=r.Documents
 p.Inbox=d["inbox"];p.InboxPage=d["inbox_page"];p.Thread=d["thread"];p.History=d["history"];p.Text=d["text"];p.Delta=d["delta"];p.MediaSend=d["media"];p.MarkRead=d["mark_read"];p.Mute=d["mute"];p.UserProfile=d["user_profile"];p.Edit=d["edit"];p.Unsend=d["unsend"];p.Reaction=d["reaction"];p.CreateGroup=d["create_group"];p.RenameGroup=d["rename_group"];p.AddMember=d["add_member"];p.RemoveMember=d["remove_member"]
 return p,nil
}
