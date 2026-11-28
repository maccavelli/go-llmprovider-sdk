package llmprovider

import (
	"context"
	"testing"
)

// TestStream_FallbackItemKey_0097 (0097-MADR IK8, IK9, IK15): Stream's
// Generate fallback gives each message's delta and its item one non-empty
// key, a different one for each message, and every other event none.
func TestStream_FallbackItemKey_0097(t *testing.T) {
	resp := &Response{ID: "r1", Output: []Item{
		ReasoningItem{Text: "think"},
		MessageItem{Role: RoleAssistant, Text: "A"},
		FunctionCallItem{Name: "t", Arguments: "{}"},
		MessageItem{Role: RoleAssistant, Text: "B"},
	}}
	p := &stubProvider{id: "stub", gen: func(context.Context, *Request) (*Response, error) { return resp, nil }}
	events, errs := collect(t, Stream(context.Background(), p, &Request{}))
	if len(errs) != 0 || len(events) != 8 {
		t.Fatalf("%d events, errors %v; want 8 events", len(events), errs)
	}
	// The events: reasoning delta and item, A's delta and item, the call,
	// B's delta and item, EventDone.
	for _, m := range []struct {
		name         string
		delta, item  int
		wantText     string
		otherMessage int
	}{{"A", 2, 3, "A", 6}, {"B", 5, 6, "B", 3}} {
		d, it := events[m.delta], events[m.item]
		if d.Type != EventTextDelta || d.Text != m.wantText || it.Type != EventItem {
			t.Fatalf("message %s: events %d and %d are %+v and %+v; want its delta and its item", m.name, m.delta, m.item, d, it)
		}
		if d.ItemKey == "" || d.ItemKey != it.ItemKey {
			t.Errorf("message %s: delta key %q, item key %q; want one non-empty key", m.name, d.ItemKey, it.ItemKey)
		}
		if it.ItemKey == events[m.otherMessage].ItemKey {
			t.Errorf("message %s shares its key %q with the other message", m.name, it.ItemKey)
		}
	}
	for _, i := range []int{0, 1, 4, 7} {
		if events[i].ItemKey != "" {
			t.Errorf("event %d (%s) carries the key %q; want none", i, events[i].Type, events[i].ItemKey)
		}
	}
}
