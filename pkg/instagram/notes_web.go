package instagram

import (
 "context"
 "fmt"
 "strings"
 "unicode"
)

// Observed web Relay operations from kota-zo/Mosaik (ig.rs, engine_ig.rs).
var noteTrayProfile=socialReadProfile{"29231580869776032","IGDInboxTrayQuery","/api/graphql"}
var noteCreateProfile=socialReadProfile{"28592645767037889","usePolarisCreateInboxTrayItemSubmitMutation","/api/graphql"}
var noteDeleteProfile=socialReadProfile{"28419182984337833","usePolarisDeleteInboxTrayItemSubmitMutation","/api/graphql"}
var noteActorProfile=socialReadProfile{"40158838120366999","PolarisProfilePageContentQuery","/api/graphql"}

func decodeNotes(raw Object,account string)(Object,error){
 rows,ok:=Obj(Obj(raw["data"])["response"])["inbox_tray_items"].([]any);if !ok{return nil,fmt.Errorf("%w: notes tray missing",ErrDrift)}
 items:=[]Object{};seen:=map[string]bool{}
 for _,v:=range rows{
  n:=Obj(v);if Str(n["inbox_tray_item_type"])!="note"{continue}
  note:=Obj(n["note_dict"]);id:=Str(n["inbox_tray_item_id"]);author:=Str(note["author_id"])
  if !ValidThreadID(id)||!ValidThreadID(author)||seen[id]{continue};seen[id]=true
  item:=Object{"id":id,"user_id":author,"text":Str(note["text"]),"created_at":Int(note["created_at"]),"mine":author==account}
  people,_:=Obj(n["pog_info"])["pog_users"].([]any)
  for _,p:=range people{u:=Obj(p);if Str(u["id"])!=author{continue};item["username"]=Str(u["username"]);if url:=Str(u["profile_pic_url"]);CDNURL(url){item["avatar"]=url};break}
  items=append(items,item);if len(items)>=200{break}
 }
 return Object{"items":items},nil
}
func(c *Client) Notes(ctx context.Context)(Object,error){
 account:=c.Session().AccountID;raw,e:=c.socialQuery(ctx,noteTrayProfile,Object{},InboxURL);if e!=nil{return nil,e}
 out,e:=decodeNotes(raw,account);c.observeReadDecode(noteTrayProfile.Name,noteTrayProfile.Path,e);return out,e
}
func(c *Client) ownNoteActor(ctx context.Context,account string)(string,error){
 raw,e:=c.socialQuery(ctx,noteActorProfile,Object{"enable_integrity_filters":true,"id":account,"__relay_internal__pv__PolarisCannesGuardianExperienceEnabledrelayprovider":true,"__relay_internal__pv__PolarisCASB976ProfileEnabledrelayprovider":false,"__relay_internal__pv__PolarisProfileInformTreatmentBannerEnabledrelayprovider":false,"__relay_internal__pv__PolarisWebSchoolsEnabledrelayprovider":false,"__relay_internal__pv__PolarisProfileRingsGradientEnabledrelayprovider":true,"__relay_internal__pv__PolarisRepostsConsumptionEnabledrelayprovider":false,"__relay_internal__pv__PolarisShortDramaEnabledrelayprovider":true},InboxURL)
 if e!=nil{return "",e}
 u:=Obj(Obj(raw["data"])["user"]);actor:=Str(u["fbid_v2"])
 if !ValidThreadID(actor)||messageString(u["id"],u["pk"])!=account||!storyOwnerMatches(u,account){return "",fmt.Errorf("%w: own note actor not confirmed",ErrDrift)}
 return actor,nil
}
func validNoteText(s string)bool{
 if strings.TrimSpace(s)!=s||len([]rune(s))<1||len([]rune(s))>60{return false}
 for _,r:=range s{if unicode.IsControl(r){return false}};return true
}
func noteCreateVariables(actor,text string,audience int)Object{
 return Object{"input":Object{"actor_id":actor,"client_mutation_id":"1","additional_params":Object{"note_create_params":Object{"note_create_info":nil,"note_style":0,"text":text}},"audience":audience,"inbox_tray_item_type":"note"}}
}
func(c *Client) CreateNote(ctx context.Context,text string,audience int)(Object,error){
 if !validNoteText(text)||(audience!=0&&audience!=1){return nil,fmt.Errorf("note must contain 1–60 characters; audience must be 0 or 1")}
 account:=c.Session().AccountID
 before,e:=c.Notes(ctx);if e!=nil{return nil,e}
 previous:=map[string]bool{}
 for _,v:=range before["items"].([]Object){if v["mine"]==true{previous[Str(v["id"])]=true;if v["text"]==text{return nil,&socialProtocolError{"SAME_NOTE_ALREADY_OBSERVED"}}}}
 actor,e:=c.ownNoteActor(ctx,account);if e!=nil{return nil,e}
 _,e=c.socialQuery(ctx,noteCreateProfile,noteCreateVariables(actor,text,audience),InboxURL)
 if e!=nil{return nil,mediaFailure("note","note creation not confirmed; inspect Instagram before retry",true,e)}
 after,e:=c.Notes(ctx);if e==nil{for _,v:=range after["items"].([]Object){if v["mine"]==true&&v["text"]==text&&!previous[Str(v["id"])]{return Object{"status":"verified","note":v},nil}}}
 return nil,mediaFailure("note","created note not confirmed in tray; inspect Instagram",true,ErrDrift)
}
func(c *Client) DeleteNote(ctx context.Context,id string)(Object,error){
 if !ValidThreadID(id){return nil,fmt.Errorf("note ID required")}
 before,e:=c.Notes(ctx);if e!=nil{return nil,e}
 found:=false;for _,v:=range before["items"].([]Object){if v["id"]==id&&v["mine"]==true{found=true;break}}
 if !found{return nil,&socialProtocolError{"OWN_NOTE_NOT_OBSERVED"}}
 _,e=c.socialQuery(ctx,noteDeleteProfile,Object{"inbox_tray_item_id":id},InboxURL);if e!=nil{return nil,mediaFailure("note","note deletion not confirmed; inspect Instagram",true,e)}
 after,e:=c.Notes(ctx);if e!=nil{return nil,mediaFailure("note","note deletion readback unavailable",true,e)}
 for _,v:=range after["items"].([]Object){if v["id"]==id{return nil,mediaFailure("note","note still appears in tray",true,ErrDrift)}}
 return Object{"status":"verified","id":id},nil
}
