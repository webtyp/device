//go:build !wasm

package tests

import (
	"testing"

	"webtyp.com/device"
)

func TestDetect_OnHost(t *testing.T) {
	p, err := device.Detect()
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}
	if p.Cores <= 0 {
		t.Fatalf("expected Cores > 0, got %d", p.Cores)
	}
	if p.MemoryGB <= 0 {
		t.Fatalf("expected MemoryGB > 0 on Linux host, got %f", p.MemoryGB)
	}
	if p.AvailableMemoryGB <= 0 || p.AvailableMemoryGB > p.MemoryGB {
		t.Fatalf("expected 0 < AvailableMemoryGB <= MemoryGB, got avail=%f total=%f", p.AvailableMemoryGB, p.MemoryGB)
	}
}
