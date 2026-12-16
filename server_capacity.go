package device

// ServerRequestsAtOnce is RequestsAtOnce of the machine the server runs on. When the memory cannot be read
// the cores alone decide (Detect still fills Cores). httpd and postgres both call it, so the HTTP gate and the
// database pool always agree.
//
// Example: pool := 2 * device.ServerRequestsAtOnce()
func ServerRequestsAtOnce() int {
	p, _ := Detect() // Cores is filled even when /proc/meminfo is unreadable; memory then does not limit
	return p.RequestsAtOnce()
}
