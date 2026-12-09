package instagram
import("context";"strings")
// igrapiweb's Story helper uses the generic web media mutation with a Story
// container. This is an experimental reference, not proof of native Story support.
var storyLikeProfile=socialReadProfile{"27182485238052618","usePolarisLikeMediaXIGLikeMutation","/api/graphql"}
// Story-specific Unlike from Mosaik’s observed web Story action (22 Nov 2026).
var storyUnlikeProfile=socialReadProfile{"26510485515280697","usePolarisStoriesV4LikeMutationUnlikeMutation","/api/graphql"}
func storyUnlikeVariables(pk,actor string)Object{return Object{"input":Object{"media_id":pk,"actor_id":actor,"client_mutation_id":"1"}}}
func storyLikeVariables(media,actor string)Object{return Object{"input":Object{"media_id":media,"actor_id":actor,"container_module":"reel_feed_timeline","client_mutation_id":ID()}}}
func(c *Client) storyLikeWeb(ctx context.Context,id string,want bool)(Object,error){
 parts:=strings.Split(id,"_");if len(parts)!=2||!ValidSocialID(id){return nil,&socialProtocolError{"STORY_ACTION_ID_INVALID"}}
 // Confirm the target is an accessible active Story before using a generic media mutation.
 fresh,e:=c.storyWeb(ctx,parts[1]);if e!=nil{return nil,e}
 var target Object;for _,v:=range SocialContent(fresh,c.Session().AccountID){if Str(v["story_action_id"])==id{target=v;break}}
 if target==nil{return nil,&socialProtocolError{"STORY_UNAVAILABLE"}}
 if liked,ok:=target["has_liked"].(bool);ok&&liked==want{return Object{"status":"verified","has_liked":liked,"verification_required":false},nil}
 // Username is only a referer hint; the verified numeric owner and media ID identify the target.
 referer:=Origin+"/";if name:=Str(target["username"]);usernamePattern.MatchString(name){referer=Origin+"/stories/"+name+"/"+parts[0]+"/"}
 account:=c.Session().AccountID
 profile:=storyLikeProfile
 actor:=viewer(c.Session());if !ValidThreadID(actor){return nil,ErrAuth}
 vars:=storyLikeVariables(id,actor)
 if !want{
  profile=storyUnlikeProfile
  actor,e=c.ownNoteActor(ctx,account);if e!=nil{return nil,e}
  vars=storyUnlikeVariables(parts[0],actor)
 }
 if c.Session().AccountID!=account{return nil,ErrAuth}
 _,e=c.socialQuery(ctx,profile,vars,referer)
 if e!=nil{return nil,e}
 fresh,e=c.storyWeb(ctx,parts[1]);if e!=nil{return Object{"status":"unverified","verification_required":true,"verification_reason":SocialErrorCategory(e)},nil}
 return verifyStoryLike(fresh,parts[0],want),nil
}
