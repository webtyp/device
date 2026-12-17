# `webtyp/device`
<img src="docs/img/badges.svg">

`device` answers one question for a webtyp application running in a browser: **what can this device do?** It detects browser capabilities (storage quota/usage, persistence, logical cores, memory, WebAssembly SIMD, WebGPU, secure context) and measures runtime kernel performance (`Bench`) to evaluate whether the device satisfies an artifact's resource requirements before downloading large model weights.

## Usage Matrix

| I want to... | Use... |
|---|---|
| Query reported browser specs & storage limits (page or Worker) | `frontend.Detect()` (`webtyp.com/device/frontend`) |
| Query the host machine (cores, RAM) on a server or a tool | `device.Detect()` |
| Measure execution speed of a WASM/JS kernel | `frontend.Bench(work, budgetMs)` |
| Verify if a device meets artifact requirements | `req.Check(profile, rate)` |
| Request persistent storage against browser eviction | `frontend.Persist()` |
| Compute how many server requests this machine handles at once | `device.ServerRequestsAtOnce()` / `p.RequestsAtOnce()` |

## Server Capacity

`RequestsAtOnce()` / `ServerRequestsAtOnce()` answers how many HTTP requests a host works on at the same time (4 per core, capped by 64 MiB headroom per request, clamped to `[4, 40]`):

| Profile | `RequestsAtOnce()` |
|---|---|
| 2 cores, 2 GB | `8` |
| 1 core, 0.1 GB available | `4` (never below 4) |
| 64 cores, 256 GB | `40` (never above 40) |
| 8 cores, 0.5 GB available | `8` (memory decides) |
| 3 cores, unknown memory | `12` (cores decide) |

## Example

```go
p, err := frontend.Detect() // in the browser; device.Detect() on the host
if err != nil {
    return err
}

rate := frontend.Bench(func() { runKernel() }, 200)

req := device.Requirement{
    MinFree: 500 * 1024 * 1024, // 500 MB
    MinTier: device.TierSIMD,
    MinRate: 10,
}

for _, sf := range req.Check(p, rate) {
    if sf.Blocking() {
        log.Printf("Cannot proceed: shortfall %s", sf)
    }
}
```
