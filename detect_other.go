//go:build !wasm && !linux

package device

import "runtime"

// Detect reports the host's logical CPU count on non-Linux native platforms.
func Detect() (Profile, error) {
	return Profile{
		Secure: true,
		Cores:  runtime.NumCPU(),
	}, nil
}
