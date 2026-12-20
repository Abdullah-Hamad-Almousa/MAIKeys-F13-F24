package keys

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

type tapCall struct {
	key  string
	hold time.Duration
	at   time.Time
}

type fakeSender struct {
	mu     sync.Mutex
	taps   []tapCall
	closed bool
	tapErr error
	onTap  func(count int)
}

func (f *fakeSender) Tap(name string, hold time.Duration) error {
	f.mu.Lock()
	f.taps = append(f.taps, tapCall{
		key:  name,
		hold: hold,
		at:   time.Now(),
	})
	count := len(f.taps)
	err := f.tapErr
	onTap := f.onTap
	f.mu.Unlock()

	if onTap != nil {
		onTap(count)
	}
	return err
}

func (f *fakeSender) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *fakeSender) snapshot() (taps []tapCall, closed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]tapCall, len(f.taps))
	copy(out, f.taps)
	return out, f.closed
}

type recordedEvent struct {
	name string
	data any
}

type eventRecorder struct {
	mu     sync.Mutex
	events []recordedEvent
}

func (r *eventRecorder) emit(name string, data any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, recordedEvent{name: name, data: data})
}

func (r *eventRecorder) snapshot() []recordedEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]recordedEvent, len(r.events))
	copy(out, r.events)
	return out
}

func TestValidAndKeys(t *testing.T) {
	if len(All) != 12 {
		t.Fatalf("expected 12 keys in All, got %d", len(All))
	}

	svc := NewKeyService()
	gotKeys := svc.Keys()
	if !reflect.DeepEqual(gotKeys, All) {
		t.Fatalf("Keys() = %v, want %v", gotKeys, All)
	}

	for _, k := range All {
		if !Valid(k) {
			t.Errorf("Valid(%q) = false, want true", k)
		}
	}

	invalid := []string{"", "F1", "F12", "F25", "f13", "F13 ", "Enter"}
	for _, k := range invalid {
		if Valid(k) {
			t.Errorf("Valid(%q) = true, want false", k)
		}
	}
}

func TestClampSendRequest(t *testing.T) {
	cases := []struct {
		name string
		in   SendRequest
		want SendRequest
	}{
		{
			name: "below minimums",
			in:   SendRequest{Key: "F13", DelayMs: -50, Repeat: 0, IntervalMs: 5, HoldMs: 0},
			want: SendRequest{Key: "F13", DelayMs: 0, Repeat: 1, IntervalMs: 20, HoldMs: 10},
		},
		{
			name: "within bounds",
			in:   SendRequest{Key: "F18", DelayMs: 3000, Repeat: 4, IntervalMs: 250, HoldMs: 50},
			want: SendRequest{Key: "F18", DelayMs: 3000, Repeat: 4, IntervalMs: 250, HoldMs: 50},
		},
		{
			name: "above maximums",
			in:   SendRequest{Key: "F24", DelayMs: 50000, Repeat: 500, IntervalMs: 99999, HoldMs: 5000},
			want: SendRequest{Key: "F24", DelayMs: 10000, Repeat: 100, IntervalMs: 5000, HoldMs: 1000},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := clampSendRequest(tc.in)
			if got != tc.want {
				t.Fatalf("clampSendRequest(%+v) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestStatusAndSendUnavailable(t *testing.T) {
	wantErr := errors.New("permission denied on /dev/uinput")
	svc := newKeyServiceWithSender(nil, wantErr, nil)

	st := svc.Status()
	if st.Available {
		t.Fatalf("Status().Available = true, want false")
	}
	if st.Backend != backendName {
		t.Fatalf("Status().Backend = %q, want %q", st.Backend, backendName)
	}
	if st.Message != wantErr.Error() {
		t.Fatalf("Status().Message = %q, want %q", st.Message, wantErr.Error())
	}

	err := svc.Send(SendRequest{Key: "F13", Repeat: 1, IntervalMs: 20, HoldMs: 10})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Send() error = %v, want %v", err, wantErr)
	}

	if err := svc.Send(SendRequest{Key: "F99"}); err == nil {
		t.Fatalf("Send(F99) expected invalid key error, got nil")
	}
}

func TestSendRepeatIntervalHoldAndEvents(t *testing.T) {
	fs := &fakeSender{}
	rec := &eventRecorder{}
	svc := newKeyServiceWithSender(fs, nil, rec.emit)

	st := svc.Status()
	if !st.Available || st.Message != "ready" {
		t.Fatalf("unexpected status: %+v", st)
	}

	err := svc.Send(SendRequest{
		Key:        "F15",
		DelayMs:    0,
		Repeat:     3,
		IntervalMs: 35,
		HoldMs:     25,
	})
	if err != nil {
		t.Fatalf("Send() unexpected error: %v", err)
	}

	taps, _ := fs.snapshot()
	if len(taps) != 3 {
		t.Fatalf("expected 3 taps, got %d", len(taps))
	}
	for i, tap := range taps {
		if tap.key != "F15" {
			t.Errorf("tap[%d].key = %q, want F15", i, tap.key)
		}
		if tap.hold != 25*time.Millisecond {
			t.Errorf("tap[%d].hold = %v, want 25ms", i, tap.hold)
		}
		if i > 0 {
			delta := tap.at.Sub(taps[i-1].at)
			if delta < 25*time.Millisecond {
				t.Errorf("interval between tap %d and %d too short: %v", i-1, i, delta)
			}
		}
	}

	events := rec.snapshot()
	wantEvents := []recordedEvent{
		{name: EventSent, data: "F15"},
		{name: EventSent, data: "F15"},
		{name: EventSent, data: "F15"},
	}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %+v, want %+v", events, wantEvents)
	}
}

func TestSendCountdownEvents(t *testing.T) {
	fs := &fakeSender{}
	rec := &eventRecorder{}
	svc := newKeyServiceWithSender(fs, nil, rec.emit)

	// 1050ms produces 2 countdown ticks (2, 1) plus final 0, then 1 sent event.
	err := svc.Send(SendRequest{
		Key:        "F20",
		DelayMs:    1050,
		Repeat:     1,
		IntervalMs: 20,
		HoldMs:     10,
	})
	if err != nil {
		t.Fatalf("Send() unexpected error: %v", err)
	}

	events := rec.snapshot()
	wantEvents := []recordedEvent{
		{name: EventCountdown, data: 2},
		{name: EventCountdown, data: 1},
		{name: EventCountdown, data: 0},
		{name: EventSent, data: "F20"},
	}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("events = %+v, want %+v", events, wantEvents)
	}

	taps, _ := fs.snapshot()
	if len(taps) != 1 || taps[0].key != "F20" {
		t.Fatalf("taps = %+v, want single F20 tap", taps)
	}
}

func TestCancelDuringCountdownAndStatusResponsive(t *testing.T) {
	fs := &fakeSender{}
	rec := &eventRecorder{}
	svc := newKeyServiceWithSender(fs, nil, rec.emit)

	errCh := make(chan error, 1)
	go func() {
		errCh <- svc.Send(SendRequest{
			Key:        "F24",
			DelayMs:    5000,
			Repeat:     1,
			IntervalMs: 20,
			HoldMs:     10,
		})
	}()

	// Wait briefly for countdown to begin.
	time.Sleep(50 * time.Millisecond)

	// Status must return immediately without blocking on sendMu.
	statusDone := make(chan StatusInfo, 1)
	go func() {
		statusDone <- svc.Status()
	}()
	select {
	case st := <-statusDone:
		if !st.Available {
			t.Fatalf("Status().Available = false, want true")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Status() blocked while Send() was active")
	}

	svc.Cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Send() error after Cancel = %v, want context.Canceled", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Send() did not stop promptly after Cancel()")
	}

	taps, _ := fs.snapshot()
	if len(taps) != 0 {
		t.Fatalf("expected 0 taps after countdown cancel, got %d", len(taps))
	}
}

func TestCancelDuringRepeatInterval(t *testing.T) {
	var svc *KeyService
	fs := &fakeSender{
		onTap: func(count int) {
			if count == 2 {
				svc.Cancel()
			}
		},
	}
	svc = newKeyServiceWithSender(fs, nil, nil)

	err := svc.Send(SendRequest{
		Key:        "F14",
		DelayMs:    0,
		Repeat:     10,
		IntervalMs: 500,
		HoldMs:     10,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Send() error = %v, want context.Canceled", err)
	}

	taps, _ := fs.snapshot()
	if len(taps) != 2 {
		t.Fatalf("expected 2 taps before cancel, got %d", len(taps))
	}
}

func TestServiceShutdownCancelsAndClosesSender(t *testing.T) {
	fs := &fakeSender{}
	svc := newKeyServiceWithSender(fs, nil, nil)

	errCh := make(chan error, 1)
	go func() {
		errCh <- svc.Send(SendRequest{
			Key:        "F16",
			DelayMs:    3000,
			Repeat:     1,
			IntervalMs: 20,
			HoldMs:     10,
		})
	}()

	time.Sleep(50 * time.Millisecond)

	if err := svc.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown() error: %v", err)
	}

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Send() error on shutdown = %v, want context.Canceled", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Send() did not exit promptly on ServiceShutdown()")
	}

	_, closed := fs.snapshot()
	if !closed {
		t.Fatal("expected fakeSender to be closed by ServiceShutdown()")
	}
	if st := svc.Status(); st.Available {
		t.Fatal("expected Status().Available = false after ServiceShutdown()")
	}
}

type mockReadyAndSupportSender struct {
	fakeSender
	mu          sync.Mutex
	readyErr    error
	unsupported []string
}

func (m *mockReadyAndSupportSender) CheckReady() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.readyErr
}

func (m *mockReadyAndSupportSender) UnsupportedKeys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, len(m.unsupported))
	copy(out, m.unsupported)
	return out
}

func TestStatusLiveReadyCheckerAndUnsupportedKeys(t *testing.T) {
	wantErr := errors.New("Accessibility permission required")
	wantUnsupported := []string{"F21", "F22", "F23", "F24"}
	sender := &mockReadyAndSupportSender{
		readyErr:    wantErr,
		unsupported: wantUnsupported,
	}
	svc := newKeyServiceWithSender(sender, nil, nil)

	st := svc.Status()
	if st.Available {
		t.Fatalf("Status().Available = true, want false when CheckReady fails")
	}
	if st.Message != wantErr.Error() {
		t.Fatalf("Status().Message = %q, want %q", st.Message, wantErr.Error())
	}
	if !reflect.DeepEqual(st.UnsupportedKeys, wantUnsupported) {
		t.Fatalf("Status().UnsupportedKeys = %v, want %v", st.UnsupportedKeys, wantUnsupported)
	}

	// Simulate granting permission without restarting KeyService.
	sender.mu.Lock()
	sender.readyErr = nil
	sender.mu.Unlock()

	st = svc.Status()
	if !st.Available || st.Message != "ready" {
		t.Fatalf("Status() after permission grant = %+v, want Available=true, Message=ready", st)
	}
	if !reflect.DeepEqual(st.UnsupportedKeys, wantUnsupported) {
		t.Fatalf("Status().UnsupportedKeys after grant = %v, want %v", st.UnsupportedKeys, wantUnsupported)
	}
}
