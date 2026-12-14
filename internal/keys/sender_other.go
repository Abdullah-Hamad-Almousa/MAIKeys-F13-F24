//go:build !linux && !windows

package keys

import "errors"

const backendName = "unsupported"

func newPlatformSender() (Sender, error) {
	return nil, errors.New("unsupported operating system")
}
