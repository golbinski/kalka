# PeerJS compatibility

kalka signals over the PeerJS server protocol, so one client works against
three servers: the public PeerJS cloud, a stock `peerjs-server`, and
`kalka-rendezvous` (spec §9). This note records how those servers behave
where the specification depends on it. Everything here was measured, not
taken from documentation; the source of each fact is given.

## Signaling

Taken from the `peer` 1.0.2 source (1.1.0-rc.2 behaves the same):

- Endpoint `<path>peerjs?key=&id=&token=`. The server answers `OPEN`, or
  `ID-TAKEN` for an id already held with another token.
- The server sets `src` on relayed messages.
- A message to an absent id is queued; the sender gets `EXPIRE` after
  `expire_timeout` (5 s) plus up to one 1 s sweep.
- A client silent for `alive_timeout` (90 s) is dropped.

kalka's client (`internal/rtc`) is about 200 lines on
`coder/websocket`. It does not use `peerjs-go`, whose last release builds
on `pion/webrtc` v3 and implements the browser data protocol kalka does
not need.

## The public cloud is stricter

The public PeerJS cloud refuses messages that stock `peerjs-server`
passes on:

- **OFFER.** It closes the sender's socket (close code 1008), without
  relaying, when the payload lacks `label` or `serialization`, or when the
  SDP lacks a data channel (`m=application`), ICE credentials or a
  fingerprint. The last two may stand for the whole session or for the
  medium. `reliable` is optional.
- **ANSWER and CANDIDATE.** It passes them on, in both directions, only
  for a `connectionId` that one of the two peers offered the other before.
  Others are dropped, and nobody is told.

This was found by recording the WebSocket frames of the official PeerJS
1.5.5 browser client, comparing them field by field with kalka's, and
toggling each field against the cloud, last on 2027-01-01. The cloud is run
by others and its rules change without notice. It treats the same frames
alike from a browser and from kalka.

So kalka's OFFER carries `serialization: "raw"` next to `label:
"kalka/1"`, and its question whether a peer is online is an OFFER too
(below). `kalka-rendezvous` applies the cloud's rules, so that a client
passing kalka's own tests also passes the cloud.
`TestOfferShapeForPeerJSCloud` pins the fields; the `TestCloud` tests check
the live cloud, once a day in CI:

```sh
KALKA_CLOUD_TEST=1 go test ./internal/rtc/ -run '^TestCloud'
```

The Go WebSocket handshake is accepted by the cloud.

## Offline detection

Dialing an absent peer fails with "peer is offline" after about 5.6 s
through stock `peerjs-server` (the expire timeout plus the sweep), and
after about 5.3 s through the public cloud. With `kalka-rendezvous` the
timeout is configurable.

Asking whether a peer is online (§9.3) has the same latency when it is not.
The question is an OFFER with the least SDP the cloud accepts, under a
connection id that begins with `probe_`. A kalka that gets it opens no
connection: it answers at once with an empty CANDIDATE under the same id.

## Closing a connection

Closing a peer connection right after the last send can lose that message:
SCTP aborts the association with it still queued ("abort chunk"). A side
that ends a session therefore waits for the other's `bye` (up to 5 s)
before closing, and checks that need only an earlier message are made
before the exchange goes on (spec §8.3).

## ICE

`transport.ResolveICE` uses the configured servers, else
`GET <origin>/kalka/ice`, else defaults (spec §9.4). For `peerjs-cloud`
the defaults are those the PeerJS client library 1.5.5 ships: Google STUN
plus `turn:{eu,us}-0.turn.peerjs.com:3478` with the public `peerjs`
credentials, read from the package.

## Networks that block UDP

With a TURN server reachable on 443, set in each side's `config.yaml`:

```yaml
rendezvous: wss://<server>/
relay_only: true
ice_servers:
  - urls: ["turns:<server>:443?transport=tcp"]
    username: <u>
    credential: <p>
```

`kalka-rendezvous` serves TURN over TLS with `--tls-cert`
([rendezvous.md](rendezvous.md)).
