//go:build windows

package keys

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	backendName = "sendinput"

	inputKeyboard  = 1
	keyeventfKeyUp = 0x0002
)

var (
	user32             = syscall.NewLazyDLL("user32.dll")
	procSendInput      = user32.NewProc("SendInput")
	procMapVirtualKeyW = user32.NewProc("MapVirtualKeyW")
)

var vkMap = map[string]uint16{
	"F13": 0x7C,
	"F14": 0x7D,
	"F15": 0x7E,
	"F16": 0x7F,
	"F17": 0x80,
	"F18": 0x81,
	"F19": 0x82,
	"F20": 0x83,
	"F21": 0x84,
	"F22": 0x85,
	"F23": 0x86,
	"F24": 0x87,
}

// keybdInput mirrors Win32 KEYBDINPUT.
type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// input mirrors Win32 INPUT (40 bytes on amd64; union is padded to sizeof(MOUSEINPUT)).
type input struct {
	inputType uint32
	ki        keybdInput
	padding   uint64
}

type windowsSender struct {
	mu     sync.Mutex
	closed bool
}

func newPlatformSender() (Sender, error) {
	if err := user32.Load(); err != nil {
		return nil, fmt.Errorf("failed to load user32.dll: %w", err)
	}
	return &windowsSender{}, nil
}

func (s *windowsSender) Tap(name string, hold time.Duration) error {
	vk, ok := vkMap[name]
	if !ok {
		return fmt.Errorf("unsupported key %q", name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return errors.New("key sender is closed")
	}

	scan, _, _ := procMapVirtualKeyW.Call(uintptr(vk), 0)
	if err := sendKeyEvent(vk, uint16(scan), 0); err != nil {
		return fmt.Errorf("key down %s: %w", name, err)
	}
	if hold > 0 {
		time.Sleep(hold)
	}
	if err := sendKeyEvent(vk, uint16(scan), keyeventfKeyUp); err != nil {
		return fmt.Errorf("key up %s: %w", name, err)
	}
	return nil
}

func (s *windowsSender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func sendKeyEvent(vk, scan uint16, flags uint32) error {
	in := input{
		inputType: inputKeyboard,
		ki: keybdInput{
			wVk:     vk,
			wScan:   scan,
			dwFlags: flags,
		},
	}
	ret, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&in)),
		unsafe.Sizeof(in),
	)
	if ret == 0 {
		if err != nil && !errors.Is(err, syscall.Errno(0)) {
			return err
		}
		return errors.New("SendInput returned 0")
	}
	return nil
}
