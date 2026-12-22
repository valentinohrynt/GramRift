package gateway

import (
	"context"
	"testing"

	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestThreadMetadataEnrichmentAndGroupGuard(t *testing.T) {
	g := New(context.Background(), t.TempDir(), "", "", nil)
	dm := instagram.Object{
		"thread_fbid": "1732545988297850", "thread_id": "340282366841710301244259907563565384826",
		"thread_key": "113557723363800", "is_group": false, "thread_subtype": "IG_ONLY_ONE_TO_ONE",
	}
	group := instagram.Object{
		"thread_fbid": "222", "thread_id": "333", "thread_key": "444",
		"is_group": true, "thread_subtype": "IG_GROUP",
	}
	inbox := instagram.Object{"threads_by_folder": instagram.Object{"edges": []any{
		instagram.Object{"node": instagram.Object{"as_ig_direct_thread": dm}},
		instagram.Object{"node": instagram.Object{"as_ig_direct_thread": group}},
	}}}
	g.rememberInboxThreads(inbox)

	if isGroup, known := g.ThreadIsGroup("1732545988297850"); !known || isGroup {
		t.Fatal("dm fbid", known, isGroup)
	}
	if isGroup, known := g.ThreadIsGroup("340282366841710301244259907563565384826"); !known || isGroup {
		t.Fatal("dm thread_id", known, isGroup)
	}
	if isGroup, known := g.ThreadIsGroup("113557723363800"); !known || isGroup {
		t.Fatal("dm thread_key", known, isGroup)
	}
	for _, key := range []string{"222", "333", "444"} {
		if isGroup, known := g.ThreadIsGroup(key); !known || !isGroup {
			t.Fatal("group", key, known, isGroup)
		}
	}
	if _, known := g.ThreadIsGroup("999"); known {
		t.Fatal("unknown thread must not be guessed")
	}

	body := map[string]any{"thread_fbid": "1732545988297850"}
	meta, _ := g.threadMetaLookup("1732545988297850")
	applyThreadMetadata(body, meta)
	if body["thread_id"] != dm["thread_id"] || body["thread_key"] != dm["thread_key"] || body["is_group"] != false || body["thread_type"] != "dm" {
		t.Fatal(body)
	}
	unknown := map[string]any{"thread_fbid": "999"}
	applyThreadMetadata(unknown, threadMeta{})
	if unknown["thread_type"] != "unknown" {
		t.Fatal(unknown)
	}
	if _, ok := unknown["is_group"]; ok {
		t.Fatal("unknown thread group flag must not be fabricated")
	}
}

func TestThreadMetadataSubtypeAndMerge(t *testing.T) {
	g := New(context.Background(), t.TempDir(), "", "", nil)
	partial := instagram.Object{"thread_fbid": "555", "thread_id": "666", "thread_subtype": "IG_ONLY_ONE_TO_ONE"}
	g.ObserveThread(partial)
	if isGroup, known := g.ThreadIsGroup("555"); !known || isGroup {
		t.Fatal("subtype dm", known, isGroup)
	}
	// A later partial observation without is_group must not erase known state.
	g.ObserveThread(instagram.Object{"thread_fbid": "555", "thread_key": "777"})
	meta, ok := g.threadMetaLookup("555")
	if !ok || !meta.GroupKnown || meta.IsGroup || meta.ThreadKey != "777" || meta.ThreadID != "666" {
		t.Fatal(meta, ok)
	}
	if _, ok := g.threadMetaLookup("777"); !ok {
		t.Fatal("merged alias was not observed")
	}
	g.ObserveThread(instagram.Object{"thread_fbid": "888", "is_group": true})
	meta, _ = g.threadMetaLookup("888")
	if !meta.GroupKnown || !meta.IsGroup {
		t.Fatal(meta)
	}
}
