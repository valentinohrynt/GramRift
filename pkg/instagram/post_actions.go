package instagram
import("context";"errors";"strings")
var postUnlikeProfile=socialReadProfile{"27345296031770102","usePolarisLikeMediaXIGUnlikeMutation","/api/graphql"}
var postSaveProfile=socialReadProfile{"27365486596441074","usePolarisSaveMediaSaveMutation","/api/graphql"}
var postUnsaveProfile=socialReadProfile{"27371251859134880","usePolarisSaveMediaUnsaveMutation","/api/graphql"}
var postCommentProfile=socialReadProfile{"27261905640092552","PolarisPostCommentInputRevampedMutation","/api/graphql"}
func postActionState(m Object,action string)(bool,bool){
 if action=="like"||action=="unlike"{v,ok:=m["has_liked"].(bool);return v,ok}
 a,aok:=m["has_viewer_saved"].(bool);b,bok:=m["has_saved"].(bool);if aok&&bok&&a!=b{return false,false};if aok{return a,true};return b,bok
}
func postActionItem(raw Object,id string)Object{
 rows,_:=raw["items"].([]any);pk:=strings.Split(id,"_")[0];for _,x:=range rows{m:=Obj(x);if strings.Split(messageString(m["pk"],m["id"]),"_")[0]==pk&&!mediaRestricted(m){return m}};return nil
}
func postActionResult(raw Object,id,action string)Object{
 want:=action=="like"||action=="save";m:=postActionItem(raw,id);value,ok:=postActionState(m,action)
 if !ok{return Object{"status":"unverified","verification_required":true}}
 status:="not_confirmed";if value==want{status="verified"};key:="has_liked";if action=="save"||action=="unsave"{key="has_saved"}
 return Object{"status":status,key:value,"verification_required":status!="verified"}
}
func(c *Client) postActionWeb(ctx context.Context,a SocialAction)(Object,error){
 if a.Action=="comment"&&(strings.TrimSpace(a.Text)==""||len(a.Text)>2200){return nil,errors.New("comment required (max 2200 bytes)")}
 raw,e:=c.postWeb(ctx,a.MediaID);if e!=nil{return nil,e};m:=postActionItem(raw,a.MediaID);if m==nil{return nil,&socialProtocolError{"POST_UNAVAILABLE_OR_ID_MISMATCH"}}
 identity,e:=mediaIdentity(m);if e!=nil{return nil,e};id,code:=identity.PK,identity.Code;ref:=identity.permalink();if ref==""{return nil,&socialProtocolError{"OBSERVED_POST_CODE_REQUIRED"}}
 if a.Action=="comment"{
  if disabled,_:=m["comments_disabled"].(bool);disabled{return nil,errors.New("comments disabled")}
  connection:="client:root:__PolarisPostComments__xdt_api__v1__media__media_id__comments__connection_connection(data:{},media_id:\""+id+"\",sort_order:\"popular\")"
  out,e:=c.socialQuery(ctx,postCommentProfile,Object{"connections":[]string{connection},"data":Object{"comment_text":a.Text,"media_id":id}},ref);if e!=nil{return nil,e}
  cid:=messageString(Obj(Obj(Obj(out["data"])["xdt_media_add_comment"])["comment"])["pk"],Obj(Obj(Obj(out["data"])["xdt_media_add_comment"])["comment"])["id"]);if !ValidThreadID(cid){return Object{"status":"unverified","verification_required":true},nil}
  return Object{"status":"acknowledged","comment_id":cid,"verification_required":true},nil
 }
 if state:=postActionResult(raw,id,a.Action);state["status"]=="verified"{return state,nil}
 profile:=storyLikeProfile;switch a.Action{case "unlike":profile=postUnlikeProfile;case "save":profile=postSaveProfile;case "unsave":profile=postUnsaveProfile}
 actor:=viewer(c.Session());if !ValidThreadID(actor){return nil,ErrAuth}
 _,e=c.socialQuery(ctx,profile,Object{"input":Object{"media_id":id,"actor_id":actor,"container_module":"feed_timeline","client_mutation_id":ID()}},ref);if e!=nil{return nil,e}
 fresh,e:=c.postWebWithCode(ctx,a.MediaID,code);if e!=nil{return Object{"status":"unverified","verification_required":true,"verification_reason":SocialErrorCategory(e)},nil};return postActionResult(fresh,id,a.Action),nil
}
