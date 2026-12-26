//go:build !linux && !freebsd && !windows && !darwin

package keys

import "errors"

func getPlatformAutostart() AutostartStatus {
	return AutostartStatus{
		Supported: false,
		Enabled:   false,
		Reason:    "Start on login is not supported on this platform",
	}
}

func setPlatformAutostart(bool) (AutostartStatus, error) {
	st := getPlatformAutostart()
	return st, errors.New(st.Reason)
}
