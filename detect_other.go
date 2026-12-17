//go:build !linux

package device

import "runtime"

// Detect reports the host's logical CPU count where /proc/meminfo does not exist. The browser's own answer is
// frontend.Detect.
func Detect() (Profile, error) {
	return Profile{
		Secure: true,
		Cores:  runtime.NumCPU(),
	}, nil
}
