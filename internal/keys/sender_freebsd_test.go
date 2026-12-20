//go:build freebsd && cgo

package keys

import (
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestFreeBSDKeyMapMatchesEvdev(t *testing.T) {
	want := map[string]uint16{
		"F13": 183,
		"F14": 184,
		"F15": 185,
		"F16": 186,
		"F17": 187,
		"F18": 188,
		"F19": 189,
		"F20": 190,
		"F21": 191,
		"F22": 192,
		"F23": 193,
		"F24": 194,
	}
	if !reflect.DeepEqual(freebsdKeyMap, want) {
		t.Fatalf("freebsdKeyMap = %v, want %v", freebsdKeyMap, want)
	}
}

func TestFreeBSDTapSequenceAndHold(t *testing.T) {
	origEmit := emitKeyFn
	origClose := closeUinputFn
	t.Cleanup(func() {
		emitKeyFn = origEmit
		closeUinputFn = origClose
	})

	type emitted struct {
		fd    int
		code  uint16
		value int32
		at    time.Time
	}
	var events []emitted
	emitKeyFn = func(fd int, code uint16, value int32) error {
		events = append(events, emitted{fd: fd, code: code, value: value, at: time.Now()})
		return nil
	}
	var closeCalls int
	closeUinputFn = func(fd int) error {
		closeCalls++
		return nil
	}

	s := &freebsdSender{fd: 42}
	hold := 25 * time.Millisecond
	if err := s.Tap("F13", hold); err != nil {
		t.Fatalf("Tap(F13) unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 emitted events, got %d", len(events))
	}
	if events[0].fd != 42 || events[0].code != 183 || events[0].value != 1 {
		t.Errorf("first event = %+v, want {fd:42 code:183 value:1}", events[0])
	}
	if events[1].fd != 42 || events[1].code != 183 || events[1].value != 0 {
		t.Errorf("second event = %+v, want {fd:42 code:183 value:0}", events[1])
	}
	if delta := events[1].at.Sub(events[0].at); delta < hold-5*time.Millisecond {
		t.Errorf("hold duration = %v, want >= %v", delta, hold-5*time.Millisecond)
	}

	// Unsupported keys fail without emitting events.
	before := len(events)
	if err := s.Tap("F99", 10*time.Millisecond); err == nil {
		t.Fatal("Tap(F99) expected error, got nil")
	}
	if len(events) != before {
		t.Fatal("emitKeyFn must not be called for unsupported keys")
	}

	// Close is idempotent and rejects subsequent taps.
	if err := s.Close(); err != nil {
		t.Fatalf("Close() unexpected error: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close() unexpected error: %v", err)
	}
	if closeCalls != 1 {
		t.Fatalf("closeUinputFn called %d times, want 1", closeCalls)
	}
	if err := s.Tap("F14", 10*time.Millisecond); err == nil {
		t.Fatal("Tap() after Close() expected error, got nil")
	}
}

func TestFormatFreeBSDUinputError(t *testing.T) {
	noent := formatFreeBSDUinputError(syscall.ENOENT).Error()
	if !strings.Contains(noent, "kldload uinput") {
		t.Errorf("ENOENT message %q missing 'kldload uinput'", noent)
	}
	eacces := formatFreeBSDUinputError(syscall.EACCES).Error()
	if !strings.Contains(eacces, "devfs.rules") {
		t.Errorf("EACCES message %q missing 'devfs.rules'", eacces)
	}
	eperm := formatFreeBSDUinputError(syscall.EPERM).Error()
	if !strings.Contains(eperm, "devfs.rules") {
		t.Errorf("EPERM message %q missing 'devfs.rules'", eperm)
	}
}
