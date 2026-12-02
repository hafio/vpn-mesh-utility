package proto

import "github.com/hafio/vpn-mesh-utility/internal/validate"

// EventUDPRetry is the SSE event that asks an agent to try UDP again with
// hubs it reaches over the TCP fallback (amendment A60); its data is a
// UDPRetryEvent.
const EventUDPRetry = "udp_retry"

// maxRetryHubs caps the hubs one UDPRetryEvent names.
const maxRetryHubs = 64

// UDPRetryEvent names the hubs an agent dials on their endpoints again, of
// those it reaches over the TCP fallback (amendment A60).
type UDPRetryEvent struct {
	Hubs []string `json:"hubs"`
}

// Valid reports whether the event names one to maxRetryHubs hubs, each by a
// node name.
func (e UDPRetryEvent) Valid() bool {
	if len(e.Hubs) == 0 || len(e.Hubs) > maxRetryHubs {
		return false
	}
	for _, h := range e.Hubs {
		if _, err := validate.Name("hubs", h); err != nil {
			return false
		}
	}
	return true
}
