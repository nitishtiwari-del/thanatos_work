package yaml

import (
	"math/big"
	"strings"
	"testing"
)

// compareCorpusEvents is test_emitter's _compare_events.
func compareCorpusEvents(t *testing.T, name string, events1, events2 []*Event) bool {
	t.Helper()
	if len(events1) != len(events2) {
		t.Errorf("%s: %d events vs %d", name, len(events1), len(events2))
		return false
	}
	for i := range events1 {
		e1, e2 := events1[i], events2[i]
		if e1.Kind != e2.Kind {
			t.Errorf("%s: event %d is %s, want %s", name, i, e1.Kind, e2.Kind)
			return false
		}
		switch e1.Kind {
		case AliasEvent, ScalarEvent, SequenceStartEvent, MappingStartEvent:
			if !strEqPtr(e1.Anchor, e2.Anchor) {
				t.Errorf("%s: event %d anchor %v, want %v", name, i, e1.Anchor, e2.Anchor)
				return false
			}
		}
		switch e1.Kind {
		case SequenceStartEvent, MappingStartEvent:
			if !strEqPtr(e1.Tag, e2.Tag) {
				t.Errorf("%s: event %d tag %v, want %v", name, i, e1.Tag, e2.Tag)
				return false
			}
		case ScalarEvent:
			if !e1.Implicit[0] && !e1.Implicit[1] && !e2.Implicit[0] && !e2.Implicit[1] {
				if !strEqPtr(e1.Tag, e2.Tag) {
					t.Errorf("%s: event %d tag %v, want %v", name, i, e1.Tag, e2.Tag)
					return false
				}
			}
			if e1.Value != e2.Value {
				t.Errorf("%s: event %d value %q, want %q", name, i, e1.Value, e2.Value)
				return false
			}
		}
	}
	return true
}

func strEqPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// TestCorpusEmitData emits the corpus's events and re-parses the output.
func TestCorpusEmitData(t *testing.T) {
	files := fixturesOf(".data")
	if len(files) == 0 {
		t.Fatal("no data fixtures")
	}
	emitted := 0
	for base, data := range files {
		events, parseErr := Parse([]byte(data))
		if parseErr != nil {
			continue
		}
		text, emitErr := Emit(events, NewDumpOptions())
		if emitErr != nil {
			t.Errorf("%s: emit error: %v", base, emitErr)
			continue
		}
		newEvents, parseErr := Parse(text)
		if parseErr != nil {
			t.Errorf("%s: the emitted text does not parse: %v", base, parseErr)
			continue
		}
		emitted++
		compareCorpusEvents(t, base+".data", events, newEvents)
	}
	if emitted == 0 {
		t.Error("no document emitted")
	}
}

// TestCorpusEmitCanonical emits the canonical forms, plainly and canonically.
func TestCorpusEmitCanonical(t *testing.T) {
	files := fixturesOf(".canonical")
	if len(files) == 0 {
		t.Fatal("no canonical fixtures")
	}
	emitted := 0
	for base, canon := range files {
		events, parseErr := Parse([]byte(canon))
		if parseErr != nil {
			continue
		}
		for _, canonical := range []bool{false, true} {
			opts := NewDumpOptions()
			opts.Canonical = canonical
			text, emitErr := Emit(events, opts)
			if emitErr != nil {
				t.Errorf("%s: emit error: %v", base, emitErr)
				continue
			}
			newEvents, parseErr := Parse(text)
			if parseErr != nil {
				t.Errorf("%s: the emitted text does not parse: %v", base, parseErr)
				continue
			}
			emitted++
			compareCorpusEvents(t, base+".canonical", events, newEvents)
		}
	}
	if emitted == 0 {
		t.Error("no canonical document emitted")
	}
}

// TestCorpusEmitStyles emits the corpus with every style and flow combination.
func TestCorpusEmitStyles(t *testing.T) {
	files := fixturesOf(".data")
	if len(files) == 0 {
		t.Fatal("no data fixtures")
	}
	emitted := 0
	for base, data := range files {
		for _, flowStyle := range []bool{false, true} {
			for _, style := range []string{"|", ">", "\"", "'", ""} {
				events, parseErr := Parse([]byte(data))
				if parseErr != nil {
					continue
				}
				styled := make([]*Event, len(events))
				for i, event := range events {
					if event.Kind == ScalarEvent {
						styled[i] = &Event{Kind: event.Kind, Anchor: event.Anchor,
							Tag: event.Tag, Implicit: event.Implicit, Value: event.Value,
							Style: style, StartMark: event.StartMark, EndMark: event.EndMark}
					} else if event.Kind == SequenceStartEvent || event.Kind == MappingStartEvent {
						styled[i] = &Event{Kind: event.Kind, Anchor: event.Anchor,
							Tag: event.Tag, Implicit: event.Implicit, FlowStyle: &flowStyle,
							StartMark: event.StartMark, EndMark: event.EndMark}
					} else {
						styled[i] = event
					}
				}
				text, emitErr := Emit(styled, NewDumpOptions())
				if emitErr != nil {
					t.Errorf("%s: emit error (flow=%v style=%q): %v", base, flowStyle, style, emitErr)
					continue
				}
				newEvents, parseErr := Parse(text)
				if parseErr != nil {
					t.Errorf("%s: the emitted text does not parse (flow=%v style=%q): %v",
						base, flowStyle, style, parseErr)
					continue
				}
				emitted++
				compareCorpusEvents(t, base+".data", styled, newEvents)
			}
		}
	}
	if emitted == 0 {
		t.Error("no document emitted")
	}
}

// eventFromNode builds an event the way the original's test loader does from a
// node of an event document.
func eventFromNode(t *testing.T, node *Node) *Event {
	t.Helper()
	className := strings.TrimLeft(node.Tag, "!") + "Event"
	event := &Event{Kind: className}
	get := func(key string) (any, bool) {
		for _, pair := range node.Pairs {
			if pair[0].Value == key {
				return scalarValueOf(pair[1]), true
			}
		}
		return nil, false
	}
	strOf := func(v any) *string {
		switch x := v.(type) {
		case string:
			return &x
		case nil:
			return nil
		}
		t.Fatalf("expected a string, got %v", v)
		return nil
	}
	switch className {
	case AliasEvent:
		if anchor, ok := get("anchor"); ok {
			event.Anchor = strOf(anchor)
		} else {
			event.Anchor = nil
		}
	case ScalarEvent:
		if anchor, ok := get("anchor"); ok {
			event.Anchor = strOf(anchor)
		} else {
			event.Anchor = nil
		}
		if tag, ok := get("tag"); ok {
			event.Tag = strOf(tag)
		} else {
			event.Tag = nil
		}
		if implicit, ok := get("implicit"); ok {
			event.Implicit = implicitOf(t, implicit)
		} else {
			event.Implicit = [2]bool{false, true}
		}
		if value, ok := get("value"); ok {
			event.Value, _ = value.(string)
		} else {
			event.Value = ""
		}
	case SequenceStartEvent, MappingStartEvent:
		if anchor, ok := get("anchor"); ok {
			event.Anchor = strOf(anchor)
		} else {
			event.Anchor = nil
		}
		if tag, ok := get("tag"); ok {
			event.Tag = strOf(tag)
		} else {
			event.Tag = nil
		}
		if implicit, ok := get("implicit"); ok {
			event.Implicit = implicitOf(t, implicit)
		} else {
			event.Implicit = [2]bool{true, false}
		}
		if flowStyle, ok := get("flow_style"); ok {
			if b, isBool := flowStyle.(bool); isBool {
				event.FlowStyle = &b
			}
		}
	case DocumentStartEvent:
		if version, ok := get("version"); ok {
			event.Version = tupleOf(t, version)
		}
		if tags, ok := get("tags"); ok {
			event.Tags = tagsOf(t, tags)
		}
		if explicit, ok := get("explicit"); ok {
			event.Explicit, _ = explicit.(bool)
		}
	case StreamStartEvent:
		if encoding, ok := get("encoding"); ok {
			event.Encoding = strOf(encoding)
		}
	}
	return event
}

// scalarValueOf turns a node of an event document into the value the original's
// test loader hands the event class: a plain scalar resolves as the safe
// resolver would, a quoted one stays a string.
func scalarValueOf(node *Node) any {
	switch node.Kind {
	case ScalarNode:
		if node.Style == "" {
			if node.Value == "true" {
				return true
			}
			if node.Value == "false" {
				return false
			}
			if n, err := pyIntFromString(node.Value, 10); err == nil {
				return n
			}
		}
		return node.Value
	case SequenceNode:
		items := make([]any, 0, len(node.Items))
		for _, item := range node.Items {
			items = append(items, scalarValueOf(item))
		}
		return &List{Items: items}
	case MappingNode:
		d := NewDict()
		for _, pair := range node.Pairs {
			_ = d.Set(scalarValueOf(pair[0]), scalarValueOf(pair[1]))
		}
		return d
	}
	return nil
}

func implicitOf(t *testing.T, v any) [2]bool {
	t.Helper()
	// A scalar event takes a pair, a collection start a single flag.
	switch x := v.(type) {
	case bool:
		return [2]bool{x, false}
	case *List:
		var flags [2]bool
		for i, item := range x.Items {
			if i < 2 {
				flags[i], _ = item.(bool)
			}
		}
		return flags
	}
	t.Fatalf("expected implicit flags, got %v", v)
	return [2]bool{}
}

func tupleOf(t *testing.T, v any) *Tuple {
	t.Helper()
	items, ok := v.(*List)
	if !ok {
		t.Fatalf("expected a sequence, got %v", v)
		return nil
	}
	values := make([]any, 0, len(items.Items))
	for _, item := range items.Items {
		n, ok := item.(*big.Int)
		if !ok {
			t.Fatalf("expected an integer, got %v", item)
			return nil
		}
		values = append(values, n)
	}
	return &Tuple{Items: values}
}

func tagsOf(t *testing.T, v any) map[string]string {
	t.Helper()
	d, ok := v.(*Dict)
	if !ok {
		t.Fatalf("expected a mapping, got %v", v)
		return nil
	}
	tags := make(map[string]string, d.Len())
	for _, entry := range d.entries {
		key, _ := entry.key.(string)
		value, _ := entry.value.(string)
		tags[key] = value
	}
	return tags
}

// TestCorpusEmitterEvents emits the event documents of the corpus.
func TestCorpusEmitterEvents(t *testing.T) {
	fixtures := fixturesOf(".events")
	if len(fixtures) == 0 {
		t.Fatal("no event fixtures")
	}
	emitted := 0
	for base, text := range fixtures {
		nodes, loadErr := ComposeAll([]byte(text), BaseLoader)
		if loadErr != nil {
			t.Errorf("%s: compose error: %v", base, loadErr)
			continue
		}
		for _, node := range nodes {
			events := eventsFromNodes(t, node)
			out, emitErr := Emit(events, NewDumpOptions())
			if emitErr != nil {
				t.Errorf("%s: emit error: %v", base, emitErr)
				continue
			}
			newEvents, parseErr := Parse(out)
			if parseErr != nil {
				t.Errorf("%s: the emitted text does not parse: %v", base, parseErr)
				continue
			}
			emitted++
			compareCorpusEvents(t, base+".events", events, newEvents)
		}
	}
	if emitted == 0 {
		t.Error("no event document emitted")
	}
}

// TestCorpusEmitterErrors checks that the event documents the original refuses
// to emit are refused here too.
func TestCorpusEmitterErrors(t *testing.T) {
	fixtures := fixturesOf(".emitter-error")
	if len(fixtures) == 0 {
		t.Fatal("no emitter-error fixtures")
	}
	refused := 0
	for base, text := range fixtures {
		nodes, loadErr := ComposeAll([]byte(text), BaseLoader)
		if loadErr != nil {
			t.Errorf("%s: compose error: %v", base, loadErr)
			continue
		}
		for _, node := range nodes {
			events := eventsFromNodes(t, node)
			out, emitErr := Emit(events, NewDumpOptions())
			if emitErr == nil {
				t.Errorf("%s: expected an error, emitted %q", base, out)
				continue
			}
			refused++
		}
	}
	if refused == 0 {
		t.Error("no event stream refused")
	}
}

// eventsFromNodes walks a document of an event stream.
func eventsFromNodes(t *testing.T, node *Node) []*Event {
	t.Helper()
	var events []*Event
	if node.Kind == MappingNode {
		// A document of one event, as the events files hold them.
		return append(events, eventFromNode(t, node))
	}
	for _, item := range node.Items {
		events = append(events, eventFromNode(t, item))
	}
	return events
}
