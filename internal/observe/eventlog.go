package observe

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"sync"

	"github.com/edynasty/RepoWiki/internal/fsx"
)

const maxEventRecord = 4 << 20

// EventWriter is closed by the recorder after its queue has drained.
type EventWriter struct {
	mu                  sync.Mutex
	f                   *os.File
	written, maxBytes   int64
	truncated, terminal bool
	lastErr             error
}

func (w *EventWriter) Handle(ev Event) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil || w.truncated || w.lastErr != nil {
		return
	}
	data, err := json.Marshal(SanitizeEvent(ev))
	if err != nil {
		w.lastErr = err
		return
	}
	const markerReserve = 256
	if len(data)+1 > maxEventRecord || w.written+int64(len(data)+1)+markerReserve > w.maxBytes {
		w.truncated = true
		data, _ = json.Marshal(Event{SchemaVersion: SchemaVersion, Sequence: ev.Sequence, Timestamp: ev.Timestamp, RunID: ev.RunID, Type: EventLogTruncated, Status: "truncated"})
		if w.written+int64(len(data)+1) > w.maxBytes {
			return
		}
	} else if IsRunTerminal(ev.Type) {
		w.terminal = true
	}
	n, err := w.f.Write(append(data, '\n'))
	w.written += int64(n)
	if err != nil {
		w.lastErr = err
	}
}

func (w *EventWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.f == nil {
		return w.lastErr
	}
	w.lastErr = errors.Join(w.lastErr, w.f.Sync(), w.f.Close())
	w.f = nil
	return w.lastErr
}

func (w *EventWriter) finish(dropped int) EvidenceReceipt {
	err := w.Close()
	r := EvidenceReceipt{Events: "complete", Dropped: dropped, Truncated: w.truncated}
	if dropped != 0 || r.Truncated || !w.terminal || err != nil {
		r.Events = "incomplete"
	}
	if err != nil {
		r.EventError = "events_write_failed"
	} else if !w.terminal && !w.truncated {
		r.EventError = "terminal_event_missing"
	}
	return r
}

type JSONLDiagnostics struct {
	ValidLines         int    `json:"valid_lines"`
	CorruptLines       int    `json:"corrupt_lines,omitempty"`
	CorruptLineNumbers []int  `json:"corrupt_line_numbers,omitempty"`
	Truncated          bool   `json:"truncated,omitempty"`
	MissingEvents      uint64 `json:"missing_events,omitempty"`
	TerminalSeen       bool   `json:"terminal_seen,omitempty"`
}

// EventLog pins the selected run's regular event file and advances only over
// complete records. Its caller performs one final read after the run exits.
type EventLog struct {
	f                    *os.File
	run                  string
	offset               int64
	previous, gapThrough uint64
	line                 int
	diag                 JSONLDiagnostics
}

func (s *Store) OpenEvents(rec RunRecord) (*EventLog, error) {
	if rec.Legacy {
		return nil, fs.ErrNotExist
	}
	root, name, err := s.openRecord(rec, "events.jsonl")
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fsx.ErrUnsafePath
	}
	f, err := fsx.OpenRootReadOnly(root, name)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() {
		f.Close()
		return nil, fsx.ErrUnsafePath
	}
	return &EventLog{f: f, run: rec.ID}, nil
}

func (l *EventLog) Close() error { return l.f.Close() }

func (l *EventLog) Read(final bool, consume func(Event) error) (JSONLDiagnostics, error) {
	// A sentinel byte detects excess without decoding bytes beyond the cap.
	r := bufio.NewReader(io.NewSectionReader(l.f, l.offset, DefaultMaxEventsBytes-l.offset+1))
	var parts []byte
	var pending int64
	for {
		chunk, err := r.ReadSlice('\n')
		pending += int64(len(chunk))
		if l.offset+pending > DefaultMaxEventsBytes {
			l.diag.Truncated = true
			break
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			if pending <= maxEventRecord {
				parts = append(parts, chunk...)
			}
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return l.diag, err
		}
		if pending == 0 || err == io.EOF && !final {
			break
		}
		l.line++
		l.offset += pending
		var ev Event
		valid := pending <= maxEventRecord && err == nil
		if valid {
			if len(parts) != 0 {
				parts = append(parts, chunk...)
				chunk = parts
			}
			if len(bytes.TrimSpace(chunk)) == 0 {
				parts, pending = parts[:0], 0
				continue
			}
			valid = json.Unmarshal(chunk, &ev) == nil && ev.SchemaVersion == SchemaVersion && ev.RunID == l.run && ev.Sequence > max(l.previous, l.gapThrough) && SafeLabel(ev.Type) == ev.Type && ev.Type != ""
		}
		if !valid {
			l.diag.CorruptLines++
			if len(l.diag.CorruptLineNumbers) < 20 {
				l.diag.CorruptLineNumbers = append(l.diag.CorruptLineNumbers, l.line)
			}
		} else {
			if last := max(l.previous, l.gapThrough); ev.Sequence > last+1 && last < ^uint64(0) {
				l.diag.MissingEvents += ev.Sequence - last - 1
			}
			l.previous = ev.Sequence
			if ev.Type == EventLogGap {
				if n, ok := intFromAny(ev.Meta["dropped_events"]); ok && n > 0 && uint64(n-1) <= ^uint64(0)-ev.Sequence {
					l.diag.MissingEvents += uint64(n)
					l.gapThrough = ev.Sequence + uint64(n-1)
				}
			}
			l.diag.TerminalSeen = l.diag.TerminalSeen || IsRunTerminal(ev.Type)
			l.diag.Truncated = l.diag.Truncated || ev.Type == EventLogTruncated
			l.diag.ValidLines++
			if consume != nil {
				if err := consume(SanitizeEvent(ev)); err != nil {
					return l.diag, err
				}
			}
		}
		parts, pending = parts[:0], 0
	}
	return l.diag, nil
}
