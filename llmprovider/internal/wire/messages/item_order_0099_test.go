package messages

import (
	"reflect"
	"slices"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// TestEvents_ItemOrder_0099 (0099-MADR F17, F17a, the owner's rulings
// "Report items in reply order at the end of a message (Recommended)" and
// "Accept: only the item report waits (Recommended)"): at message_stop, the
// items not yet yielded come out in the reply's block order, so the
// EventItems follow EventDone's output. A block that stops after a held call
// streams its text deltas as they arrive, and only its EventItem waits, with
// the key its deltas carried; a whole call after a held one waits too.
func TestEvents_ItemOrder_0099(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stream string
		want   []string
		key    string // the MessageItem's key, its deltas' key
	}{
		{"text_open_then_call", sse(start, blockStart("0", `{"type":"text","text":""}`),
			delta("0", `{"type":"text_delta","text":"Hi"}`),
			blockStart("1", `{"type":"tool_use","id":"toolu_1","name":"record_city","input":{}}`),
			delta("1", `{"type":"input_json_delta","partial_json":"{\"city\":\"Paris\"}"}`), blockStop("1"),
			messageDelta("tool_use"), stop),
			[]string{"text_delta:Hi", "item:MessageItem", "item:FunctionCallItem", "done"}, "block:0"},
		{"held_call_then_text", sse(start,
			blockStart("0", `{"type":"tool_use","id":"toolu_1","name":"record_city","input":{}}`),
			delta("0", `{"type":"input_json_delta","partial_json":"[1]"}`), blockStop("0"),
			blockStart("1", `{"type":"text","text":""}`), delta("1", `{"type":"text_delta","text":"Hi"}`), blockStop("1"),
			messageDelta("end_turn"), stop),
			[]string{"text_delta:Hi", "item:FunctionCallItem", "item:MessageItem", "done"}, "block:1"},
		{"held_call_then_whole_call_then_text", sse(start,
			blockStart("0", `{"type":"tool_use","id":"toolu_1","name":"record_city","input":{}}`),
			delta("0", `{"type":"input_json_delta","partial_json":"[1]"}`), blockStop("0"),
			blockStart("1", `{"type":"tool_use","id":"toolu_2","name":"record_city","input":{}}`),
			delta("1", `{"type":"input_json_delta","partial_json":"{\"city\":\"Paris\"}"}`), blockStop("1"),
			blockStart("2", `{"type":"text","text":""}`), delta("2", `{"type":"text_delta","text":"Hi"}`), blockStop("2"),
			messageDelta("end_turn"), stop),
			[]string{"text_delta:Hi", "item:FunctionCallItem", "item:FunctionCallItem", "item:MessageItem", "done"}, "block:2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			events, kinds, err := collect(t, tc.stream)
			if err != nil {
				t.Fatalf("err %v; want none", err)
			}
			var items, output []any
			for _, ev := range events {
				if ev.Item != nil {
					items = append(items, ev.Item)
				}
				if ev.Response != nil {
					for _, it := range ev.Response.Output {
						output = append(output, it)
					}
				}
			}
			if !reflect.DeepEqual(kinds, tc.want) || !reflect.DeepEqual(items, output) {
				t.Errorf("events %q, EventItems %+v; want %q, in EventDone's output order %+v", kinds, items, tc.want, output)
			}
			if i := slices.Index(kinds, "text_delta:Hi"); i != 0 {
				t.Errorf("events %q: the text delta at %d; want it first, as it arrived", kinds, i)
			}
			for _, ev := range events {
				_, message := ev.Item.(llmprovider.MessageItem)
				if (ev.Type == llmprovider.EventTextDelta || message) && ev.ItemKey != tc.key {
					t.Errorf("%s event %+v: ItemKey %q; want %q, the text block's", ev.Type, ev.Item, ev.ItemKey, tc.key)
				}
			}
		})
	}
}

// TestEvents_HeldThenError_0099 (0099-MADR F17a and amendment 3; 0031-MADR
// D4): a stream that fails after a held call never yields the items waiting
// behind it. Their text deltas were yielded as they arrived; what a stream
// yielded before an error is not a response.
func TestEvents_HeldThenError_0099(t *testing.T) {
	stream := sse(start,
		blockStart("0", `{"type":"tool_use","id":"toolu_1","name":"record_city","input":{}}`),
		delta("0", `{"type":"input_json_delta","partial_json":"[1]"}`), blockStop("0"),
		blockStart("1", `{"type":"text","text":""}`), delta("1", `{"type":"text_delta","text":"Hi"}`), blockStop("1"),
		`{"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`)
	_, kinds, err := collect(t, stream)
	if err == nil || !reflect.DeepEqual(kinds, []string{"text_delta:Hi"}) {
		t.Errorf("a held call, a text block, then an error: events %q, err %v; want only the text delta, then the error", kinds, err)
	}
}
