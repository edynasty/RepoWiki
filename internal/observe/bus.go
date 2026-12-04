package observe

import (
	"sync"
	"sync/atomic"
	"time"
)

// Sink receives ordered, sanitized runtime events.
type Sink interface {
	Handle(ev Event)
}

// SinkFunc adapts a plain function to Sink.
type SinkFunc func(ev Event)

func (f SinkFunc) Handle(ev Event) { f(ev) }

// BusDefaults are stamped onto emitted events when omitted by the caller.
type BusDefaults struct {
	RunID           string
	Executor        string
	RequestedModel  string
	ReasoningEffort string
	Protocol        string
}

type subscriber struct {
	ch            chan Event
	done          chan struct{}
	gap, terminal Event // owned by Emit until ch is closed
	dropped       int
}

// Bus is a concurrency-safe, non-blocking ordered event dispatcher.
// Every Emit atomically assigns a strictly increasing Sequence number,
// sanitizes the event, and dispatches asynchronously to bounded subscriber
// queues so slow terminals or disks never stall model execution.
type Bus struct {
	mu        sync.Mutex
	defaults  BusDefaults
	seq       uint64
	subs      []*subscriber
	sealed    bool
	closeDone chan struct{}
	drained   bool
	closed    bool
	dropped   atomic.Uint64
	bufSize   int
}

// NewBus creates an event bus with default metadata and a bounded per-sink
// buffer (default 4096 events).
func NewBus(defaults BusDefaults) *Bus {
	return &Bus{
		defaults: defaults,
		bufSize:  4096,
	}
}

// SetDefaults updates non-empty fields on the bus defaults (for example, once
// an observed model or run ID is resolved).
func (b *Bus) SetDefaults(d BusDefaults) {
	if b == nil {
		return
	}
	b.mu.Lock()
	if d.RunID != "" {
		b.defaults.RunID = d.RunID
	}
	if d.Executor != "" {
		b.defaults.Executor = d.Executor
	}
	if d.RequestedModel != "" {
		b.defaults.RequestedModel = d.RequestedModel
	}
	if d.ReasoningEffort != "" {
		b.defaults.ReasoningEffort = d.ReasoningEffort
	}
	if d.Protocol != "" {
		b.defaults.Protocol = d.Protocol
	}
	b.mu.Unlock()
}

// Subscribe attaches a sink that receives events in strict sequence order on
// its own drain goroutine.
func (b *Bus) Subscribe(sink Sink) { b.subscribe(sink, nil) }

// Record hands a writer to the bus. The drain goroutine closes it before
// returning a receipt; other subscribers cannot delay that receipt.
func (b *Bus) Record(w *EventWriter) <-chan EvidenceReceipt {
	done := make(chan EvidenceReceipt, 1)
	if !b.subscribe(w, func(dropped int) { done <- w.finish(dropped) }) {
		done <- w.finish(0)
	}
	return done
}

func (b *Bus) subscribe(sink Sink, finish func(int)) bool {
	if b == nil || sink == nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || b.sealed {
		return false
	}
	sub := &subscriber{ch: make(chan Event, b.bufSize), done: make(chan struct{})}
	b.subs = append(b.subs, sub)
	go func() {
		defer close(sub.done)
		for ev := range sub.ch {
			sink.Handle(ev)
		}
		if sub.dropped > 0 {
			sub.gap.Meta = map[string]any{"dropped_events": sub.dropped}
			sink.Handle(sub.gap)
		}
		if sub.terminal.Type != "" {
			sink.Handle(sub.terminal)
		}
		if finish != nil {
			finish(sub.dropped)
		}
	}()
	return true
}

// Emit assigns the next sequence number, stamps defaults and timestamp,
// redacts sensitive data, and enqueues the event without blocking callers.
func (b *Bus) Emit(ev Event) Event {
	if b == nil {
		return ev
	}
	b.mu.Lock()
	if b.closed || b.sealed {
		b.mu.Unlock()
		return ev
	}
	b.sealed = IsRunTerminal(ev.Type)
	b.seq++
	ev.SchemaVersion = SchemaVersion
	ev.Sequence = b.seq
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	if ev.RunID == "" {
		ev.RunID = b.defaults.RunID
	}
	if ev.Executor == "" {
		ev.Executor = b.defaults.Executor
	}
	if ev.RequestedModel == "" {
		ev.RequestedModel = b.defaults.RequestedModel
	}
	if ev.ReasoningEffort == "" {
		ev.ReasoningEffort = b.defaults.ReasoningEffort
	}
	if ev.Protocol == "" {
		ev.Protocol = b.defaults.Protocol
	}
	ev = SanitizeEvent(ev)
	for _, sub := range b.subs {
		if sub.dropped == 0 && sub.terminal.Type == "" {
			select {
			case sub.ch <- ev:
				continue
			default:
			}
		}
		if IsRunTerminal(ev.Type) {
			sub.terminal = ev
			continue
		}
		if sub.dropped == 0 {
			sub.gap = Event{SchemaVersion: SchemaVersion, Sequence: ev.Sequence, RunID: ev.RunID, Timestamp: ev.Timestamp, Type: EventLogGap, Status: "incomplete"}
		}
		sub.dropped++
		b.dropped.Add(1)
	}
	b.mu.Unlock()
	return ev
}

// Dropped returns the count of events dropped because a subscriber queue was full.
func (b *Bus) Dropped() uint64 {
	if b == nil {
		return 0
	}
	return b.dropped.Load()
}

// Close seals the queue and allows a bounded drain. A stalled live writer
// cannot hold the run indefinitely; each sink still owns its eventual close.
func (b *Bus) Close() bool {
	if b == nil {
		return true
	}
	b.mu.Lock()
	if b.closed {
		done := b.closeDone
		b.mu.Unlock()
		<-done
		return b.drained
	}
	b.closed = true
	b.closeDone = make(chan struct{})
	subs := b.subs
	for _, sub := range subs {
		close(sub.ch)
	}
	b.mu.Unlock()
	defer close(b.closeDone)
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for _, sub := range subs {
		select {
		case <-sub.done:
		case <-timer.C:
			return false
		}
	}
	b.drained = true
	return true
}
