package device

// Tier is how fast this browser can run WebAssembly kernels, best last.
type Tier uint8

const (
	TierNone   Tier = iota // not detected
	TierPlain              // WebAssembly without SIMD
	TierSIMD               // WebAssembly with SIMD128
	TierWebGPU             // a WebGPU adapter is available
)

const (
	strNone   = "none"
	strPlain  = "plain"
	strSIMD   = "simd"
	strWebGPU = "webgpu"
)

// String returns "none", "plain", "simd" or "webgpu".
func (t Tier) String() string {
	switch t {
	case TierPlain:
		return strPlain
	case TierSIMD:
		return strSIMD
	case TierWebGPU:
		return strWebGPU
	default:
		return strNone
	}
}

// Profile is what the browser or host reports about this device. Zero fields mean the platform did not say.
type Profile struct {
	Secure            bool    // the page is a secure context (HTTPS or localhost); always true on native hosts
	Quota             int64   // bytes this origin may use (navigator.storage.estimate)
	Usage             int64   // bytes this origin already uses
	Persisted         bool    // the browser will not evict this origin's storage
	MemoryGB          float64 // total memory in GiB (navigator.deviceMemory in browser; RAM total on host); 0 when unknown
	AvailableMemoryGB float64 // currently available memory in GiB on native hosts; 0 when unknown (browsers do not expose it)
	Cores             int     // logical CPU cores (navigator.hardwareConcurrency or runtime.NumCPU)
	SIMD              bool
	WebGPU            bool
}

// Slots returns how many concurrent jobs fit in this device's current resources, given the memory (in GiB)
// and logical CPUs each job needs. It uses AvailableMemoryGB when known, otherwise MemoryGB.
// Returns 0 when available memory is known and below memPerSlotGB (callers should queue until resources free up,
// while still allowing at least one job when nothing else is running).
func (p Profile) Slots(memPerSlotGB float64, cpusPerSlot int) int {
	slots := 0
	if cpusPerSlot > 0 && p.Cores > 0 {
		slots = p.Cores / cpusPerSlot
		if slots < 1 {
			slots = 1
		}
	}
	mem := p.AvailableMemoryGB
	if mem <= 0 {
		mem = p.MemoryGB
	}
	if memPerSlotGB > 0 && mem > 0 {
		byMem := int(mem / memPerSlotGB)
		if slots == 0 || byMem < slots {
			slots = byMem
		}
	}
	if slots == 0 && (memPerSlotGB <= 0 || mem <= 0) {
		return 1
	}
	return slots
}

// Free returns Quota minus Usage, never negative.
func (p Profile) Free() int64 {
	free := p.Quota - p.Usage
	if free < 0 {
		return 0
	}
	return free
}

// Tier returns TierWebGPU when WebGPU, else TierSIMD when SIMD, else TierPlain.
func (p Profile) Tier() Tier {
	if p.WebGPU {
		return TierWebGPU
	}
	if p.SIMD {
		return TierSIMD
	}
	return TierPlain
}

// Rate is how many times per second a benchmarked function ran.
type Rate float64

// Requirement is what one artifact needs from the device. Zero fields require nothing.
type Requirement struct {
	MinFree     int64 // bytes that must be free before downloading
	MinTier     Tier
	MinRate     Rate    // runs per second of the caller's kernel, measured with frontend.Bench
	MinMemoryGB float64 // advisory: only a warning, the browser may not report memory
}

// Shortfall is one thing the device lacks for a Requirement.
type Shortfall uint8

const (
	ShortSecure Shortfall = iota + 1 // the page is not served over HTTPS
	ShortSpace
	ShortTier
	ShortSpeed
	ShortMemory // advisory
)

const (
	strSecure = "secure"
	strSpace  = "space"
	strTier   = "tier"
	strSpeed  = "speed"
	strMemory = "memory"
)

// Blocking reports whether the shortfall forbids the download. Only ShortMemory does not.
func (s Shortfall) Blocking() bool {
	return s != ShortMemory
}

// String returns "secure", "space", "tier", "speed" or "memory".
func (s Shortfall) String() string {
	switch s {
	case ShortSecure:
		return strSecure
	case ShortSpace:
		return strSpace
	case ShortTier:
		return strTier
	case ShortSpeed:
		return strSpeed
	case ShortMemory:
		return strMemory
	default:
		return ""
	}
}

// Check lists what p and the measured rate lack for r, in the order of the constants above.
// An empty result means the requirement is met.
func (r Requirement) Check(p Profile, rate Rate) []Shortfall {
	var shortfalls []Shortfall
	if !p.Secure {
		shortfalls = append(shortfalls, ShortSecure)
	}
	if r.MinFree > 0 && p.Free() < r.MinFree {
		shortfalls = append(shortfalls, ShortSpace)
	}
	if r.MinTier > TierNone && p.Tier() < r.MinTier {
		shortfalls = append(shortfalls, ShortTier)
	}
	if r.MinRate > 0 && rate < r.MinRate {
		shortfalls = append(shortfalls, ShortSpeed)
	}
	if r.MinMemoryGB > 0 && p.MemoryGB > 0 && p.MemoryGB < r.MinMemoryGB {
		shortfalls = append(shortfalls, ShortMemory)
	}
	return shortfalls
}

const (
	requestsPerCore      = 4      // a request mostly waits on the database, so a core serves several
	fewestRequestsAtOnce = 4      // even the smallest machine serves four at once
	mostRequestsAtOnce   = 40     // Postgres accepts 100 connections; the pool is twice this
	memoryPerRequestGB   = 0.0625 // 64 MiB of headroom per request in flight
)

// RequestsAtOnce answers how many requests this machine works on at the same time: four per core,
// fewer when memory is short, never below 4 nor above 40.
//
// Example: device.Profile{Cores: 2, MemoryGB: 2}.RequestsAtOnce() // 8
func (p Profile) RequestsAtOnce() int {
	n := p.Cores * requestsPerCore
	mem := p.AvailableMemoryGB
	if mem <= 0 {
		mem = p.MemoryGB
	}
	if mem > 0 {
		if byMemory := int(mem / memoryPerRequestGB); byMemory < n {
			n = byMemory
		}
	}
	if n < fewestRequestsAtOnce {
		n = fewestRequestsAtOnce
	}
	if n > mostRequestsAtOnce {
		n = mostRequestsAtOnce
	}
	return n
}
