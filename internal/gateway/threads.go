package gateway

import (
	"context"
	"strings"
	"time"

	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

const (
	threadCacheLimit = 4096
	threadMissTTL    = 60 * time.Second
	threadLookupTO   = 2 * time.Second
)

type threadMeta struct {
	ThreadFBID string
	ThreadID   string
	ThreadKey  string
	IsGroup    bool
	GroupKnown bool
}

func (m threadMeta) threadType() string {
	if !m.GroupKnown {
		return "unknown"
	}
	if m.IsGroup {
		return "group"
	}
	return "dm"
}

func parseThreadMeta(v instagram.Object) (threadMeta, bool) {
	if v == nil {
		return threadMeta{}, false
	}
	threadID := instagram.Str(v["thread_id"])
	if !instagram.ValidThreadID(threadID) {
		threadID = ""
	}
	threadKey := instagram.Str(v["thread_key"])
	if !instagram.ValidThreadID(threadKey) {
		threadKey = ""
	}
	fbid := instagram.Str(v["thread_fbid"])
	if !instagram.ValidThreadID(fbid) {
		fbid = ""
	}
	if fbid == "" {
		for _, field := range []string{"thread_v2_id", "id"} {
			candidate := instagram.Str(v[field])
			if instagram.ValidThreadID(candidate) && candidate != threadID {
				fbid = candidate
				break
			}
		}
	}
	if fbid == "" && threadID == "" && threadKey == "" {
		return threadMeta{}, false
	}
	meta := threadMeta{ThreadFBID: fbid, ThreadID: threadID, ThreadKey: threadKey}
	for _, field := range []string{"is_group", "is_group_thread", "group_thread"} {
		if b, ok := v[field].(bool); ok {
			meta.IsGroup = b
			meta.GroupKnown = true
			break
		}
	}
	if !meta.GroupKnown {
		subtype := strings.ToUpper(strings.TrimSpace(instagram.Str(v["thread_subtype"])))
		switch {
		case strings.Contains(subtype, "GROUP"):
			meta.IsGroup = true
			meta.GroupKnown = true
		case strings.Contains(subtype, "ONE_TO_ONE"), strings.Contains(subtype, "DIRECT"), strings.Contains(subtype, "PRIVATE"):
			meta.IsGroup = false
			meta.GroupKnown = true
		}
	}
	return meta, true
}

func mergeThreadMeta(a, b threadMeta) threadMeta {
	if a.ThreadFBID == "" {
		a.ThreadFBID = b.ThreadFBID
	}
	if a.ThreadID == "" {
		a.ThreadID = b.ThreadID
	}
	if a.ThreadKey == "" {
		a.ThreadKey = b.ThreadKey
	}
	if !a.GroupKnown && b.GroupKnown {
		a.IsGroup = b.IsGroup
		a.GroupKnown = true
	}
	return a
}

func (g *Gateway) rememberThreadObject(v instagram.Object) {
	meta, ok := parseThreadMeta(v)
	if !ok {
		return
	}
	keys := make([]string, 0, 3)
	for _, k := range []string{meta.ThreadFBID, meta.ThreadID, meta.ThreadKey} {
		if k != "" {
			keys = append(keys, k)
		}
	}
	g.threadMu.Lock()
	defer g.threadMu.Unlock()
	if g.threads == nil {
		g.threads = map[string]threadMeta{}
	}
	if g.threadMiss == nil {
		g.threadMiss = map[string]time.Time{}
	}
	merged := threadMeta{}
	for _, k := range keys {
		if old, found := g.threads[k]; found {
			merged = mergeThreadMeta(merged, old)
		}
	}
	merged = mergeThreadMeta(merged, meta)
	all := make([]string, 0, 3)
	for _, k := range []string{merged.ThreadFBID, merged.ThreadID, merged.ThreadKey} {
		if k != "" {
			all = append(all, k)
		}
	}
	if len(all) == 0 {
		return
	}
	for _, k := range all {
		g.threads[k] = merged
		delete(g.threadMiss, k)
	}
	if len(g.threads) > threadCacheLimit {
		for k := range g.threads {
			delete(g.threads, k)
			if len(g.threads) <= threadCacheLimit-512 {
				break
			}
		}
		for _, k := range all {
			g.threads[k] = merged
		}
	}
}

// ObserveThread records confirmed thread metadata for later event enrichment
// and group guards. Only explicit upstream fields are used.
func (g *Gateway) ObserveThread(v instagram.Object) {
	g.rememberThreadObject(v)
}

func (g *Gateway) rememberInboxThreads(inbox instagram.Object) {
	if inbox == nil {
		return
	}
	count := 0
	var walk func(any, int)
	walk = func(v any, depth int) {
		if depth > 8 || count >= 500 {
			return
		}
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				walk(item, depth+1)
			}
		case map[string]any:
			if t := instagram.Obj(x["as_ig_direct_thread"]); t != nil {
				g.rememberThreadObject(t)
				count++
			}
			for _, k := range []string{"threads_by_folder", "edges", "node", "threads", "as_ig_direct_thread"} {
				if child := x[k]; child != nil {
					walk(child, depth+1)
				}
			}
		}
	}
	walk(inbox, 0)
}

func (g *Gateway) threadMetaLookup(thread string) (threadMeta, bool) {
	if thread == "" {
		return threadMeta{}, false
	}
	g.threadMu.RLock()
	defer g.threadMu.RUnlock()
	meta, ok := g.threads[thread]
	return meta, ok
}

// ThreadIsGroup reports whether the observed thread is a group conversation.
// known is false until explicit thread metadata has been observed.
func (g *Gateway) ThreadIsGroup(thread string) (isGroup bool, known bool) {
	meta, ok := g.threadMetaLookup(thread)
	if !ok || !meta.GroupKnown {
		return false, false
	}
	return meta.IsGroup, true
}

func (g *Gateway) resolveThreadMeta(ctx context.Context, c *instagram.Client, thread string) threadMeta {
	if meta, ok := g.threadMetaLookup(thread); ok {
		return meta
	}
	if c == nil || !instagram.ValidThreadID(thread) {
		return threadMeta{}
	}
	g.threadMu.RLock()
	missedAt, missed := g.threadMiss[thread]
	g.threadMu.RUnlock()
	if missed && time.Since(missedAt) < threadMissTTL {
		return threadMeta{}
	}
	lookupCtx, cancel := context.WithTimeout(ctx, threadLookupTO)
	raw, err := c.Thread(lookupCtx, thread, 1)
	cancel()
	if err != nil {
		g.threadMu.Lock()
		if g.threadMiss == nil {
			g.threadMiss = map[string]time.Time{}
		}
		if len(g.threadMiss) > 1024 {
			g.threadMiss = map[string]time.Time{}
		}
		g.threadMiss[thread] = time.Now()
		g.threadMu.Unlock()
		return threadMeta{}
	}
	g.rememberThreadObject(raw)
	meta, _ := g.threadMetaLookup(thread)
	return meta
}

func applyThreadMetadata(body map[string]any, meta threadMeta) {
	if body == nil {
		return
	}
	if meta.ThreadID != "" {
		body["thread_id"] = meta.ThreadID
	}
	if meta.ThreadKey != "" {
		body["thread_key"] = meta.ThreadKey
	}
	if meta.GroupKnown {
		body["is_group"] = meta.IsGroup
	}
	body["thread_type"] = meta.threadType()
}
