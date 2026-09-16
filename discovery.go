package huesdk

// DiscoveredBridge describes a bridge located via DiscoverMDNS or
// DiscoverCloud.
type DiscoveredBridge struct {
	// ID is the bridge's identifier as reported by the discovery source
	// (the mDNS instance name, or the "id" field from cloud discovery).
	ID string
	// IP is the bridge's local network address.
	IP string
	// Port is the bridge's HTTPS port, defaulting to 443 when the
	// discovery source did not specify one.
	Port int
}
