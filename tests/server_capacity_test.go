//go:build !wasm

package tests

import (
	"testing"

	"webtyp.com/device"
)

func TestServerRequestsAtOnce_InsideLimits(t *testing.T) {
	if n := device.ServerRequestsAtOnce(); n < 4 || n > 40 {
		t.Fatalf("ServerRequestsAtOnce() = %d, want 4..40", n)
	}
}
