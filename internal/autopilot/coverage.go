package autopilot

// Coverage describes Autopilot's scope, NOT the gateway's total supported
// feature set. Nothing in the manifest asserts live acceptance.
type Coverage struct {
 Flow string `json:"flow"`
 Risk string `json:"risk"`
 Status string `json:"status"`
 Remediation string `json:"remediation"`
}
func Manifest() []Coverage {
 return []Coverage{
  {"all","aggregate","pending_evidence","aggregate_only"},
  {"inbox","read","supported_unverified","passive_observation"},
  {"messages","mixed","pending_evidence","manual_capture"},
  {"message-actions","write","pending_fixture","manual_fixture_only"},
  {"groups","mixed","pending_fixture","manual_fixture_only"},
  {"requests","mixed","pending_fixture","manual_fixture_only"},
  {"stories","mixed","supported_unverified","read_only_observation"},
  {"story-reply","write","pending_fixture","manual_fixture_only"},
  {"story-comments","mixed","pending_fixture","manual_fixture_only"},
  {"story-delete","write","pending_fixture","manual_fixture_only"},
  {"feed","read","supported_unverified","passive_observation"},
  {"feed-delete","write","pending_fixture","manual_fixture_only"},
  {"publisher","write","pending_fixture","manual_fixture_only"},
  {"reels","read","supported_unverified","passive_observation"},
  {"reel-delete","write","pending_fixture","manual_fixture_only"},
  {"carousel","mixed","pending_evidence","manual_capture"},
  {"carousel-delete","write","pending_fixture","manual_fixture_only"},
  {"notes","mixed","supported_unverified","read_only_observation"},
  {"collections","mixed","supported_unverified","read_only_observation"},
  {"stickers","mixed","supported_unverified","read_only_observation"},
  {"presence","mixed","pending_evidence","manual_capture"},
  {"people","mixed","pending_evidence","manual_capture"},
  {"notifications","read","pending_evidence","manual_capture"},
  {"calls","write","pending_fixture","manual_fixture_only"},
  {"realtime","read","pending_evidence","manual_capture"},
  {"commerce","mixed","pending_fixture","manual_fixture_only"},
 }
}
