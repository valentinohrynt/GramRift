package instagram

import(
 "context"
 "errors"
 "fmt"
 "regexp"
 "strconv"
 "strings"
 "time"
)
var numericThread=regexp.MustCompile("^[0-9]{1,80}$")
func ValidThreadID(s string)bool{return numericThread.MatchString(s)}
func validMessageID(s string)bool{return strings.HasPrefix(s,"mid.")&&len(s)<=512&&!strings.ContainsAny(s,"\r\n\x00")}
func validText(s string)bool{return strings.TrimSpace(s)!=""&&len(s)<=10000}
type MessageAction struct {
 Action string `json:"action"`
 ChatID string `json:"chat_id"`
 MessageID string `json:"message_id"`
 Text string `json:"text"`
 Emoji string `json:"emoji"`
}
func(c *Client) MessageAction(ctx context.Context,a MessageAction)(Object,error){
 if !ValidThreadID(a.ChatID)||!validMessageID(a.MessageID){return nil,errors.New("valid thread and GraphQL message ID required")}
 var doc,name string;var v Object
 switch a.Action{
 case "edit":
  if !validText(a.Text){return nil,errors.New("valid replacement text required")}
  doc,name=c.p.Edit,"IGDirectEditMessageMutation"
  v=Object{"body":a.Text,"offline_threading_id":strconv.FormatInt(time.Now().UnixNano()>>1,10),"target_item_id":"","target_message_id":a.MessageID,"thread_id":a.ChatID}
 case "unsend":
  doc,name=c.p.Unsend,"IGDMessageUnsendDialogOffMsysMutation"
  v=Object{"message_id":a.MessageID,"send_data":Object{"thread_id":a.ChatID}}
 case "reaction":
  if len(a.Emoji)>64{return nil,errors.New("reaction too long")}
  state:="created";if a.Emoji==""{state="deleted"}
  doc,name=c.p.Reaction,"IGDirectReactionSendMutation"
  v=Object{"input":Object{"emoji":a.Emoji,"item_id":"","message_id":a.MessageID,"reaction_status":state,"thread_id":a.ChatID}}
 default:return nil,errors.New("unsupported action")
 }
 raw,e:=c.queryReferer(ctx,doc,name,v,Origin+"/direct/t/"+a.ChatID+"/");if e!=nil{return nil,e}
 // A non-null GraphQL payload is not proof that the requested change was applied.
 data:=Obj(raw["data"]);if len(data)==0{return nil,ErrDrift}
 for _,value:=range data{if value!=nil{return Object{"status":"response_received","verification_required":true},nil}}
 return nil,fmt.Errorf("%w: mutation response empty",ErrDrift)
}
func(c *Client) ForwardText(ctx context.Context,source,destination,text string,own bool)(Object,error){
 if !ValidThreadID(source)||!ValidThreadID(destination)||!validText(text){return nil,errors.New("valid source, destination and text required")}
 return c.sendText(ctx,destination,nil,text,"",source,own)
}
type GroupAction struct {
 Action string `json:"action"`
 ThreadID string `json:"thread_id"`
 Title string `json:"title"`
 RecipientIDs []string `json:"recipient_ids"`
 UserID string `json:"user_id"`
 LongID string `json:"long_id"`
 Permission string `json:"permission"`
}
func(c *Client) GroupAction(ctx context.Context,a GroupAction)(Object,error){
 var doc,name,referer string;var v Object
 referer=InboxURL
 if a.Action!="create"{if !ValidThreadID(a.ThreadID){return nil,errors.New("valid thread key required")};referer=Origin+"/direct/t/"+a.ThreadID+"/"}
 switch a.Action{
 case "create":
  if len(a.RecipientIDs)<2||len(a.RecipientIDs)>15{return nil,errors.New("select two to fifteen known messaging participants")}
  seen:=map[string]bool{};for _,id:=range a.RecipientIDs{if !ValidThreadID(id)||seen[id]{return nil,errors.New("invalid or repeated recipient")};seen[id]=true}
  doc,name=c.p.CreateGroup,"useCreateOpenGroupThreadOffMsysMutation"
  v=Object{"recipient_eimu_fbids":a.RecipientIDs,"offline_threading_id":strconv.FormatInt(time.Now().UnixNano()>>1,10),"entry_point":nil}
 case "rename":
  if strings.TrimSpace(a.Title)==""||len(a.Title)>100{return nil,errors.New("invalid group name")}
  doc,name=c.p.RenameGroup,"IGDEditThreadNameDialogOffMsysMutation";v=Object{"thread_fbid":a.ThreadID,"new_title":a.Title}
 case "add":
  if !ValidThreadID(a.UserID){return nil,errors.New("valid participant ID required")}
  doc,name=c.p.AddMember,"IGDAddParticipantSubmitBarMutation";v=flags();v["thread_fbid"]=a.ThreadID;v["user_igids"]=[]string{a.UserID}
 case "promote","demote":
  if !ValidThreadID(a.UserID)||!ValidThreadID(a.LongID){return nil,errors.New("known messaging participant and long thread ID required")}
  raw,e:=c.webDirect(ctx,"GET","/api/v1/direct_v2/threads/"+a.LongID+"/?limit=1",nil);if e!=nil{return nil,e}
  thread:=Obj(raw["thread"]);admins,_:=thread["admin_user_ids"].([]any);me:=c.Session().AccountID;allowed:=false
  for _,id:=range admins{if Str(id)==me{allowed=true}}
  if !allowed{return nil,errors.New("group admin permission not confirmed")}
  short:=Str(thread["thread_v2_id"]);if short==""||short!=a.ThreadID{return nil,errors.New("group ID mismatch")}
  users,_:=thread["users"].([]any);found:=false;for _,u:=range users{if Str(Obj(u)["interop_messaging_user_fbid"])==a.UserID{found=true}};if !found{return nil,errors.New("group participant not confirmed")}
  doc,name=c.p.MakeAdmin,"IGDAddAdminDialogItemOffMsysMutation";if a.Action=="demote"{doc,name=c.p.RemoveAdmin,"IGDRemoveAdminDialogItemOffMsysMutation"};v=Object{"thread_fbid":a.ThreadID,"user_igids":[]string{a.UserID}}
 case "nickname":
  if !ValidThreadID(a.LongID)||!ValidThreadID(a.UserID)||len(a.Title)>100{return nil,errors.New("invalid nickname input")};doc,name=c.p.EditNickname,"useIGDEditNicknameMutation";v=Object{"metadata":Object{"ig_thread_igid":a.LongID},"data":Object{"nickname":a.Title,"user_igid":a.UserID}}
 case "nickname-permission":
  if !ValidThreadID(a.LongID)||(a.Permission!="EVERYONE"&&a.Permission!="FOLLOWING"&&a.Permission!="ONLY_YOU"){return nil,errors.New("invalid nickname permission")};doc,name=c.p.NicknameSetting,"IGDNicknameSettingsPageMutation";v=Object{"metadata":Object{"ig_thread_igid":a.LongID},"data":Object{"nickname_setting":a.Permission}}
 case "remove":
  if !ValidThreadID(a.UserID){return nil,errors.New("valid participant ID required")}
  doc,name=c.p.RemoveMember,"IGDRemoveFromGroupDialogItemOffMsysMutation";v=Object{"thread_fbid":a.ThreadID,"user_igid":a.UserID}
 default:return nil,errors.New("unsupported group action")
 }
 raw,e:=c.queryReferer(ctx,doc,name,v,referer);if e!=nil{return nil,e}
 data:=Obj(raw["data"]);if a.Action=="create"{id:=Str(Obj(data["xig_ig_direct_create_thread"])["id"]);if id==""{return nil,fmt.Errorf("%w: group creation unconfirmed",ErrDrift)};return Object{"thread_id":id,"status":"created"},nil}
 for _,value:=range data{if value!=nil{return Object{"status":"response_received","verification_required":true},nil}}
 return nil,ErrDrift
}
