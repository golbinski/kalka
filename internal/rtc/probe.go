package rtc

import (
	"context"
	"strings"

	"github.com/pion/webrtc/v4"

	"github.com/golbinski/kalka/internal/peerjs"
	"github.com/golbinski/kalka/internal/transport"
)

// probePrefix begins the connection id of a probe; no session has such an
// id.
const probePrefix = "probe_"

// probeOffer is the SDP of a probe: the least that the public PeerJS cloud
// accepts as an offer. Nobody connects with it.
const probeOffer = "v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\n" +
	"m=application 9 UDP/DTLS/SCTP webrtc-datachannel\r\nc=IN IP4 0.0.0.0\r\n" +
	"a=ice-ufrag:prob\r\na=ice-pwd:probeprobeprobeprobepro\r\n" +
	"a=fingerprint:sha-256 00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00\r\n" +
	"a=setup:actpass\r\na=mid:0\r\na=sctp-port:5000\r\n"

type probe struct {
	peer   string
	result chan transport.Presence
}

// endOfCandidates is the answer to a probe: a well-formed CANDIDATE that any
// WebRTC stack treats as harmless.
func endOfCandidates() *webrtc.ICECandidateInit {
	mid, idx := "0", uint16(0)
	return &webrtc.ICECandidateInit{Candidate: "", SDPMid: &mid, SDPMLineIndex: &idx}
}

// Probe asks whether dst is connected to the rendezvous, without setting up
// a peer connection. The question is an OFFER, because the public cloud
// passes on nothing else between two peers that have no connection yet. A
// kalka peer answers at once; a server reports an absent id with EXPIRE
// after its expire timeout (about 5 s). Give ctx a deadline.
func (e *Endpoint) Probe(ctx context.Context, dst string) transport.Presence {
	id := probePrefix + newConnID()[3:]
	pr := &probe{peer: dst, result: make(chan transport.Presence, 1)}
	e.mu.Lock()
	e.probes[id] = pr
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		delete(e.probes, id)
		e.mu.Unlock()
	}()
	sdp := &webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: probeOffer}
	if err := e.send(peerjs.Offer, dst, sigPayload{ConnectionID: id, SDP: sdp, Label: transport.Label, Serialization: "raw"}); err != nil {
		return transport.Unknown
	}
	select {
	case r := <-pr.result:
		return r
	case <-ctx.Done():
		return transport.Unknown
	case <-e.done:
		return transport.Unknown
	}
}

// onProbe handles a probe and the answer to one; it reports whether m was
// one.
func (e *Endpoint) onProbe(typ, src, connID string) bool {
	if !strings.HasPrefix(connID, probePrefix) {
		return false
	}
	if typ == peerjs.Offer {
		_ = e.send(peerjs.Candidate, src, sigPayload{ConnectionID: connID, Candidate: endOfCandidates()})
		return true
	}
	e.mu.Lock()
	pr := e.probes[connID]
	e.mu.Unlock()
	if pr != nil && pr.peer == src && typ == peerjs.Candidate {
		select {
		case pr.result <- transport.Online:
		default:
		}
	}
	return true
}
