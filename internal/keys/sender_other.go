//go:build !linux && !windows && !darwin

package keys

import "errors"

const backendName = "unsupported"

func newPlatformSender() (Sender, error) {
	return nil, errors.New("unsupported operating system")
}
