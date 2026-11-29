package llmprovider

import (
	"context"
	"fmt"
	"iter"
	"strconv"
)

// EventType names what an Event carries. It is a string, safe for
// concurrent use.
type EventType string

const (
	// EventTextDelta carries output text in Event.Text, and in Event.ItemKey
	// the key of the message item the text belongs to (0097-MADR D2).
	EventTextDelta EventType = "text_delta"
	// EventReasoningDelta carries reasoning text in Event.Text.
	EventReasoningDelta EventType = "reasoning_delta"
	// EventItem carries one finished output item in Event.Item; for a
	// MessageItem, Event.ItemKey is the key its text deltas carried
	// (0097-MADR D2).
	EventItem EventType = "item"
	// EventDone carries the whole response in Event.Response. It is the last
	// event of a stream that succeeds.
	EventDone EventType = "done"
)

// Event is one step of a streamed response (0015-MADR D4). Code that switches
// on Type has a default case: new types may be added. It is safe for
// concurrent use only while no goroutine changes it.
type Event struct {
	Type     EventType
	Text     string
	Item     Item
	Response *Response
	// ItemKey ties a text delta to the message item it builds (0097-MADR D1,
	// D2). Within one stream, on every built-in provider and on Stream's
	// Generate fallback, each EventTextDelta carries the non-empty key of the
	// message item its text belongs to, and the EventItem that yields that
	// MessageItem carries the same key; two message items of one stream carry
	// different keys unless the service gave both one id. A MessageItem whose
	// key no text delta of the stream carried is one whose text no delta
	// showed, such as a message a Responses stream recovered from its terminal
	// response (0092-MADR D1). The stated exceptions are streams no measured
	// service sends (0097-MADR IK17, IK18, IK23, IK24): text that reaches an
	// item with no delta inside a keyed item; two items the service gave one
	// id; on Responses, a message some of whose events, a delta or its
	// output_item.added, name it by id alone and others by output_index
	// alone, and past 4,096 items any event with an id and no index; and on
	// Responses, messages that name neither id nor index whose items come out
	// of the order they were announced in, or whose deltas come after a later
	// such message is announced, or two such messages with no
	// output_item.added whose deltas interleave, where the second's deltas
	// take the first's key until the first's item is delivered. The key is
	// opaque: compare
	// keys for equality, and do not parse them. It is not stable across
	// streams, a resend or a retry, and it is not the service's id as sent.
	// On every other event, reasoning deltas and calls included, it is empty.
	ItemKey string
}

// Streamer is implemented by a provider that streams natively. An
// implementation must be safe for concurrent use, as the Provider that has it
// is.
type Streamer interface {
	Stream(ctx context.Context, req *Request) iter.Seq2[Event, error]
}

// Stream streams req from p, for every provider (0015-MADR D4). It uses p's
// own Streamer when there is one. Otherwise it runs Generate and emits its
// result: a delta for each message and reasoning item, then each item, then
// EventDone; a message's delta and its item carry one ItemKey, made from the
// message's place in the response's output (0097-MADR D3). A failure is
// yielded once, with a zero Event, and ends the
// stream. Only EventDone carries a Response, and it comes last: the deltas
// and items a native stream yielded before a failure are not a response, and
// a caller that showed them shows them as incomplete (0031-MADR D4).
func Stream(ctx context.Context, p Provider, req *Request) iter.Seq2[Event, error] {
	if s, ok := p.(Streamer); ok {
		return s.Stream(ctx, req)
	}
	return func(yield func(Event, error) bool) {
		resp, err := p.Generate(ctx, req)
		if err == nil && resp == nil {
			err = fmt.Errorf("%w: %s returned no response", ErrIncomplete, p.ID())
		}
		if err != nil {
			yield(Event{}, err)
			return
		}
		for _, ev := range responseEvents(resp) {
			if !yield(ev, nil) {
				return
			}
		}
	}
}

// responseEvents is the event sequence for a response generated whole. A
// message's delta and its item carry the key out:<n>, n its place in the
// output (0097-MADR D3, IK8).
func responseEvents(resp *Response) []Event {
	events := make([]Event, 0, 2*len(resp.Output)+1)
	for i, item := range resp.Output {
		key := ""
		switch it := item.(type) {
		case MessageItem:
			key = "out:" + strconv.Itoa(i)
			events = append(events, Event{Type: EventTextDelta, Text: it.Text, ItemKey: key})
		case ReasoningItem:
			// Reasoning held only in encrypted form has no text to stream
			// (0020-MADR F24); it still arrives as an item.
			if it.Text != "" {
				events = append(events, Event{Type: EventReasoningDelta, Text: it.Text})
			}
		default:
			// Calls and call outputs arrive only as items.
		}
		events = append(events, Event{Type: EventItem, Item: item, ItemKey: key})
	}
	return append(events, Event{Type: EventDone, Response: resp})
}
