package providers

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// 0097-PLAN Phase 1 (0097-MADR D2, D3, IK4 to IK7, IK9, IK14, IK15): on
// every wire, each text delta and the EventItem of the message item it
// builds carry one non-empty ItemKey, two message items carry two keys, and
// every other event carries none. Each route streams reasoning, text, a call
// and text, through its provider, so through its wrappers. Each route is
// built as 0088's cross-wire routes are (cutRoutes), with a caller's
// WithMaxTokens(8192), so its Stream is the wire's own stream reader. Every
// stream is this file's own; none is a recorded one. Each stream also holds
// an item that makes a message item's place in the output differ from the
// place the wire names it by, where the wire names one: Messages' empty text
// block, Interactions' thought step with no summary, generateContent's text
// streamed in two parts that join.

// ikSSE writes v as one server-sent event, named by kind when it is not "".
func ikSSE(b *strings.Builder, kind string, v any) {
	if kind != "" {
		b.WriteString("event: " + kind + "\n")
	}
	b.WriteString("data: " + js(v) + "\n\n")
}

// ikChatStream: reasoning, text A in two chunks, a call, text B; one message,
// A1A2B, as Chat Completions makes one.
func ikChatStream() string {
	var b strings.Builder
	chunk := func(delta map[string]any, finish any) {
		ikSSE(&b, "", map[string]any{"id": "c", "model": "m",
			"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}}})
	}
	chunk(map[string]any{"reasoning": "r"}, nil)
	chunk(map[string]any{"content": "A1"}, nil)
	chunk(map[string]any{"content": "A2"}, nil)
	chunk(map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": "call_1", "type": "function",
		"function": map[string]any{"name": "f", "arguments": `{"x":1}`}}}}, nil)
	chunk(map[string]any{"content": "B"}, nil)
	chunk(map[string]any{}, "tool_calls")
	ikSSE(&b, "", map[string]any{"id": "c", "model": "m", "choices": []any{},
		"usage": map[string]any{"prompt_tokens": 3, "completion_tokens": 2}})
	b.WriteString("data: [DONE]\n\n")
	return b.String()
}

// ikMessagesStream: an empty text block (no item), text A in two deltas,
// thinking, a call, and text B never stopped (0095-MADR FU01).
func ikMessagesStream() string {
	var b strings.Builder
	ev := func(v map[string]any) { ikSSE(&b, v["type"].(string), v) }
	ev(map[string]any{"type": "message_start", "message": map[string]any{"model": "claude-sonnet-5",
		"usage": map[string]any{"input_tokens": 3}}})
	start := func(i int, block map[string]any) {
		ev(map[string]any{"type": "content_block_start", "index": i, "content_block": block})
	}
	delta := func(i int, d map[string]any) {
		ev(map[string]any{"type": "content_block_delta", "index": i, "delta": d})
	}
	stop := func(i int) { ev(map[string]any{"type": "content_block_stop", "index": i}) }
	start(0, map[string]any{"type": "text", "text": ""})
	stop(0)
	start(1, map[string]any{"type": "text", "text": ""})
	delta(1, map[string]any{"type": "text_delta", "text": "A1"})
	delta(1, map[string]any{"type": "text_delta", "text": "A2"})
	stop(1)
	start(2, map[string]any{"type": "thinking", "thinking": ""})
	delta(2, map[string]any{"type": "thinking_delta", "thinking": "r"})
	delta(2, map[string]any{"type": "signature_delta", "signature": "sig"})
	stop(2)
	start(3, map[string]any{"type": "tool_use", "id": "toolu_1", "name": "f", "input": map[string]any{}})
	delta(3, map[string]any{"type": "input_json_delta", "partial_json": `{"x":1}`})
	stop(3)
	start(4, map[string]any{"type": "text", "text": ""})
	delta(4, map[string]any{"type": "text_delta", "text": "B"})
	ev(map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "end_turn"},
		"usage": map[string]any{"output_tokens": 2}})
	ev(map[string]any{"type": "message_stop"})
	return b.String()
}

// ikGCStream: a thought, text A in two parts that join, a call, text B.
func ikGCStream() string {
	var b strings.Builder
	part := func(p map[string]any) {
		ikSSE(&b, "", map[string]any{"candidates": []any{map[string]any{
			"content": map[string]any{"role": "model", "parts": []any{p}}}}})
	}
	part(map[string]any{"text": "r", "thought": true})
	part(map[string]any{"text": "A1"})
	part(map[string]any{"text": "A2"})
	part(map[string]any{"functionCall": map[string]any{"id": "c1", "name": "f", "args": map[string]any{"x": 1}}})
	part(map[string]any{"text": "B"})
	ikSSE(&b, "", map[string]any{"modelVersion": "gemini-3.7-flash",
		"usageMetadata": map[string]any{"promptTokenCount": 3, "candidatesTokenCount": 2},
		"candidates":    []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"role": "model", "parts": []any{}}}}})
	return b.String()
}

// ikInteractionsStream: a thought with no summary (no item), text A in two
// deltas, a call, a thought with a summary, text B.
func ikInteractionsStream() string {
	var b strings.Builder
	ev := func(kind string, fields map[string]any) {
		fields["event_type"] = kind
		ikSSE(&b, kind, fields)
	}
	ev("interaction.created", map[string]any{"interaction": map[string]any{"id": "int_1", "model": "gemini-3.7-flash"}})
	ev("step.start", map[string]any{"index": 0, "step": map[string]any{"type": "thought"}})
	ev("step.delta", map[string]any{"index": 0, "delta": map[string]any{"type": "thought_signature", "signature": "sig"}})
	ev("step.start", map[string]any{"index": 1, "step": map[string]any{"type": "model_output"}})
	ev("step.delta", map[string]any{"index": 1, "delta": map[string]any{"type": "text", "text": "A1"}})
	ev("step.delta", map[string]any{"index": 1, "delta": map[string]any{"type": "text", "text": "A2"}})
	ev("step.start", map[string]any{"index": 2, "step": map[string]any{"type": "function_call", "id": "c1", "name": "f"}})
	ev("step.delta", map[string]any{"index": 2, "delta": map[string]any{"type": "arguments_delta", "arguments": `{"x":1}`}})
	ev("step.start", map[string]any{"index": 3, "step": map[string]any{"type": "thought",
		"summary": []any{map[string]any{"type": "text", "text": "r"}}}})
	ev("step.start", map[string]any{"index": 4, "step": map[string]any{"type": "model_output"}})
	ev("step.delta", map[string]any{"index": 4, "delta": map[string]any{"type": "text", "text": "B"}})
	ev("interaction.completed", map[string]any{"interaction": map[string]any{"id": "int_1", "model": "gemini-3.7-flash",
		"status": "completed", "usage": interactionUsageJSON}})
	return b.String()
}

// ikResponsesStream: reasoning, message A in two deltas, a call, message B,
// each with its output_item.added and .done; the deltas name their item by
// item_id and output_index, as a recorded ChatGPT delta does.
func ikResponsesStream() string {
	var b strings.Builder
	ev := func(v map[string]any) { ikSSE(&b, v["type"].(string), v) }
	reasoning := map[string]any{"id": "rs_1", "type": "reasoning", "summary": []any{map[string]any{"type": "summary_text", "text": "r"}}}
	msg := func(id, text string) map[string]any {
		return map[string]any{"id": id, "type": "message", "role": "assistant", "status": "completed",
			"content": []any{map[string]any{"type": "output_text", "text": text}}}
	}
	call := map[string]any{"id": "fc_1", "type": "function_call", "status": "completed", "call_id": "call_1", "name": "f",
		"arguments": `{"x":1}`}
	text := func(id string, index int, delta string) {
		ev(map[string]any{"type": "response.output_text.delta", "item_id": id, "output_index": index, "content_index": 0, "delta": delta})
	}
	ev(map[string]any{"type": "response.created", "response": map[string]any{"id": "resp_1", "model": "gpt-5"}})
	ev(map[string]any{"type": "response.output_item.added", "output_index": 0, "item": reasoning})
	ev(map[string]any{"type": "response.reasoning_summary_text.delta", "item_id": "rs_1", "output_index": 0, "delta": "r"})
	ev(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": reasoning})
	ev(map[string]any{"type": "response.output_item.added", "output_index": 1, "item": msg("msg_a", "")})
	text("msg_a", 1, "A1")
	text("msg_a", 1, "A2")
	ev(map[string]any{"type": "response.output_item.done", "output_index": 1, "item": msg("msg_a", "A1A2")})
	ev(map[string]any{"type": "response.output_item.added", "output_index": 2, "item": call})
	ev(map[string]any{"type": "response.output_item.done", "output_index": 2, "item": call})
	ev(map[string]any{"type": "response.output_item.added", "output_index": 3, "item": msg("msg_b", "")})
	text("msg_b", 3, "B")
	ev(map[string]any{"type": "response.output_item.done", "output_index": 3, "item": msg("msg_b", "B")})
	ev(map[string]any{"type": "response.completed", "response": map[string]any{"id": "resp_1", "model": "gpt-5",
		"status": "completed", "output": []any{reasoning, msg("msg_a", "A1A2"), call, msg("msg_b", "B")},
		"usage": responsesUsageJSON}})
	return b.String()
}

// ikRoute is one wire's route, the subtest of its row, its stream, and the
// message items' texts its stream makes.
type ikRoute struct {
	row, wire string
	stream    func() string
	messages  []string
}

// ikRoutes are the five wires, each with the row that decides it.
func ikRoutes() []ikRoute {
	return []ikRoute{
		{"IK5", "chat completions", ikChatStream, []string{"A1A2B"}},
		{"IK4", "messages", ikMessagesStream, []string{"A1A2", "B"}},
		{"IK6", "generatecontent", ikGCStream, []string{"A1A2", "B"}},
		{"IK7", "interactions", ikInteractionsStream, []string{"A1A2", "B"}},
		{"IK15", "responses", ikResponsesStream, []string{"A1A2", "B"}},
	}
}

// ikProvider is the provider of the cut route named wire, served stream.
func ikProvider(t *testing.T, wire, stream string) llmprovider.Provider {
	t.Helper()
	for _, route := range cutRoutes() {
		if route.name != wire {
			continue
		}
		srv := newCutServer(t, "", stream)
		p, err := New(route.id, append([]llmprovider.Option{llmprovider.WithAPIKey("k"), llmprovider.WithModel(route.model),
			llmprovider.WithBaseURL(srv.URL), llmprovider.WithModelProbes(false),
			llmprovider.WithMaxTokens(8192), testCache(t)}, route.opts...)...)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	t.Fatalf("no route %q", wire)
	return nil
}

// ikStream is p's stream of the request, every event, ending with EventDone.
func ikStream(t *testing.T, p llmprovider.Provider) []llmprovider.Event {
	t.Helper()
	var events []llmprovider.Event
	for ev, err := range llmprovider.Stream(context.Background(), p, overStreamHi()) {
		if err != nil {
			t.Fatalf("%s: %v", p.ID(), err)
		}
		events = append(events, ev)
	}
	if len(events) == 0 || events[len(events)-1].Type != llmprovider.EventDone {
		t.Fatalf("%s: the stream did not end with EventDone", p.ID())
	}
	return events
}

// ikContract is what breaks 0097-MADR D2 in events, whose message items'
// texts are want: a text delta or a message item with no key; a message
// item's text not the join of the deltas that carry its key; two message
// items with one key; a delta whose key no message item carries.
func ikContract(events []llmprovider.Event, want []string) []string {
	var problems, texts []string
	joined := map[string]string{}
	itemKeys := map[string]bool{}
	for i, ev := range events {
		switch ev.Type {
		case llmprovider.EventTextDelta:
			if ev.ItemKey == "" {
				problems = append(problems, fmt.Sprintf("text delta %d (%q) has no key", i, ev.Text))
			}
			joined[ev.ItemKey] += ev.Text
		case llmprovider.EventItem:
			m, ok := ev.Item.(llmprovider.MessageItem)
			if !ok {
				continue
			}
			texts = append(texts, m.Text)
			switch {
			case ev.ItemKey == "":
				problems = append(problems, fmt.Sprintf("message item %q has no key", m.Text))
			case itemKeys[ev.ItemKey]:
				problems = append(problems, fmt.Sprintf("message item %q shares the key %q", m.Text, ev.ItemKey))
			case joined[ev.ItemKey] != m.Text:
				problems = append(problems, fmt.Sprintf("message item %q has the key %q, whose deltas join to %q",
					m.Text, ev.ItemKey, joined[ev.ItemKey]))
			}
			itemKeys[ev.ItemKey] = true
		default:
		}
	}
	if !reflect.DeepEqual(texts, want) {
		problems = append(problems, fmt.Sprintf("message items %q; want %q", texts, want))
	}
	for key := range joined {
		if !itemKeys[key] {
			problems = append(problems, fmt.Sprintf("the deltas' key %q is no message item's", key))
		}
	}
	return problems
}

// ikOthers is each event, other than a text delta and a message item's
// EventItem, that carries a key (0097-MADR IK9).
func ikOthers(events []llmprovider.Event) []string {
	var problems []string
	for i, ev := range events {
		_, message := ev.Item.(llmprovider.MessageItem)
		if ev.Type == llmprovider.EventTextDelta || ev.Type == llmprovider.EventItem && message {
			continue
		}
		if ev.ItemKey != "" {
			problems = append(problems, fmt.Sprintf("event %d (%s, %T) carries the key %q", i, ev.Type, ev.Item, ev.ItemKey))
		}
	}
	return problems
}

// ikSeen is events as type, text and key, for comparison.
func ikSeen(events []llmprovider.Event) []string {
	out := make([]string, 0, len(events))
	for _, ev := range events {
		out = append(out, fmt.Sprintf("%s|%s|%T|%s", ev.Type, ev.Text, ev.Item, ev.ItemKey))
	}
	return out
}

// TestItemKey_Wires_0097 (0097-MADR IK4 to IK7, IK9, IK14, IK15): D2 holds on
// each of the five wires through its provider (IK4 to IK7; IK15 for the
// Responses wire, the fifth); no other event carries a key, reasoning deltas,
// reasoning items and calls included (IK9); and WithStreamRetry passes each
// key through unchanged (IK14).
func TestItemKey_Wires_0097(t *testing.T) {
	runs := map[string][]llmprovider.Event{}
	for _, route := range ikRoutes() {
		runs[route.wire] = ikStream(t, ikProvider(t, route.wire, route.stream()))
	}
	for _, route := range ikRoutes() {
		t.Run(route.row, func(t *testing.T) {
			for _, p := range ikContract(runs[route.wire], route.messages) {
				t.Errorf("%s: %s", route.wire, p)
			}
		})
	}
	t.Run("IK9", func(t *testing.T) {
		for _, route := range ikRoutes() {
			for _, p := range ikOthers(runs[route.wire]) {
				t.Errorf("%s: %s", route.wire, p)
			}
		}
	})
	t.Run("IK14", func(t *testing.T) {
		const wire = "responses"
		var route ikRoute
		for _, r := range ikRoutes() {
			if r.wire == wire {
				route = r
			}
		}
		policy := llmprovider.RetryPolicy{BaseDelay: time.Millisecond, MaxDelay: 10 * time.Millisecond}
		retried := ikStream(t, llmprovider.WithStreamRetry(ikProvider(t, wire, route.stream()), policy, nil))
		if got, want := ikSeen(retried), ikSeen(runs[wire]); !reflect.DeepEqual(got, want) {
			t.Errorf("%s through WithStreamRetry: events %q; want them as the provider yields them, %q", wire, got, want)
		}
		for _, p := range ikContract(retried, route.messages) {
			t.Errorf("%s through WithStreamRetry: %s", wire, p)
		}
	})
}
