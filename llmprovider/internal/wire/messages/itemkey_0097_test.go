package messages

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// ikStream0097 is a Messages stream of one text block whose text arrives in
// two text_delta events, a then b.
func ikStream0097(a, b string) string {
	var sb strings.Builder
	ev := func(v map[string]any) {
		raw, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		sb.WriteString("event: " + v["type"].(string) + "\ndata: " + string(raw) + "\n\n")
	}
	ev(map[string]any{"type": "message_start", "message": map[string]any{"model": "claude-opus-5-5",
		"usage": map[string]any{"input_tokens": 3}}})
	ev(map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
	for _, text := range []string{a, b} {
		ev(map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": text}})
	}
	ev(map[string]any{"type": "content_block_stop", "index": 0})
	ev(map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "end_turn"},
		"usage": map[string]any{"output_tokens": 2}})
	ev(map[string]any{"type": "message_stop"})
	return sb.String()
}

// TestStructuredStream_ItemKey_0097 (0097-MADR IK13, IK9): a structured-
// outputs stream drops its text deltas as before; the item turned into the
// call carries no key, since a call carries none; an item left a message
// keeps its block's key, which no yielded delta carried, so gobble's check
// shows its text.
func TestStructuredStream_ItemKey_0097(t *testing.T) {
	req := &llmprovider.Request{Tools: []llmprovider.Tool{{Name: choiceTool}}, ToolChoice: llmprovider.ForceTool(choiceTool),
		Input: []llmprovider.Item{userHi}}
	f := Forcing{Provider: "claude", Model: "claude-opus-5-5"}
	for _, c := range []struct {
		name, a, b string
		call       bool
	}{
		{"the call", `{"city":`, `"Paris"}`, true},
		{"a message", "I cannot ", "do that.", false},
	} {
		seq := func(yield func(llmprovider.Event, error) bool) {
			err := Events("claude", strings.NewReader(ikStream0097(c.a, c.b)), func(ev llmprovider.Event) bool {
				return yield(ev, nil)
			})
			if err != nil {
				yield(llmprovider.Event{}, err)
			}
		}
		var items []llmprovider.Event
		keyed := map[string]bool{}
		for ev, err := range StructuredStream(req, f, seq) {
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			switch ev.Type {
			case llmprovider.EventTextDelta:
				keyed[ev.ItemKey] = true
			case llmprovider.EventItem:
				items = append(items, ev)
			default:
			}
		}
		if len(keyed) != 0 || len(items) != 1 {
			t.Fatalf("%s: text deltas %v, %d items; want no delta and one item", c.name, keyed, len(items))
		}
		it := items[0]
		if _, isCall := it.Item.(llmprovider.FunctionCallItem); isCall != c.call {
			t.Fatalf("%s: the item %+v; want a call %t", c.name, it.Item, c.call)
		}
		if c.call && it.ItemKey != "" {
			t.Errorf("%s: the call carries the key %q; want none", c.name, it.ItemKey)
		}
		if !c.call && (it.ItemKey == "" || keyed[it.ItemKey]) {
			t.Errorf("%s: the message's key %q; want its block's, carried by no yielded delta", c.name, it.ItemKey)
		}
	}
}
