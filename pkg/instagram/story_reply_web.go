package instagram

import (
 "context"
 "strings"
)

// Native text reply: observed in the user's sanitized Instagram Web capture,
// and corroborated by Matte docs/dm-protocol.md and Finsta src/api/dm/slide.rs.
// This is a Story-specific DM mutation, not a plain text send or Story share.
var storyReplyProfile=socialReadProfile{"29327482173525974","IGDirectStoryShareReplyMutation","/api/graphql"}

func storyReplyVariables(media,owner,text,otid string)Object{
 return Object{
  "data":Object{"is_shh_mode":false,"media_id":media,"reaction_emoji":nil,"reel_id":owner,"sampled":false,"share_client_context":otid,"text":Object{"sensitive_string_value":text}},
  "send_data":Object{"forwarded_from_thread_id":nil,"is_forwarded_from_own_message":nil,"offline_threading_id":otid,"recipient_users":JSON([]string{owner}),"thread_id":nil},
 }
}

func decodeStoryReplyReceipt(raw Object,otid string)(Object,error){
 if raw["error"]!=nil||raw["errors"]!=nil{return nil,mediaFailure("send","native Story reply rejected or unconfirmed; inspect Instagram before retry",true,ErrDrift)}
 m:=Obj(Obj(raw["data"])["direct_story_share_reply_with_slide_message_response"])
 id:=Str(m["message_id"])
 if !validMessageID(id){return nil,mediaFailure("send","native Story reply acknowledgement missing; inspect Instagram before retry",true,ErrDrift)}
 return Object{"status":"acknowledged","transport":"native_web_graphql","message_id":id,"timestamp_ms":Str(m["timestamp_ms"]),"offline_threading_id":otid,"verification_required":true},nil
}

// SendStoryReply validates the currently accessible Story and its owner
// before a single mutation. No automatic retry, Chrome or mobile fallback.
func(c *Client) SendStoryReply(ctx context.Context,account,id,text string)(Object,error){
 if !ValidThreadID(account)||c.Session().AccountID!=account{return nil,ErrAuth}
 target,e:=c.StoryActionURL(ctx,id,"story-reply",text);if e!=nil{return nil,e}
 parts:=strings.Split(id,"_")
 if len(parts)!=2||!ValidThreadID(parts[0])||!ValidThreadID(parts[1])||parts[1]==account{return nil,ErrRecipient}
 if c.Session().AccountID!=account{return nil,ErrAuth}
 otid:=mediaContextID()
 raw,e:=c.socialQuery(ctx,storyReplyProfile,storyReplyVariables(parts[0],parts[1],text,otid),target)
 if e!=nil{return nil,mediaFailure("send","native Story reply not confirmed ("+SocialErrorCategory(e)+"); inspect Instagram before retry",true,e)}
 return decodeStoryReplyReceipt(raw,otid)
}
