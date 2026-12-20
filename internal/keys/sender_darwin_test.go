//go:build darwin

package keys

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDarwinKeyMapMatchesHIToolbox(t *testing.T) {
	want := map[string]uint16{
		"F13": 0x69,
		"F14": 0x6B,
		"F15": 0x71,
		"F16": 0x6A,
		"F17": 0x40,
		"F18": 0x4F,
		"F19": 0x50,
		"F20": 0x5A,
	}
	if !reflect.DeepEqual(darwinKeyMap, want) {
		t.Fatalf("darwinKeyMap = %v, want %v", darwinKeyMap, want)
	}

	s := &darwinSender{}
	wantUnsupported := []string{"F21", "F22", "F23", "F24"}
	if got := s.UnsupportedKeys(); !reflect.DeepEqual(got, wantUnsupported) {
		t.Fatalf("UnsupportedKeys() = %v, want %v", got, wantUnsupported)
	}
}

func TestDarwinUnsupportedKeysRejectedWithoutPosting(t *testing.T) {
	origTrusted := isAccessibilityTrusted
	origPost := postKeyEvent
	t.Cleanup(func() {
		isAccessibilityTrusted = origTrusted
		postKeyEvent = origPost
	})

	posted := false
	isAccessibilityTrusted = func() bool { return true }
	postKeyEvent = func(uint16, bool) bool {
		posted = true
		return true
	}

	s := &darwinSender{}
	for _, k := range []string{"F21", "F22", "F23", "F24"} {
		err := s.Tap(k, 10*time.Millisecond)
		if err == nil {
			t.Fatalf("Tap(%s) expected error, got nil", k)
		}
		if !strings.Contains(err.Error(), "macOS") {
			t.Errorf("Tap(%s) error = %q, expected mention of macOS", k, err.Error())
		}
	}
	if posted {
		t.Fatal("postKeyEvent must not be called for unsupported F21–F24 keys")
	}
}

func TestDarwinAccessibilityTrustAndTapSequence(t *testing.T) {
	origTrusted := isAccessibilityTrusted
	origPost := postKeyEvent
	t.Cleanup(func() {
		isAccessibilityTrusted = origTrusted
		postKeyEvent = origPost
	})

	type postedEvent struct {
		code    uint16
		keyDown bool
		at      time.Time
	}
	var events []postedEvent
	trusted := false

	isAccessibilityTrusted = func() bool { return trusted }
	postKeyEvent = func(code uint16, keyDown bool) bool {
		events = append(events, postedEvent{code: code, keyDown: keyDown, at: time.Now()})
		return true
	}

	s := &darwinSender{}
	if err := s.CheckReady(); err == nil || !strings.Contains(err.Error(), "Accessibility") {
		t.Fatalf("CheckReady() when untrusted = %v, want Accessibility error", err)
	}
	if err := s.Tap("F13", 10*time.Millisecond); err == nil || !strings.Contains(err.Error(), "Accessibility") {
		t.Fatalf("Tap(F13) when untrusted = %v, want Accessibility error", err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0 posted events when untrusted, got %d", len(events))
	}

	trusted = true
	if err := s.CheckReady(); err != nil {
		t.Fatalf("CheckReady() when trusted returned unexpected error: %v", err)
	}

	hold := 25 * time.Millisecond
	if err := s.Tap("F13", hold); err != nil {
		t.Fatalf("Tap(F13) unexpected error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 posted events, got %d", len(events))
	}
	if events[0].code != 0x69 || !events[0].keyDown {
		t.Errorf("first event = %+v, want {code:0x69 keyDown:true}", events[0])
	}
	if events[1].code != 0x69 || events[1].keyDown {
		t.Errorf("second event = %+v, want {code:0x69 keyDown:false}", events[1])
	}
	if delta := events[1].at.Sub(events[0].at); delta < hold-5*time.Millisecond {
		t.Errorf("hold duration = %v, want >= %v", delta, hold-5*time.Millisecond)
	}
}

func TestDarwinCloseRejectsTap(t *testing.T) {
	origTrusted := isAccessibilityTrusted
	origPost := postKeyEvent
	t.Cleanup(func() {
		isAccessibilityTrusted = origTrusted
		postKeyEvent = origPost
	})

	isAccessibilityTrusted = func() bool { return true }
	postKeyEvent = func(uint16, bool) bool { return true }

	s := &darwinSender{}
	if err := s.Close(); err != nil {
		t.Fatalf("Close() unexpected error: %v", err)
	}
	if err := s.Tap("F14", 10*time.Millisecond); err == nil {
		t.Fatal("Tap() after Close() expected error, got nil")
	}
}
