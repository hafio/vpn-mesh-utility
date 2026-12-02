package api

import (
	"sync"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// Hub fans config events, nudges that the mesh view changed, challenges and
// UDP retries out to the agents' SSE streams. Each node has at most one stream: a new subscription
// ends the previous one, so an agent that reconnected through a proxy which
// kept the old connection open does not leak streams. Events are
// latest-wins: a stream that has not consumed its pending event gets the
// newer one instead, because only the newest version matters to the agent;
// pending nudges collapse into one.
type Hub struct {
	mu     sync.Mutex
	subs   map[int64]*subscription
	closed bool
}

type subscription struct {
	// meshID is the node's mesh: a nudge reaches only that mesh's streams.
	meshID int64
	events chan proto.ConfigEvent
	mesh   chan struct{}
	// challenge carries the nonce of a challenge to the node's session
	// holder (amendment A50), latest-wins like events.
	challenge chan string
	// udpRetry carries a request to try UDP again (amendment A60),
	// latest-wins.
	udpRetry chan proto.UDPRetryEvent
	done     chan struct{}
	once     sync.Once
}

// Stream is what a subscription delivers: Events config events, Mesh a
// nudge when its mesh's view changed, Challenge a challenge to the node's
// session holder, UDPRetry a request to try UDP again; Done closes when the
// stream must end (replaced, kicked or shutdown).
type Stream struct {
	Events    <-chan proto.ConfigEvent
	Mesh      <-chan struct{}
	Challenge <-chan string
	UDPRetry  <-chan proto.UDPRetryEvent
	Done      <-chan struct{}
}

func (s *subscription) end() { s.once.Do(func() { close(s.done) }) }

// NewHub returns an empty hub.
func NewHub() *Hub { return &Hub{subs: map[int64]*subscription{}} }

// Subscribe registers the stream of node, of meshID, ending any previous
// one. cancel unregisters and must always be called.
func (h *Hub) Subscribe(node, meshID int64) (Stream, func()) {
	s := &subscription{meshID: meshID, events: make(chan proto.ConfigEvent, 1), mesh: make(chan struct{}, 1), challenge: make(chan string, 1),
		udpRetry: make(chan proto.UDPRetryEvent, 1), done: make(chan struct{})}
	h.mu.Lock()
	if h.closed {
		s.end()
	} else {
		if old := h.subs[node]; old != nil {
			old.end()
		}
		h.subs[node] = s
	}
	h.mu.Unlock()
	st := Stream{Events: s.events, Mesh: s.mesh, Challenge: s.challenge, UDPRetry: s.udpRetry, Done: s.done}
	return st, func() {
		h.mu.Lock()
		if h.subs[node] == s {
			delete(h.subs, node)
		}
		h.mu.Unlock()
		s.end()
	}
}

// Notify delivers each node's event to its stream, if it has one.
func (h *Hub) Notify(events map[int64]proto.ConfigEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for node, ev := range events {
		s := h.subs[node]
		if s == nil {
			continue
		}
		// Only Notify sends, under h.mu, so draining then sending cannot
		// block.
		select {
		case <-s.events:
		default:
		}
		s.events <- ev
	}
}

// NotifyMesh nudges every stream of meshID: its mesh view changed
// (amendment A38).
func (h *Hub) NotifyMesh(meshID int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.subs {
		if s.meshID != meshID {
			continue
		}
		select {
		case s.mesh <- struct{}{}:
		default: // a nudge is already pending
		}
	}
}

// Challenge delivers a challenge's nonce to node's stream, if it has one
// (amendment A50).
func (h *Hub) Challenge(node int64, nonce string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.subs[node]
	if s == nil {
		return
	}
	select {
	case <-s.challenge:
	default:
	}
	s.challenge <- nonce
}

// UDPRetry delivers a request to try UDP again to node's stream (amendment
// A60), and reports whether it has one.
func (h *Hub) UDPRetry(node int64, ev proto.UDPRetryEvent) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.subs[node]
	if s == nil {
		return false
	}
	select {
	case <-s.udpRetry:
	default:
	}
	s.udpRetry <- ev
	return true
}

// Kick ends node's stream: the node was disabled or removed.
func (h *Hub) Kick(node int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.subs[node]; s != nil {
		s.end()
		delete(h.subs, node)
	}
}

// Close ends every stream and refuses new ones; the server is shutting down.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for node, s := range h.subs {
		s.end()
		delete(h.subs, node)
	}
}

// Subscribers reports how many streams are open.
func (h *Hub) Subscribers() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subs)
}
