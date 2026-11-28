package responses

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wire"
)

// 0097-PLAN Phase 1 (0097-MADR IK2, IK3, IK10 to IK12, IK19): on the
// Responses wire, each text delta and the EventItem of the message item it
// builds carry one ItemKey, resolved from the event's id and output_index by
// IK2's rule, whether the item came from an output_item.done or was taken
// from the terminal response. Every stream here is this file's own; none is
// a recorded one.

// ikDelta is a text delta of text, carrying item_id id unless it is "" and
// output_index index unless it is negative.
func ikDelta(id string, index int, text string) string {
	fields := ""
	if id != "" {
		fields += `,"item_id":"` + id + `"`
	}
	if index >= 0 {
		fields += fmt.Sprintf(`,"output_index":%d`, index)
	}
	return tfEvent("response.output_text.delta", fields+`,"content_index":0,"delta":"`+text+`"`)
}

// ikRead is stream's events, as Events yields them, and its error.
func ikRead(t *testing.T, stream string) []llmprovider.Event {
	t.Helper()
	var events []llmprovider.Event
	if err := Events("p", strings.NewReader(stream), func(ev llmprovider.Event) bool {
		events = append(events, ev)
		return true
	}); err != nil {
		t.Fatalf("Events: %v", err)
	}
	return events
}

// ikMessages is each message item's text and key, in order.
func ikMessages(events []llmprovider.Event) (texts, keys []string) {
	for _, ev := range events {
		if m, ok := ev.Item.(llmprovider.MessageItem); ok && ev.Type == llmprovider.EventItem {
			texts, keys = append(texts, m.Text), append(keys, ev.ItemKey)
		}
	}
	return texts, keys
}

// ikDeltaKeys is each text delta's key, in order.
func ikDeltaKeys(events []llmprovider.Event) []string {
	var keys []string
	for _, ev := range events {
		if ev.Type == llmprovider.EventTextDelta {
			keys = append(keys, ev.ItemKey)
		}
	}
	return keys
}

// shown0097 is gobble's check (0097-MADR, "gobble's use"): the text of each
// assistant message item whose key no non-empty text delta of the stream
// carried.
func shown0097(events []llmprovider.Event) []string {
	keyed := map[string]bool{}
	var shown []string
	for _, ev := range events {
		switch ev.Type {
		case llmprovider.EventTextDelta:
			if ev.Text != "" {
				keyed[ev.ItemKey] = true
			}
		case llmprovider.EventItem:
			if it, ok := ev.Item.(llmprovider.MessageItem); ok &&
				it.Role == llmprovider.RoleAssistant && it.Text != "" && !keyed[ev.ItemKey] {
				shown = append(shown, it.Text)
			}
		default:
		}
	}
	return shown
}

// ikAllKey fails t unless every key in keys is want, and want is not "".
func ikAllKey(t *testing.T, name, what string, keys []string, want string) {
	t.Helper()
	if want == "" {
		t.Errorf("%s: %s: the item's key is empty", name, what)
	}
	for i, k := range keys {
		if k != want {
			t.Errorf("%s: %s %d's key %q; want the item's, %q", name, what, i, k, want)
		}
	}
}

// TestItemKey_Responses_0097 (IK2): IK2's rule gives a message's text deltas
// and its item one key, in each of its clauses: an item_id on the delta and
// an id on the .done (1, 3); an id-less output_item.added, deltas with
// output_index only, then a .done with an id (2); a message taken from the
// terminal with no id, at its place there (4); and a delta with neither,
// after an output_item.added with an id (5). In each, gobble's check shows
// nothing more.
func TestItemKey_Responses_0097(t *testing.T) {
	for _, c := range []struct {
		name, stream string
		deltas       int
	}{
		{"clauses 1 and 3: item_id on the delta, an id on the .done",
			tfCreated + tfAdded(0, tfMsg("msg_a", "")) + ikDelta("msg_a", 0, "Hel") + ikDelta("msg_a", 0, "lo") +
				tfDone(0, tfMsg("msg_a", "Hello")) + tfCompleted(tfMsg("msg_a", "Hello")), 2},
		{"clause 2: an id-less added, deltas by output_index, a .done with an id",
			tfCreated + tfAdded(0, tfMsg("", "")) + ikDelta("", 0, "Hel") + ikDelta("", 0, "lo") +
				tfDone(0, tfMsg("msg_a", "Hello")) + tfCompleted(tfMsg("msg_a", "Hello")), 2},
		{"clause 4: a taken message with no id, at its place in the terminal",
			tfCreated + tfDone(0, tfReasoning("rs_1", "plan", "")) + ikDelta("", 1, "Hel") + ikDelta("", 1, "lo") +
				tfCompleted(tfReasoning("rs_1", "plan", ""), tfMsg("", "Hello")), 2},
		{"clause 5: a delta with neither, after an added with an id",
			tfCreated + tfAdded(0, tfMsg("msg_a", "")) + ikDelta("", -1, "Hel") + ikDelta("", -1, "lo") +
				tfDone(0, tfMsg("msg_a", "Hello")) + tfCompleted(tfMsg("msg_a", "Hello")), 2},
	} {
		events := ikRead(t, c.stream)
		texts, keys := ikMessages(events)
		if !reflect.DeepEqual(texts, []string{"Hello"}) {
			t.Errorf("%s: message items %q; want one, Hello", c.name, texts)
			continue
		}
		deltas := ikDeltaKeys(events)
		if len(deltas) != c.deltas {
			t.Errorf("%s: %d text deltas; want %d", c.name, len(deltas), c.deltas)
		}
		ikAllKey(t, c.name, "text delta", deltas, keys[0])
		if shown := shown0097(events); shown != nil {
			t.Errorf("%s: gobble's check shows %q; want nothing", c.name, shown)
		}
	}
}

// TestItemKey_ResponsesBound_0097 (IK3, as 0097-MADR Amendments 3 and 4 amend
// it): once wire.MaxStreamIndex bindings fill a map, no more are made in it,
// and an event keys so that both sides agree: a later message's deltas, named
// by output_index only, and its .done, named by id and index, share one
// non-empty key, whether the ids and indexes filled together (messages with
// ids) or the indexes filled first (messages with no id). On itemKeys itself,
// twice the bound of ids and indexes leave each map at or below the bound,
// and so do twice the bound of new ids at one index bound earlier with no id.
func TestItemKey_ResponsesBound_0097(t *testing.T) {
	var k itemKeys
	for i := range 2 * wire.MaxStreamIndex {
		k.key([]byte(fmt.Sprintf("msg_%d", i)), i)
		k.key(nil, 3*wire.MaxStreamIndex+i)
	}
	if len(k.byID) > wire.MaxStreamIndex || len(k.byIndex) > wire.MaxStreamIndex {
		t.Errorf("after %d items and deltas: %d ids and %d indexes bound; want at most %d of each",
			2*wire.MaxStreamIndex, len(k.byID), len(k.byIndex), wire.MaxStreamIndex)
	}
	var one itemKeys
	one.key(nil, 0)
	for i := range 2 * wire.MaxStreamIndex {
		one.key([]byte(fmt.Sprintf("msg_%d", i)), 0)
	}
	if len(one.byID) > wire.MaxStreamIndex {
		t.Errorf("after %d new ids at one index bound with no id: %d ids bound; want at most %d",
			2*wire.MaxStreamIndex, len(one.byID), wire.MaxStreamIndex)
	}

	for _, c := range []struct {
		name, id string
	}{{"ids and indexes filled together", "msg_%d"}, {"indexes filled first", ""}} {
		var b strings.Builder
		b.WriteString(tfCreated)
		for i := range wire.MaxStreamIndex {
			id := ""
			if c.id != "" {
				id = fmt.Sprintf(c.id, i)
			}
			b.WriteString(tfDone(i, tfMsg(id, "x")))
		}
		late := wire.MaxStreamIndex + 10
		b.WriteString(tfAdded(late, tfMsg("msg_late", "")))
		b.WriteString(ikDelta("", late, "Hel") + ikDelta("", late, "lo"))
		b.WriteString(tfDone(late, tfMsg("msg_late", "Hello")))
		b.WriteString(tfCompleted())
		events := ikRead(t, b.String())
		texts, keys := ikMessages(events)
		if len(texts) != wire.MaxStreamIndex+1 || texts[wire.MaxStreamIndex] != "Hello" {
			t.Fatalf("%s: %d message items; want %d, the last Hello", c.name, len(texts), wire.MaxStreamIndex+1)
		}
		ikAllKey(t, "past the bound, "+c.name, "text delta", ikDeltaKeys(events), keys[len(keys)-1])
	}
}

// TestItemKey_Anonymous_0097 (IK25, IK26): messages whose deltas name
// neither item_id nor output_index. (b) With no output_item.added, the
// deltas make a key their item adopts, and a second such message makes its
// own. (c) An output_item.added with neither makes a key of its own, which
// its deltas and its item carry, whether the first message is delivered
// before the second is announced or after.
func TestItemKey_Anonymous_0097(t *testing.T) {
	// bare is a text delta naming neither item_id nor output_index;
	// addedBare an output_item.added whose message has no id, with no
	// output_index.
	bare := func(text string) string { return ikDelta("", -1, text) }
	addedBare := tfEvent("response.output_item.added", `,"item":`+tfMsg("", ""))
	for _, c := range []struct {
		name, stream string
	}{
		{"(b) no added, two messages in turn",
			tfCreated + bare("Hel") + bare("lo") + tfDone(0, tfMsg("msg_a", "Hello")) +
				bare("Bye") + tfDone(1, tfMsg("msg_b", "Bye")) +
				tfCompleted(tfMsg("msg_a", "Hello"), tfMsg("msg_b", "Bye"))},
		{"(b) no added, the item taken from the terminal",
			tfCreated + bare("Hel") + bare("lo") + tfCompleted(tfMsg("msg_a", "Hello"))},
		{"(c) bare added, two messages in turn",
			tfCreated + addedBare + bare("Hel") + bare("lo") + tfDone(0, tfMsg("msg_a", "Hello")) +
				addedBare + bare("Bye") + tfDone(1, tfMsg("msg_b", "Bye")) +
				tfCompleted(tfMsg("msg_a", "Hello"), tfMsg("msg_b", "Bye"))},
		{"(c) bare added, the second announced before the first is delivered",
			tfCreated + addedBare + bare("Hel") + bare("lo") + addedBare + bare("Bye") +
				tfDone(0, tfMsg("msg_a", "Hello")) + tfDone(1, tfMsg("msg_b", "Bye")) +
				tfCompleted(tfMsg("msg_a", "Hello"), tfMsg("msg_b", "Bye"))},
	} {
		events := ikRead(t, c.stream)
		joined := map[string]string{}
		for _, ev := range events {
			if ev.Type == llmprovider.EventTextDelta {
				if ev.ItemKey == "" {
					t.Errorf("%s: the delta %q has no key", c.name, ev.Text)
				}
				joined[ev.ItemKey] += ev.Text
			}
		}
		texts, keys := ikMessages(events)
		seen := map[string]bool{}
		for i, key := range keys {
			if key == "" || seen[key] || joined[key] != texts[i] {
				t.Errorf("%s: message %q has the key %q, whose deltas join to %q; want its own key, its deltas'",
					c.name, texts[i], key, joined[key])
			}
			seen[key] = true
		}
		if shown := shown0097(events); shown != nil {
			t.Errorf("%s: gobble's check shows %q; want nothing", c.name, shown)
		}
	}
}

// TestItemKey_DeltaID_0097 (IK27): a delta's item_id is read as JSON. One
// with a JSON unicode escape is decoded, so it matches its item's plain id
// under clause 1. "item_id":null is no id: two messages, each announced with no id at its
// output_index, each with a delta whose item_id is null, each delivered with
// no id, have a key each, which their deltas carry.
func TestItemKey_DeltaID_0097(t *testing.T) {
	// The delta's item_id spells the underscore of msg_a as a JSON unicode
	// escape, built here so that the escape is in the stream.
	escapedID := "msg" + "\\" + "u005f" + "a"
	escaped := tfCreated + tfAdded(0, tfMsg("msg_a", "")) +
		tfEvent("response.output_text.delta", `,"item_id":"`+escapedID+`","content_index":0,"delta":"Hello"`) +
		tfDone(0, tfMsg("msg_a", "Hello")) + tfCompleted(tfMsg("msg_a", "Hello"))
	nullDelta := func(index int, text string) string {
		return tfEvent("response.output_text.delta",
			fmt.Sprintf(`,"item_id":null,"output_index":%d,"content_index":0,"delta":"%s"`, index, text))
	}
	null := tfCreated + tfAdded(0, tfMsg("", "")) + nullDelta(0, "Hello") + tfDone(0, tfMsg("", "Hello")) +
		tfAdded(1, tfMsg("", "")) + nullDelta(1, "Bye") + tfDone(1, tfMsg("", "Bye")) +
		tfCompleted(tfMsg("", "Hello"), tfMsg("", "Bye"))
	for _, c := range []struct {
		name, stream string
		messages     int
	}{{"an escaped item_id", escaped, 1}, {"a null item_id", null, 2}} {
		events := ikRead(t, c.stream)
		texts, keys := ikMessages(events)
		deltas := ikDeltaKeys(events)
		if len(keys) != c.messages || len(deltas) != c.messages {
			t.Fatalf("%s: %d message items, %d deltas; want %d of each", c.name, len(keys), len(deltas), c.messages)
		}
		for i := range keys {
			if keys[i] == "" || deltas[i] != keys[i] || i > 0 && keys[i] == keys[0] {
				t.Errorf("%s: message %q has the key %q, its delta %q; want one key of its own", c.name, texts[i], keys[i],
					deltas[i])
			}
		}
	}
}

// TestItemKey_Probe_0097 (IK10): gobble's probe. Message 1 streamed "Done.
// One." with its .done; message 2, "One.", came only in the terminal
// response. The deltas and message 1's item share a non-empty key; message
// 2's item has another, which no delta carried, so gobble's check shows "One."
// alone.
func TestItemKey_Probe_0097(t *testing.T) {
	stream := tfCreated + tfAdded(0, tfMsg("msg_1", "")) + ikDelta("msg_1", 0, "Done.") + ikDelta("msg_1", 0, " One.") +
		tfDone(0, tfMsg("msg_1", "Done. One.")) + tfCompleted(tfMsg("msg_1", "Done. One."), tfMsg("msg_2", "One."))
	events := ikRead(t, stream)
	texts, keys := ikMessages(events)
	if !reflect.DeepEqual(texts, []string{"Done. One.", "One."}) {
		t.Fatalf("message items %q; want message 1 then message 2", texts)
	}
	ikAllKey(t, "the probe", "text delta", ikDeltaKeys(events), keys[0])
	if keys[1] == "" || keys[1] == keys[0] {
		t.Errorf("message 2's key %q, message 1's %q; want a non-empty key of its own", keys[1], keys[0])
	}
	if shown := shown0097(events); !reflect.DeepEqual(shown, []string{"One."}) {
		t.Errorf("gobble's check shows %q; want [One.]", shown)
	}
}

// TestItemKey_M1_0097 (IK11): 0092's M1. An output_item.added with an id,
// deltas with output_index only, no .done, the message only in the terminal:
// the taken item carries the deltas' key, and gobble's check shows nothing
// more.
func TestItemKey_M1_0097(t *testing.T) {
	events := ikRead(t, m1())
	texts, keys := ikMessages(events)
	if !reflect.DeepEqual(texts, []string{"Hello"}) {
		t.Fatalf("message items %q; want the taken one, Hello", texts)
	}
	ikAllKey(t, "M1", "text delta", ikDeltaKeys(events), keys[0])
	if shown := shown0097(events); shown != nil {
		t.Errorf("M1: gobble's check shows %q; want nothing", shown)
	}
}

// TestItemKey_S13_0097 (IK12): gobble's S13 shape. Message A's deltas and no
// .done; message B's deltas and .done; A taken from the terminal after B.
// A's taken item carries A's delta key, and B's item B's; gobble's check
// shows nothing more. A second case names A by nothing: it is announced with
// no id and no output_index, and its deltas carry neither (0097-MADR
// Amendment 3), so its taken item adopts the key its announcement made.
func TestItemKey_S13_0097(t *testing.T) {
	addedBare := tfEvent("response.output_item.added", `,"item":`+tfMsg("", ""))
	for _, c := range []struct {
		name, a string
	}{
		{"S13", tfAdded(0, tfMsg("msg_a", "")) + ikDelta("msg_a", 0, "Hel") + ikDelta("msg_a", 0, "lo")},
		{"S13, A named by nothing", addedBare + ikDelta("", -1, "Hel") + ikDelta("", -1, "lo")},
	} {
		stream := tfCreated + c.a +
			tfAdded(1, tfMsg("msg_b", "")) + ikDelta("msg_b", 1, "Bye") + tfDone(1, tfMsg("msg_b", "Bye")) +
			tfCompleted(tfMsg("msg_a", "Hello"), tfMsg("msg_b", "Bye"))
		events := ikRead(t, stream)
		texts, keys := ikMessages(events)
		if !reflect.DeepEqual(texts, []string{"Bye", "Hello"}) {
			t.Fatalf("%s: message items %q; want B's .done, then A taken", c.name, texts)
		}
		deltas := ikDeltaKeys(events)
		if len(deltas) != 3 {
			t.Fatalf("%s: %d text deltas; want 3", c.name, len(deltas))
		}
		ikAllKey(t, c.name+", A", "text delta", deltas[:2], keys[1])
		ikAllKey(t, c.name+", B", "text delta", deltas[2:], keys[0])
		if keys[0] == keys[1] {
			t.Errorf("%s: A and B share the key %q; want one each", c.name, keys[0])
		}
		if shown := shown0097(events); shown != nil {
			t.Errorf("%s: gobble's check shows %q; want nothing", c.name, shown)
		}
	}
}

// allocStream0097 is a stream of n text deltas to one message item, each
// carrying its item_id and output_index, as a recorded ChatGPT delta does.
func allocStream0097(n int) string {
	var b strings.Builder
	b.WriteString(tfCreated)
	b.WriteString(tfAdded(0, tfMsg("msg_1", "")))
	for range n {
		b.WriteString(ikDelta("msg_1", 0, "x"))
	}
	b.WriteString(tfDone(0, tfMsg("msg_1", strings.Repeat("x", n))))
	b.WriteString(tfCompleted(tfMsg("msg_1", strings.Repeat("x", n))))
	return b.String()
}

// TestItemKey_NoAllocPerDelta_0097 (IK19, with the bounds 0097-MADR
// Amendment 2 sets): a key is made once per item and reused, so a delta adds
// no allocation for its key: the difference in allocations between 1,000
// deltas and 10 is at most allocBound0097, 10 in a plain build and 1,500 with
// the race detector, which allocates about once a delta of its own. Measured
// (0097-PLAN, deviation 1): the base 992 plain and 1,996 under -race; the
// build 2 and 975 to 1,017; a key made on every delta (P19) 992 and 1,963 to
// 1,992. The deltas still carry their item's key.
func TestItemKey_NoAllocPerDelta_0097(t *testing.T) {
	events := ikRead(t, allocStream0097(10))
	_, keys := ikMessages(events)
	if len(keys) != 1 {
		t.Fatalf("%d message items; want 1", len(keys))
	}
	ikAllKey(t, "10 deltas", "text delta", ikDeltaKeys(events), keys[0])
	allocs := func(n int) float64 {
		stream := allocStream0097(n)
		return testing.AllocsPerRun(20, func() {
			_ = Events("p", strings.NewReader(stream), func(llmprovider.Event) bool { return true })
		})
	}
	a10, a1000 := allocs(10), allocs(1000)
	if diff := a1000 - a10; diff > allocBound0097 {
		t.Errorf("allocations: %v for 10 deltas, %v for 1,000, a difference of %v; want at most %d",
			a10, a1000, diff, allocBound0097)
	}
}
