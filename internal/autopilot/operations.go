package autopilot

import "sort"

// OperationCoverage is the explicit operation-level policy, distinct from
// the aggregate capture flow manifest. No route is authorized by this table.
// A read may still have local side effects (for example media indexing).
type OperationCoverage struct {
 ID string `json:"id"`
 Flow string `json:"flow"`
 Route string `json:"route"`
 Variant string `json:"variant,omitempty"`
 Risk string `json:"risk"`
 Status string `json:"status"`
 Policy string `json:"policy"`
 Validator string `json:"validator"`
 Fixture string `json:"fixture_reference"`
}

func Operations() []OperationCoverage {
 rows:=[]OperationCoverage{}
 flows:=map[string]Coverage{}
 for _,f:=range Manifest(){flows[f.Flow]=f}
 add:=func(id,flow,route,variant,risk,policy string){
  f:=flows[flow];status:=f.Status
  if risk=="write"{status="pending_fixture";policy="manual_fixture_only"}
  if risk=="reconcile"{status="supported_unverified";policy="manual_reconciliation_only"}
  rows=append(rows,OperationCoverage{id,flow,route,variant,risk,status,policy,f.Validator,f.Fixture})
 }
 read:=func(id,flow,route,variant string){add(id,flow,route,variant,"read","manual_read_only")}
 write:=func(id,flow,route,variant string){add(id,flow,route,variant,"write","manual_fixture_only")}
 rec:=func(id,flow,route,variant string){add(id,flow,route,variant,"reconcile","manual_reconciliation_only")}
 read("inbox.list","inbox","GET /chats","")
 read("social.capabilities","all","GET /social/capabilities","local capability metadata")
 read("inbox.page","inbox","GET /chats/page","")
 read("inbox.v1","inbox","GET /api/v1/inbox","")
 read("dm.thread","messages","GET /chat/{key}/messages","")
 read("dm.history","messages","GET /chat/{fbid}/history","")
 read("dm.thread-v1","messages","GET /api/v1/threads/{key}","")
 read("dm.message","messages","GET /messages/{id}","")
 read("dm.attachment","messages","GET /media/{id}","")
 read("dm.attachment-status","messages","GET /media/{id}/status","")
 read("dm.shared","messages","GET /social/shared/{id}","")
 read("dm.receipts","messages","GET /chat/{thread}/receipts","")
 rec("dm.reconcile","messages","GET /chat/{key}/reconcile","")
 rec("dm.text-status","messages","GET /send/message/status","local acknowledgement journal")
 rec("dm.media-status","messages","GET /send/media/status","local acknowledgement journal")
 write("dm.text","messages","POST /send/message","")
 write("dm.text-v1","messages","POST /api/v1/messages/text","")
 write("dm.new","messages","POST /send/new","")
 for _,v:=range []string{"image","video","voice","audio"}{write("dm.media-"+v,"messages","POST /send/media",v)}
 write("dm.forward-text","messages","POST /send/forward-text","")
 write("dm.forward-media","messages","POST /send/forward-media","")
 write("dm.native-share","messages","POST /send/native-share","")
 for _,v:=range []string{"edit","unsend","reaction"}{write("dm.message-"+v,"message-actions","POST /chat/message-action",v)}
 write("dm.iris-reaction","message-actions","POST /chat/iris-action","reaction")
 write("dm.iris-share","messages","POST /chat/iris-action","share")
 write("presence.iris-typing","presence","POST /chat/iris-action","typing")
 write("dm.read","message-actions","POST /chat/read","")
 write("dm.mute","message-actions","POST /chat/mute","")
 for _,v:=range []string{"create","rename","add","promote","demote","nickname","nickname-permission","remove"}{write("dm.group-"+v,"groups","POST /chat/group-action",v)}
 read("requests.list","requests","GET /chats/requests","")
 write("requests.approve","requests","POST /chat/request/approve","")
 write("requests.decline","requests","POST /chat/request/decline","")
 read("people.lookup","people","GET /user/{username}","")
 read("realtime.events","realtime","GET /ws/events","")
 read("realtime.history","realtime","GET /app/event-feed","")
 read("realtime.history-v1","realtime","GET /api/v1/events","")
 read("realtime.app-events","realtime","GET /app/events","")
 read("story.tray","stories","GET /social/web/{kind}","stories")
 read("story.owner","stories","GET /social/web/{kind}","user-stories")
 read("story.batch","stories","GET /social/web/{kind}","user-stories-batch")
 read("story.viewers","stories","GET /social/web/{kind}","viewers")
 read("story.comments","story-comments","GET /social/web/{kind}","story-comments")
 write("story.reply","story-reply","POST /social/web/action","story-reply")
 write("story.like","stories","POST /social/web/action","story-like")
 write("story.unlike","stories","POST /social/web/action","story-unlike")
 write("story.browser-reply","story-reply","POST /social/web/story-browser-action","story-reply")
 write("story.browser-comment","story-comments","POST /social/web/story-browser-action","story-comment")
 write("story.delete","story-delete","POST /social/web/story-delete","")
 read("feed.timeline","feed","GET /social/web/{kind}","feed")
 add("feed.own-initial","feed","GET /social/web/{kind}","user-feed; own initial page","read","bounded_read_repair")
 add("feed.pagination","feed","GET /social/web/{kind}","user-feed; own pagination","read","bounded_read_repair")
 read("feed.detail","feed","GET /social/web/{kind}","media")
 read("feed.comments","feed","GET /social/web/{kind}","comments")
 read("people.profile","people","GET /social/web/{kind}","profile")
 add("reels.own-initial","reels","GET /social/web/{kind}","user-reels; own dedicated reader","read","bounded_read_repair")
 add("reels.own-pagination","reels","GET /social/web/{kind}","user-reels; dedicated pagination","read","bounded_read_repair")
 read("reels.grid-fallback","reels","GET /social/web/{kind}","user-reels; grid fallback")
 read("carousel.detail","carousel","GET /social/web/{kind}","media; carousel")
 for _,v:=range []string{"like","unlike","save","unsave","comment"}{write("feed."+v,"feed","POST /social/web/action",v)}
 write("feed.delete","feed-delete","POST /social/web/owned-media-delete","feed")
 write("reels.delete","reel-delete","POST /social/web/owned-media-delete","reel")
 write("carousel.delete","carousel-delete","POST /social/web/owned-media-delete","carousel")
 rec("media.delete-reconcile","feed-delete","POST /social/web/owned-media-delete-resolve","")
 read("media.owned-presence","feed","GET /social/web/owned-media-presence","")
 for _,v:=range []string{"feed-image","feed-video","reel","carousel","story-image","story-video"}{write("publisher.web-"+v,"publisher","POST /social/web/publish-photo",v)}
 rec("publisher.pending","publisher","GET /social/web/publish-pending","")
 rec("publisher.receipts","publisher","GET /social/web/publish-receipts","")
 rec("publisher.verify","publisher","GET /social/web/publish-verify","")
 rec("publisher.resolve","publisher","POST /social/web/publish-resolve","")
 read("publisher.schedule","publisher","GET /social/web/publish-schedule","")
 write("publisher.cancel","publisher","POST /social/web/publish-cancel","")
 read("publisher.jobs","publisher","GET /social/publisher/jobs","")
 write("publisher.create-job","publisher","POST /social/publisher/jobs","")
 write("publisher.job-action","publisher","POST /social/publisher/jobs/{id}/action","")
 read("notes.list","notes","GET /social/web/{kind}","notes")
 write("notes.create","notes","POST /social/web/note-action","create")
 write("notes.delete","notes","POST /social/web/note-action","delete")
 read("collections.list","collections","GET /social/web/{kind}","saved-collections")
 read("collections.posts","collections","GET /social/web/{kind}","saved-posts")
 for _,v:=range []string{"create","delete","add-media","remove-media"}{write("collections."+v,"collections","POST /social/web/collection-action",v)}
 read("stickers.tray","stickers","GET /social/web/{kind}","stickers")
 write("stickers.send","stickers","POST /social/web/sticker-send","")
 read("presence.lookup","presence","GET /social/web/{kind}","presence")
 write("presence.typing","presence","POST /chat/typing","")
 read("notifications.list","notifications","GET /social/web/{kind}","notifications")
 read("calls.status","calls","GET /social/web/call-browser","")
 write("calls.start","calls","POST /social/web/call-browser","")
 write("calls.stop","calls","POST /social/web/call-browser/stop","")
 read("meta.account","people","GET /social/meta/{kind}","account")
 read("meta.media","feed","GET /social/meta/{kind}","media")
 read("meta.stories","stories","GET /social/meta/{kind}","stories")
 read("meta.comments","commerce","GET /social/meta/{kind}","comments")
 write("meta.comment-reply","commerce","POST /social/meta/comment","reply")
 write("meta.comment-hide","commerce","POST /social/meta/comment","hide")
 write("meta.comment-unhide","commerce","POST /social/meta/comment","unhide")
 read("commerce.meta-comment","commerce","GET /social/commerce/comments/{id}","")
 write("commerce.meta-private-reply","commerce","POST /social/commerce/comments/{id}/private-reply","")
 read("commerce.web-comment","commerce","GET /social/web-commerce/comments/{id}","")
 write("commerce.web-dm","commerce","POST /social/web-commerce/comments/{id}/dm","")
 read("meta.webhook-verify","realtime","GET /meta/webhook/{profile}","")
 rec("meta.webhook-event","realtime","POST /meta/webhook/{profile}","incoming events only")
 sort.Slice(rows,func(i,j int)bool{return rows[i].ID<rows[j].ID})
 return rows
}
func Operation(id string)(OperationCoverage,bool){
 for _,o:=range Operations(){if o.ID==id{return o,true}}
 return OperationCoverage{},false
}
