// Package event defines the single log record every component writes (one JSON object per line).
package event

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"sort"
	"sync"
	"time"
)

// Event is one thing that happened at one boundary, for one logical request.
type Event struct {
	TS        int64          `json:"ts"`        // wall-clock nanoseconds; all components share one host clock
	Component string         `json:"component"` // client, tapA, gateway, tapB, backend
	Nonce     string         `json:"nonce"`     // correlates one logical request across all logs
	Attempt   int            `json:"attempt"`   // upstream attempt number, assigned by the backend
	Kind      string         `json:"kind"`      // req_start, delta, token, abort_recv, fault_fired, ...
	Data      map[string]any `json:"data,omitempty"`
}

// Writer appends events for one component as JSON lines. A nil *Writer discards everything.
type Writer struct {
	mu        sync.Mutex
	enc       *json.Encoder
	closer    io.Closer
	component string
}

// NewWriter writes events for component to w.
func NewWriter(w io.Writer, component string) *Writer {
	ew := &Writer{enc: json.NewEncoder(w), component: component}
	if c, ok := w.(io.Closer); ok {
		ew.closer = c
	}
	return ew
}

// Open appends events for component to the file at path.
func Open(path, component string) (*Writer, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return NewWriter(f, component), nil
}

// Emit records one event, timestamped now.
func (w *Writer) Emit(nonce string, attempt int, kind string, data map[string]any) {
	if w == nil {
		return
	}
	e := Event{TS: time.Now().UnixNano(), Component: w.component, Nonce: nonce, Attempt: attempt, Kind: kind, Data: data}
	w.mu.Lock()
	defer w.mu.Unlock()
	_ = w.enc.Encode(e)
}

// Close closes the underlying file, if any.
func (w *Writer) Close() error {
	if w == nil || w.closer == nil {
		return nil
	}
	return w.closer.Close()
}

// ReadFiles loads every event from the given JSONL files.
func ReadFiles(paths ...string) ([]Event, error) {
	var out []Event
	for _, p := range paths {
		f, err := os.Open(p)
		if os.IsNotExist(err) {
			continue // a component that never ran (e.g. no SDK installed)
		}
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			var e Event
			if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
				continue
			}
			out = append(out, e)
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ByNonce groups events into per-request timelines sorted by timestamp.
func ByNonce(evs []Event) map[string][]Event {
	m := map[string][]Event{}
	for _, e := range evs {
		if e.Nonce == "" {
			continue
		}
		m[e.Nonce] = append(m[e.Nonce], e)
	}
	for _, tl := range m {
		sort.SliceStable(tl, func(i, j int) bool { return tl[i].TS < tl[j].TS })
	}
	return m
}

// Num reads a numeric field from Data (JSON decodes numbers as float64).
func (e Event) Num(key string) (int, bool) {
	switch v := e.Data[key].(type) {
	case int:
		return v, true
	case float64:
		return int(v), true
	}
	return 0, false
}

// Str reads a string field from Data.
func (e Event) Str(key string) string {
	s, _ := e.Data[key].(string)
	return s
}

// Bool reads a boolean field from Data.
func (e Event) Bool(key string) bool {
	b, _ := e.Data[key].(bool)
	return b
}
