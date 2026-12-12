# Changelog

All notable changes to MossSpore are documented here. Format loosely follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); the project uses
semantic versioning. Most releases track a moss runtime bump; the moss changelog
has the transport/protocol detail.

## [Unreleased]

### Added
- **Onion relay (`onion_relay`).** A spore can relay other people's onion
  routes, so Mosh can run relays of its own for calls where no relay
  learns both ends. The block is Moss's `onion_relay`, passed through
  unchanged: `enabled`, `max_bandwidth_kbps`, `operator` (relays Mosh runs
  set `mosh`) and `fast` for a fast relay (`issuer_key`, `issuer_name`,
  `certificate`, `pass_kbps`, `spent_path`). It is off by default, and a
  config without it behaves exactly as before. The spore refuses to start
  on a negative budget, a fast block without its issuer or a 72-byte
  certificate, or a fast relay whose `max_bandwidth_kbps` cannot carry one
  call: a call holds two passes per relay, 1024 KiB/s each by default, and
  the owner limit caps fast passes too, so budget 2048 per concurrent
  full-rate call. Spent tokens default to `spent-tokens` beside the
  identity file, so a restart still refuses a replayed token.
- **Environment variables for hosts without a config file.** Flux can set
  environment variables but not mount a config file, so a spore there ran
  on the defaults: a random Moss port Flux does not map, and no onion
  relaying. `MOSSSPORE_LISTEN_PORT`, `MOSSSPORE_ONION_RELAY`,
  `MOSSSPORE_ONION_OPERATOR`, `MOSSSPORE_ONION_MAX_KBPS` and
  `MOSSSPORE_RELAY_MAX_KBPS` now override those fields over the config file
  or the defaults; CLI flags still win. An unset variable changes nothing,
  and a value that does not parse stops the spore at startup.
- **`--relay-id <identity file>`** prints the spore's relay id, the 32-byte
  hex node id a fast relay certificate is issued for, and exits without
  starting the node. It only reads the file: a missing or damaged identity
  is an error rather than a new identity.

### Changed
- **Bundled moss → 70c8b65 (v0.9.0 plus main through 2026-12-06).** Moss
  is compiled into the binary: rebuild and redeploy the binary or image to
  pick up the runtime, a restart alone keeps the old one. What a relay gains:
  - **Onion relaying (moss #39-#43).** Moss can now carry other people's
    onion routes, rendezvous mailboxes and Privacy Pass fast routes. A node
    relays none of it unless its owner opts in (`onion_relay`, under
    Added), so a spore without the block floods an advert saying it does
    not relay and forwards no onion traffic. The advert envelope changed twice in the range (labels v4
    and v5), so relays and clients that use onion routes move together.
  - **Reachability.** A port-mapping probe left over from before a restart
    no longer overwrites the new listener's address, and a drifting
    hole-punch sample no longer marks a confirmed public node unreachable
    without the inbound recheck.
  - **Anonymous rooms (moss #37, #38).** Guests look again as soon as they
    lose their host and skip a stopped host's record quickly, which shortens
    the gap a pinned core sees when a host restarts. The new
    `nat.assume_public_reachable` Moss option, for known-public operators
    and loopback tests, is not exposed in the spore config.
  - **Shared-IP relay introductions (moss #35).** A relay now introduces
    endpoints however many sessions share one public IP, refusing only
    graylisted peers. Before, a relay refused the fourth session from one
    address, which broke two household devices on one core. Spores used as
    pinned cores for anonymous rooms (moss #36) need this; they need nothing
    from #36 itself.
  - **Memory per peer.** Inbound packet queues used to reserve their full
    slot count up front, 3-6 MiB per connected peer on a public relay, so a
    256 MiB memory limit killed the process at about 70 peers. Queues now
    allocate on first payload and are bounded by bytes.
  - **TCP dials.** Overlapping TCP dials to one identity are coalesced, so
    two workers dialing the same peer no longer leave each side holding an
    unmatched half.
  - **DHT.** A DHT socket that dies no longer panics the process; the
    source is replaced with a doubling back-off.
  - **Dependencies.** `anacrolix/multiless` v0.4.0 and `anacrolix/sync`
    v0.5.0, the same code released under its MPL-2.0 licence file. The
    onion stack adds `lightningnetwork/lightning-onion` v1.4.0 with its
    `btcd` and `decred/secp256k1` modules, and `aead/chacha20`.

  The rest of the range is endpoint work (waiting mode, relay recovery at
  the endpoints of a relayed session, opening onion routes) that a spore,
  which forwards traffic and subscribes to nothing, does not run.

### Security
- **`/info` no longer lists the spore's peers to the world.** It returned
  Moss's full mesh state to any caller, so a spore whose monitor port is
  public, as on Flux, told anyone the address and key of every node it was
  connected to. Now only a loopback caller with no proxy forwarding header
  reads it all, which behind Docker's port mapping (Flux, Fly, the image) is
  nobody; everyone else gets the `/api/summary` view, with counts and health
  but no addresses.

### Fixed
- **A relay spore tells every session where to relay.** Moss withheld the
  spore's onion advert from a device scored below the peer-exchange floor,
  as every device but the first behind one household IP is, so that
  device's anonymous calls never connected. Built on Moss b740d62, the spore
  now hands its own advert and the relay adverts it knows to every session
  but a graylisted one.

## [0.8.4] - 2026-09-20

### Changed
- **Bundled moss → 27dcdd3, the commit past v0.8.30: masq, and the long-run
  goroutine-leak fix.** Nothing else in this release changes how a spore
  behaves; take it at the next restart you were going to do anyway.
  - **Masq, on by default.** Every peer-to-peer TCP leg now rides a
    Chrome-shaped uTLS stream, and the plain Noise TCP ear is gone. A relay
    is a public ear, and a plain TCP listener is a fingerprint an on-path
    DPI can reset — masq removes it. Two stock nodes interoperate without
    coordinating anything (shared default cover SNI). The trade is
    deliberate: peers from before masq can no longer connect over TCP; UDP
    paths are unchanged.
  - **The goroutine-leak fix.** The UDP write path carries no write
    deadline, so a full send buffer parks the writer holding the write
    mutex; on the measured box a parked query wedged the batch wait (a
    150-minute overlay stall) and bootstrap dials leaked 266k goroutines
    over 5 hours. The fix bounds the waiters: 4s per query, 12s per batch,
    ctx.Done in the bootstrap loop. The parked syscall itself stays
    unbounded upstream — the documented next escalation there is a write
    deadline on the UDP socket.
  - Also riding: the masq accept-loop race that could crash the host, a
    nil-context guard on the dial path, and Windows wintun fixes.

  Pinned to the commit, not a tag: upstream has not cut v0.8.31 yet, and
  waiting for it costs a relay the leak fix. Same exception mosh documented
  on its own bump.

## [0.8.3] - 2026-07-29

**Nothing in this release changes how a spore behaves.** It exists so the
bundled runtime does not drift; there is no reason to restart a healthy relay
for it. Take it at the next restart you were going to do anyway.

### Changed
- **Bundled moss v0.8.16 → v0.8.18.** Neither version in between touches a path
  a spore uses:

  - v0.8.17 adds `Moss_Version`, for hosts that resolve the shared library by
    path at runtime and can end up loading an old copy. A spore links moss as a
    Go module, so it cannot have that problem.
  - v0.8.18 stops application delivery from stalling the read loop. That path
    begins at `deliverLocal`, which returns immediately unless the node is a
    local subscriber to the channel — and a spore subscribes to nothing. It
    relays payloads through `handleRelayData` instead, which never enters the
    delivery queue. The fix matters to clients; on a relay it is inert.

  What did fix relays was v0.8.16 (the UDP-close panic that took whole
  processes down, plus topic rendezvous), and 0.8.2 already carries it.

## [0.8.2] - 2026-07-28

### Changed
- **Bundled moss → v0.8.16: a closing UDP session no longer kills the daemon.**
  The listener read loop and a session close race, and the loser sent on a
  channel that had just been closed — `panic: send on closed channel`. moss is
  linked in as a shared library, so that panic took the whole spore process
  down, not one session. A relay closes sessions constantly, which made this the
  single likeliest cause of an unexplained restart.

  The same bump fixes topic rendezvous, which spores serve on behalf of the
  fleet. Across 14 days of telemetry, 86% of all lookups queried an empty
  routing table and found nothing; with a populated one, 22% found a subscriber
  and 90% of those reached it. Two causes, both fixed: the table was seeded only
  by a 30s timer while clients look within seconds of startup, and a mesh full
  of peers grafted-but-unconfirmed read as complete — suppressing both discovery
  and the grafting of the one peer actually on the topic. On a live pair,
  inbound PRUNEs went 16,933 to 0 and average routing contacts 0 to 7.78.

  New telemetry rides along: `seed_*` counters name which gate empties a routing
  table, and `topic_key`/`topic_keys` let a lookup and a store be compared
  rather than assumed to agree.

## [0.8.1] - 2026-07-17

### Changed
- **Bundled moss → v0.8.14: relays stopped drowning each other.** A spore with
  seven peers was taking 21,808 supernode announcements in two minutes — against
  29 pings — and silently discarding 142,125 packets a minute at 2% capacity.
  Disagreeing nodes forwarded their own unverifiable view of a peer back and
  forth forever, each correction going to every peer they had; the flood stalled
  the synchronous read loop, the stream buffer filled, and everything behind it
  was dropped without a trace. The pings among them are why sessions died at six
  misses with the connection healthy. Fixed in three layers: do not re-tell what
  we cannot vouch for (v0.8.8), survive a peer that floods us anyway (v0.8.9),
  and stop redialling a peer that connects and then goes silent (v0.8.10). Links
  between spores on this build show zero six-miss deaths and a median session
  life of 632s, against 37s before.
- moss v0.8.3-v0.8.5 are retracted and must not be bundled: they carry a session
  goodbye that tore down live links. See the moss changelog.

### Added
- Fleet telemetry a spore can be judged by: `stream_drops` (packets thrown away
  for want of buffer — an overflow hook had sat uninstalled in the tree, so these
  had never once been counted), `in_<envelope_type>` (what is arriving, which is
  how the flood got a name), `peer_capacity_pct` / `relay_capacity_pct` with
  their denominators (8 peers is half-idle at MaxPeers=16 and wedged at
  MaxPeers=8 — a spore at 90% warns), and `peer` on `session_end` (so both halves
  of one link can be joined; from inside one node "zero packets arrived" cannot
  be told from "they never sent").

## [0.7.2] - [0.8.0] - 2026-07-16 — 2026-07-17

These shipped without changelog entries; recorded here after the fact. Each is a
moss runtime bump, and the moss changelog carries the detail.

### Changed
- moss v0.7.2–v0.7.6: NAT classification stopped stealing a public node's road to
  reachable; the relay became a fallback rather than a terminus; the overlay
  learned to bootstrap itself, to name the path that opens every session, and to
  stop draining its own routing table.
- moss v0.7.7–v0.7.9: the overlay left the hot path — a Kademlia lookup per peer
  per tick was adding ~12s to every connect, which players felt as the stall; the
  node stopped redialling peers it already held (a storm of ~1.7 sessions/second,
  95% of them duplicates closed on arrival); and sessions began counting what
  actually arrives, since a UDP write succeeds locally whether or not anyone
  receives it.
- moss v0.8.0: duplicate sessions are decided by transport, the one fact both ends
  agree on. A bootstrap race leaves each side holding two sessions in the same
  direction, and diverging choices left the loser's half a ghost.

## [0.7.1] - 2026-07-16

### Changed
- Bundled moss → v0.7.1: **a node can finally classify its own NAT.** Fleet
  telemetry showed every event carrying `observations=1` and ~89% of connect
  attempts failing at ~10s each — the same bug. A node never had the two vantage
  points symmetric NAT requires (the gossip binding reply echoed back the
  asker's own port; STUN stopped at the first server), so `nat_type` stayed
  `unknown` forever and the relay-preference gate — which needs both ends known
  symmetric — never fired. Relay selection also now asks the overlay where a
  peer is attached instead of guessing which neighbour might reach it.

## [0.7.0] - 2026-07-16

### Changed
- **Bundled moss → v0.7.0: a spore is now the overlay's core.** A publicly
  reachable spore holds Kademlia buckets and answers the lookups that let two
  peers on a sparse channel find each other at all — the gap that made game
  lobbies invisible once the shared substrate diluted every topic among
  hundreds of unrelated peers. Leaves cannot serve this: a lookup can only be
  delivered to a node that can be dialed, so **the relay fleet has to be
  upgraded for clients to benefit**. Records are keyed by the opaque room topic,
  so a spore holding one still cannot tell which room or game it belongs to.
- moss v0.7.0 also ships per-attempt connectivity telemetry (`nat_attempt`,
  `topic_rendezvous`, `session_end`) — no addresses — and fixes the FFI dropping
  the Axiom config, which is why no desktop client had ever reported.

## [0.6.16] - 2026-07-16

### Fixed
- **Bundled moss → v0.6.24, which reverts a NAT hole-punch regression.** moss
  v0.6.22/v0.6.23 — shipped in MossSpore **v0.6.14 and v0.6.15** — dropped the
  UDP session a node keeps with its bootstrap peers, breaking direct P2P
  between NAT'd peers (every moss node answers an `observe` request over that
  session — a built-in STUN — and those observations drive NAT classification
  and hole-punch port prediction). **Anyone on v0.6.14/v0.6.15 should upgrade.**

### Added
- `/api/summary` and the dashboard now report the bundled **moss version** and
  **build revision** (from the Go build info, which is reliable even on a
  from-source build with no release ldflags). Makes it possible to confirm
  exactly which moss a deployment is running — e.g. whether a Flux build
  actually picked up the latest commit.

## [0.6.15] - 2026-07-16

### Changed
- Bundled moss → v0.6.23 (**symmetric-NAT flap, real fix**: bootstrap now dials
  a public supernode TCP-first instead of racing a UDP session against it, so a
  node behind symmetric NAT — e.g. a Flux container — forms one stable TCP link
  per supernode instead of being pruned every ~38s. v0.6.14's dialer-side
  preference alone was insufficient because the supernode latched onto the
  raced UDP session on its own).

## [0.6.14] - 2026-07-16

### Added
- **Status dashboard at `/`.** The monitor port now serves a self-contained
  (no external assets) status page that polls a new sanitized `/api/summary`
  endpoint every few seconds — peer/relay counts, NAT type, supernode state,
  uptime, version. When the port is mapped to a public URL (e.g. a Flux
  deployment), the summary deliberately omits peer/known-peer addresses,
  `peer_details`, `advertised_addr` and the full public key, so the mesh is
  not deanonymized; `node_id` is a short prefix. `/info` is unchanged for
  local tooling.

### Changed
- Bundled moss → v0.6.22 (**symmetric-NAT flap fix**: a node behind symmetric
  NAT — e.g. a container on Flux — no longer drops its supernodes every ~38s;
  duplicate-session dedup now keeps the stable TCP link instead of letting a
  dead-return-path UDP session replace it).

## [0.6.13] - 2026-07-16

### Changed
- **Axiom shipping is now on by default**, with a baked ingest-only fleet
  token. A spore reports to the shared `moss-events` dataset even when it runs
  on `DefaultConfig` with no config file — the case for a Flux build that just
  executes the binary, which previously shipped nothing and was invisible.
  An explicit `[axiom]` block still overrides the token/dataset/endpoint/
  service; opt out entirely with `"axiom": {"disabled": true}`. The token is
  write-only and already present in the desktop clients, so this adds no
  exposure.

## [0.6.12] - 2026-07-16

### Added
- **Veil DPI-mask bearer configurable on a spore** (`[veil]` block). A public
  relay sets `role="listener"` with a `cover_sni` to front the mesh as
  ordinary HTTPS; a spore behind DPI lists veil-fronted relays under
  `relays` (`{addr, cover_sni, pubkey}`) to bootstrap through the masked
  tunnel when its plain UDP/TCP paths are throttled (e.g. RU TSPU). Off by
  default.

### Changed
- Bundled moss → v0.6.21 (Veil dialer integration: the mesh now bootstraps
  through the DPI-mask bearer, not just listens on it).

## [0.6.11] - 2026-07-15

### Added
- **Ships errors and node-stats to Axiom.** New `[axiom]` config block (`token`,
  `dataset`, `endpoint`, `service`) mapped into moss, so each spore reports its
  own failures and periodic peer/supernode/relay counts to a central dataset for
  fleet observability. Disabled unless a token is set.

### Changed
- Bundled moss → v0.6.18 (public Axiom config + `node_stats` emitter; telemetry
  on by default).

## [0.6.6] - [0.6.9] - 2026-07-15

### Changed
- Rolling moss runtime bumps across the shared-substrate reliability line:
  - v0.6.9 → moss v0.6.15 (explicit peer targets, neutral dial ranking).
  - v0.6.8 → moss v0.6.13 (relay-route leak fix).
  - v0.6.7 → moss v0.6.12 (supernode connection-glare fix).
  - v0.6.6 → moss v0.6.11 (client-flapping fix, `peer_details`).

## [0.6.0] - 2026-07-15

### BREAKING
- **Shared-substrate migration.** A spore now supports the whole mesh network
  regardless of `mesh_id`: `mesh_id` became a room (pub/sub namespace) layered on
  a shared substrate, so a spore relays and discovers for every room, not one.
  The default config is roomless. `relay_mesh` is deprecated (accepted, ignored).
  Wire-incompatible with the pre-substrate line — deploy the fleet together.

### Added
- Network-wide telemetry aggregation and geo-region mapping surfaced by the
  gateway; embedded binary; Flux-Orbit-friendly single-repo build.
