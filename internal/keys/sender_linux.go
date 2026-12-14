//go:build linux

package keys

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"time"

	"github.com/bendahl/uinput"
)

const (
	backendName      = "uinput"
	uinputDevicePath = "/dev/uinput"
)

var keyMap = map[string]int{
	"F13": uinput.KeyF13,
	"F14": uinput.KeyF14,
	"F15": uinput.KeyF15,
	"F16": uinput.KeyF16,
	"F17": uinput.KeyF17,
	"F18": uinput.KeyF18,
	"F19": uinput.KeyF19,
	"F20": uinput.KeyF20,
	"F21": uinput.KeyF21,
	"F22": uinput.KeyF22,
	"F23": uinput.KeyF23,
	"F24": uinput.KeyF24,
}

type linuxSender struct {
	mu     sync.Mutex
	vk     uinput.Keyboard
	closed bool
}

func newPlatformSender() (Sender, error) {
	vk, err := uinput.CreateKeyboard(uinputDevicePath, []byte("key-sender virtual keyboard"))
	if err != nil {
		return nil, formatUinputError(err)
	}
	// Allow Wayland/X11 compositors time to register the new virtual input device.
	time.Sleep(300 * time.Millisecond)
	return &linuxSender{vk: vk}, nil
}

func (s *linuxSender) Tap(name string, hold time.Duration) error {
	code, ok := keyMap[name]
	if !ok {
		return fmt.Errorf("unsupported key %q", name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed || s.vk == nil {
		return errors.New("virtual keyboard is closed")
	}
	if err := s.vk.KeyDown(code); err != nil {
		return fmt.Errorf("key down %s: %w", name, err)
	}
	if hold > 0 {
		time.Sleep(hold)
	}
	if err := s.vk.KeyUp(code); err != nil {
		return fmt.Errorf("key up %s: %w", name, err)
	}
	return nil
}

func (s *linuxSender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed || s.vk == nil {
		return nil
	}
	s.closed = true
	return s.vk.Close()
}

func formatUinputError(err error) error {
	if errors.Is(err, fs.ErrPermission) || os.IsPermission(err) {
		return permissionError(err)
	}
	// uinput v1.7.0 discards the underlying OS error when opening the device file.
	// Probe /dev/uinput directly so permission and missing-device errors stay actionable.
	f, probeErr := os.OpenFile(uinputDevicePath, os.O_WRONLY, 0)
	if probeErr != nil {
		if errors.Is(probeErr, fs.ErrPermission) || os.IsPermission(probeErr) {
			return permissionError(probeErr)
		}
		if errors.Is(probeErr, fs.ErrNotExist) || os.IsNotExist(probeErr) {
			return fmt.Errorf("%s not found (%w); ensure the uinput kernel module is loaded (sudo modprobe uinput)", uinputDevicePath, probeErr)
		}
		return fmt.Errorf("failed to open %s: %w", uinputDevicePath, probeErr)
	}
	_ = f.Close()
	return fmt.Errorf("failed to create virtual keyboard on %s: %w", uinputDevicePath, err)
}

func permissionError(err error) error {
	return fmt.Errorf("permission denied opening %s (%w). Grant non-root access via udev rule: KERNEL==\"uinput\", TAG+=\"uaccess\" (or GROUP=\"input\", MODE=\"0660\" and add your user to the input group)", uinputDevicePath, err)
}
