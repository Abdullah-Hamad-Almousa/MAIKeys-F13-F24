//go:build darwin

package keys

/*
#cgo LDFLAGS: -framework CoreGraphics -framework ApplicationServices -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>
#include <CoreGraphics/CoreGraphics.h>
#include <stdbool.h>

static int ks_is_accessibility_trusted(void) {
	return AXIsProcessTrusted() ? 1 : 0;
}

static int ks_post_key_event(CGKeyCode keyCode, bool keyDown) {
	CGEventRef ev = CGEventCreateKeyboardEvent(NULL, keyCode, keyDown);
	if (ev == NULL) {
		return 0;
	}
	CGEventSetFlags(ev, 0);
	CGEventPost(kCGHIDEventTap, ev);
	CFRelease(ev);
	return 1;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const backendName = "coregraphics"

const accessibilityErrMsg = "Accessibility permission required. Enable Key Sender in System Settings → Privacy & Security → Accessibility, then click Retry (relaunch if macOS doesn't apply it immediately)."

// darwinKeyMap maps extended function keys supported by macOS CoreGraphics
// (HIToolbox/Events.h kVK_F13–kVK_F20 virtual keycodes).
var darwinKeyMap = map[string]uint16{
	"F13": 0x69, // kVK_F13 (105)
	"F14": 0x6B, // kVK_F14 (107)
	"F15": 0x71, // kVK_F15 (113)
	"F16": 0x6A, // kVK_F16 (106)
	"F17": 0x40, // kVK_F17 (64)
	"F18": 0x4F, // kVK_F18 (79)
	"F19": 0x50, // kVK_F19 (80)
	"F20": 0x5A, // kVK_F20 (90)
}

var darwinUnsupportedKeys = []string{"F21", "F22", "F23", "F24"}

var darwinUnsupportedSet = func() map[string]struct{} {
	m := make(map[string]struct{}, len(darwinUnsupportedKeys))
	for _, k := range darwinUnsupportedKeys {
		m[k] = struct{}{}
	}
	return m
}()

var isAccessibilityTrusted = func() bool {
	return C.ks_is_accessibility_trusted() != 0
}

var postKeyEvent = func(keyCode uint16, keyDown bool) bool {
	return C.ks_post_key_event(C.CGKeyCode(keyCode), C.bool(keyDown)) != 0
}

type darwinSender struct {
	mu     sync.Mutex
	closed bool
}

func newPlatformSender() (Sender, error) {
	return &darwinSender{}, nil
}

func (s *darwinSender) CheckReady() error {
	if !isAccessibilityTrusted() {
		return errors.New(accessibilityErrMsg)
	}
	return nil
}

func (s *darwinSender) UnsupportedKeys() []string {
	out := make([]string, len(darwinUnsupportedKeys))
	copy(out, darwinUnsupportedKeys)
	return out
}

func (s *darwinSender) Tap(name string, hold time.Duration) error {
	code, ok := darwinKeyMap[name]
	if !ok {
		if _, isMacUnsupported := darwinUnsupportedSet[name]; isMacUnsupported {
			return fmt.Errorf("%s is not supported on macOS (CoreGraphics only supports F13–F20)", name)
		}
		return fmt.Errorf("unsupported key %q", name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return errors.New("key sender is closed")
	}
	if err := s.CheckReady(); err != nil {
		return err
	}

	if !postKeyEvent(code, true) {
		return fmt.Errorf("key down %s: CGEventCreateKeyboardEvent returned NULL", name)
	}
	if hold > 0 {
		time.Sleep(hold)
	}
	if !postKeyEvent(code, false) {
		return fmt.Errorf("key up %s: CGEventCreateKeyboardEvent returned NULL", name)
	}
	return nil
}

func (s *darwinSender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}
