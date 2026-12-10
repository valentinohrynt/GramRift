package autopilot

// Coverage describes Autopilot scope and required validation, not proof of
// live support. A fixture reference is a regression test source, not a live
// acceptance receipt. Unverified operations remain visibly pending.
type Coverage struct {
 Flow string `json:"flow"`
 Risk string `json:"risk"`
 Status string `json:"status"`
 Remediation string `json:"remediation"`
 Observation string `json:"observation_source"`
 Validator string `json:"validator"`
 Fixture string `json:"fixture_reference"`
}
func Manifest() []Coverage {
 return []Coverage{
  {"all","aggregate","pending_evidence","aggregate_only","capture coverage counters","coverage completeness, not universal operation proof","pkg/instagram/capture_coverage_test.go"},
  {"inbox","read","supported_unverified","manual_validated_read","PolarisDirectInboxQuery; /chats/page","decodeInboxRead; thread and pagination schema","pkg/instagram/read_response_test.go"},
  {"messages","mixed","pending_evidence","manual_capture","/chat/{key}/messages; /send/message; /send/media","thread/recipient binding and delivery reconciliation; writes fixture-only","pkg/instagram/media_test.go; internal/gateway/events_test.go"},
  {"message-actions","write","pending_fixture","manual_fixture_only","/chat/message-action; /chat/read; /chat/mute","explicit thread/message identity and postcondition; no unattended retry","pkg/instagram/actions_test.go"},
  {"groups","mixed","pending_fixture","manual_fixture_only","/chat/group-action","thread membership and action-specific postcondition","pkg/instagram/actions_test.go"},
  {"requests","mixed","pending_fixture","manual_fixture_only","/chats/requests; /chat/request/approve; /chat/request/decline","request/thread identity; explicit approve/decline fixture","pkg/instagram/requests_test.go"},
  {"stories","mixed","supported_unverified","manual_validated_read","adaptive Stories reader; capture flow stories","decodeStoryBatch; owner and expiration; writes fixture-only","pkg/instagram/story_web_test.go"},
  {"story-reply","write","pending_fixture","manual_fixture_only","story reply web adapter","exact story/thread ownership and single reply fixture","pkg/instagram/story_reply_web_test.go"},
  {"story-comments","mixed","pending_fixture","manual_fixture_only","story browser action; capture flow story-comments","story identity and comment readback; fixture required","pkg/instagram/story_browser_test.go"},
  {"story-delete","write","pending_fixture","manual_fixture_only","story deletion adapter","owned story identity, readback and absence","pkg/instagram/story_delete_test.go"},
  {"feed","read","supported_unverified","bounded_read_repair","PolarisProfilePostsQuery; profile pagination; post detail","strict own owner/media identity, distinct pagination, duplicates, empty fixture pending; post detail remains manual","pkg/instagram/profile_posts_test.go; pkg/instagram/autopilot_capture_test.go"},
  {"feed-delete","write","pending_fixture","manual_fixture_only","owned media delete adapter","exact ownership/type and deletion postcondition","pkg/instagram/owned_post_delete_test.go"},
  {"publisher","write","pending_fixture","manual_fixture_only","/social/web/publish-photo; /social/web/publish-verify","upload/configure/readback; no automatic replay of unknown outcome","pkg/instagram/publish_verify_test.go; cmd/gramrift/web_publish_recovery_test.go"},
  {"reels","read","supported_unverified","bounded_read_repair","PolarisProfileReelsTabContentQuery","strict own owner/type, pagination and duplicates; alternate route manual","pkg/instagram/profile_reels_test.go; pkg/instagram/autopilot_capture_test.go"},
  {"reel-delete","write","pending_fixture","manual_fixture_only","owned media delete adapter","exact owned Reel/type and readback","pkg/instagram/owned_post_delete_test.go"},
  {"carousel","mixed","pending_evidence","manual_capture","social web media detail/publisher","parent and ordered children/type/readback; publication fixture-only","pkg/instagram/social_carousel_test.go"},
  {"carousel-delete","write","pending_fixture","manual_fixture_only","owned media delete adapter","owned parent/type and absence; disposable fixture required","pkg/instagram/owned_post_delete_test.go"},
  {"notes","mixed","supported_unverified","manual_validated_read","adaptive note tray; /social/web/note-action","decodeNotes; owner/read state; create/delete fixtures pending","pkg/instagram/social_extended_test.go"},
  {"collections","mixed","supported_unverified","manual_validated_read","adaptive saved collections; /social/web/collection-action","decodeSavedCollections; list schema; save/unsave fixtures pending","pkg/instagram/social_extended_test.go"},
  {"stickers","mixed","supported_unverified","manual_validated_read","adaptive sticker tray; /social/web/sticker-send","decodeStickerTray; recipient-bound send fixture pending","pkg/instagram/social_extended_test.go"},
  {"presence","mixed","pending_evidence","manual_capture","activity status; /chat/typing","authorized existing thread and account; no inferred offline state","pkg/instagram/actions_test.go"},
  {"people","mixed","pending_evidence","manual_capture","/user/{username}; social profile reads","exact user identity and privacy boundaries; relationship writes fixture-only","pkg/instagram/social_username_test.go"},
  {"notifications","read","pending_evidence","manual_capture","capture flow notifications","schema and authorization evidence required; no verified validator","pending operation-specific fixture"},
  {"calls","write","pending_fixture","manual_fixture_only","/social/web/call-browser; /social/web/call-browser/stop","explicit account/thread authorization; no autonomous call","pending disposable call fixture"},
  {"realtime","read","pending_evidence","manual_capture","DGW/Iris event stream; /ws/events","event schema, reconnect and deduplication","pkg/instagram/dgw_test.go; pkg/instagram/iris_test.go; internal/gateway/events_test.go"},
  {"commerce","mixed","pending_fixture","manual_fixture_only","/social/web-commerce/comments/{id}/dm; Meta private reply","own post/comment and consent, permissions, no ambiguous retry","cmd/gramrift/web_commerce_test.go; cmd/gramrift/commerce_test.go"},
 }
}
