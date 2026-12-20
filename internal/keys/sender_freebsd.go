//go:build freebsd && cgo

package keys

/*
#include <dev/evdev/input.h>
#include <dev/evdev/uinput.h>
#include <errno.h>
#include <fcntl.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <unistd.h>

static int ks_write_all(int fd, const void *buf, size_t len, int *out_errno) {
	const uint8_t *p = (const uint8_t *)buf;
	size_t written = 0;
	while (written < len) {
		ssize_t n = write(fd, p + written, len - written);
		if (n < 0) {
			if (errno == EINTR) {
				continue;
			}
			*out_errno = errno;
			return -1;
		}
		written += (size_t)n;
	}
	return 0;
}

static int ks_uinput_open(const char *path, int *out_errno) {
	int fd = open(path, O_WRONLY | O_NONBLOCK);
	if (fd < 0) {
		*out_errno = errno;
		return -1;
	}

	if (ioctl(fd, UI_SET_EVBIT, EV_KEY) < 0 || ioctl(fd, UI_SET_EVBIT, EV_SYN) < 0) {
		*out_errno = errno;
		close(fd);
		return -1;
	}

	static const int fkeys[] = {
		KEY_F13, KEY_F14, KEY_F15, KEY_F16,
		KEY_F17, KEY_F18, KEY_F19, KEY_F20,
		KEY_F21, KEY_F22, KEY_F23, KEY_F24,
	};
	for (size_t i = 0; i < sizeof(fkeys) / sizeof(fkeys[0]); i++) {
		if (ioctl(fd, UI_SET_KEYBIT, fkeys[i]) < 0) {
			*out_errno = errno;
			close(fd);
			return -1;
		}
	}

	struct uinput_setup usetup;
	memset(&usetup, 0, sizeof(usetup));
	usetup.id.bustype = BUS_VIRTUAL;
	usetup.id.vendor = 0x1234;
	usetup.id.product = 0x5678;
	usetup.id.version = 1;
	strncpy(usetup.name, "key-sender virtual keyboard", UINPUT_MAX_NAME_SIZE - 1);

	if (ioctl(fd, UI_DEV_SETUP, &usetup) < 0) {
		*out_errno = errno;
		close(fd);
		return -1;
	}

	if (ioctl(fd, UI_DEV_CREATE) < 0) {
		*out_errno = errno;
		close(fd);
		return -1;
	}

	return fd;
}

static int ks_uinput_emit_key(int fd, uint16_t code, int32_t value, int *out_errno) {
	struct input_event events[2];
	memset(events, 0, sizeof(events));

	events[0].type = EV_KEY;
	events[0].code = code;
	events[0].value = value;

	events[1].type = EV_SYN;
	events[1].code = SYN_REPORT;
	events[1].value = 0;

	return ks_write_all(fd, events, sizeof(events), out_errno);
}

static int ks_uinput_close(int fd) {
	int ret = 0;
	if (ioctl(fd, UI_DEV_DESTROY) < 0) {
		ret = errno;
	}
	if (close(fd) < 0 && ret == 0) {
		ret = errno;
	}
	return ret;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	backendName      = "uinput"
	uinputDevicePath = "/dev/uinput"
)

var freebsdKeyMap = map[string]uint16{
	"F13": uint16(C.KEY_F13),
	"F14": uint16(C.KEY_F14),
	"F15": uint16(C.KEY_F15),
	"F16": uint16(C.KEY_F16),
	"F17": uint16(C.KEY_F17),
	"F18": uint16(C.KEY_F18),
	"F19": uint16(C.KEY_F19),
	"F20": uint16(C.KEY_F20),
	"F21": uint16(C.KEY_F21),
	"F22": uint16(C.KEY_F22),
	"F23": uint16(C.KEY_F23),
	"F24": uint16(C.KEY_F24),
}

var (
	openUinputFn = func(path string) (int, error) {
		cPath := C.CString(path)
		defer C.free(unsafe.Pointer(cPath))

		var cErrno C.int
		fd := C.ks_uinput_open(cPath, &cErrno)
		if fd < 0 {
			return -1, syscall.Errno(cErrno)
		}
		return int(fd), nil
	}

	emitKeyFn = func(fd int, code uint16, value int32) error {
		var cErrno C.int
		if C.ks_uinput_emit_key(C.int(fd), C.uint16_t(code), C.int32_t(value), &cErrno) < 0 {
			return syscall.Errno(cErrno)
		}
		return nil
	}

	closeUinputFn = func(fd int) error {
		if ret := C.ks_uinput_close(C.int(fd)); ret != 0 {
			return syscall.Errno(ret)
		}
		return nil
	}
)

type freebsdSender struct {
	mu     sync.Mutex
	fd     int
	closed bool
}

func newPlatformSender() (Sender, error) {
	fd, err := openUinputFn(uinputDevicePath)
	if err != nil {
		return nil, formatFreeBSDUinputError(err)
	}
	// Allow X11/Wayland compositors time to register the new virtual input device.
	time.Sleep(300 * time.Millisecond)
	return &freebsdSender{fd: fd}, nil
}

func (s *freebsdSender) Tap(name string, hold time.Duration) error {
	code, ok := freebsdKeyMap[name]
	if !ok {
		return fmt.Errorf("unsupported key %q", name)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return errors.New("virtual keyboard is closed")
	}
	if err := emitKeyFn(s.fd, code, 1); err != nil {
		return fmt.Errorf("key down %s: %w", name, err)
	}
	if hold > 0 {
		time.Sleep(hold)
	}
	if err := emitKeyFn(s.fd, code, 0); err != nil {
		return fmt.Errorf("key up %s: %w", name, err)
	}
	return nil
}

func (s *freebsdSender) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}
	s.closed = true
	return closeUinputFn(s.fd)
}

func formatFreeBSDUinputError(err error) error {
	if errors.Is(err, syscall.ENOENT) {
		return fmt.Errorf("%s not found (%w); load the uinput kernel module with 'sudo kldload uinput' and persist it via 'sudo sysrc kld_list+=uinput' in /etc/rc.conf", uinputDevicePath, err)
	}
	if errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) {
		return fmt.Errorf("permission denied opening %s (%w). Grant non-root access via /etc/devfs.rules: add path 'uinput' mode 0660 group operator (then enable devfs_system_ruleset, run 'sudo service devfs restart', and add your user to the operator group)", uinputDevicePath, err)
	}
	return fmt.Errorf("failed to create virtual keyboard on %s: %w", uinputDevicePath, err)
}
