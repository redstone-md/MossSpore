# MossSpore

[![CI](https://github.com/redstone-md/MossSpore/actions/workflows/ci.yml/badge.svg)](https://github.com/redstone-md/MossSpore/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-brightgreen)](LICENSE)
[![Moss](https://img.shields.io/badge/powered%20by-Moss-2ea44f)](https://github.com/redstone-md/moss)

> **Run a Spore, grow the Moss.**
>
> MossSpore is a lightweight, headless relay daemon for the Moss P2P mesh protocol.
> Each instance is a new point of presence — it relays traffic, coordinates routes,
> and fills coverage gaps. Launch-and-forget infrastructure for a decentralised world.

---

## One-line Install

```bash
curl -sSL https://raw.githubusercontent.com/redstone-md/MossSpore/main/install.sh | sh
```

Detects your OS and architecture, downloads the latest release binary to `/usr/local/bin`,
creates a default config, and optionally sets up a systemd service.

Works on **Linux** (amd64 / arm64) and **macOS** (Intel / Apple Silicon).

Prefer Docker or Fly.io, or need to know which ports to open? See
[docs/running-a-spore.md](docs/running-a-spore.md) — a 2-minute guide
covering VPS install, Docker, and Fly.io.

---

## Quick Start

```bash
# 1. One-command install (Linux / macOS)
curl -sSL https://raw.githubusercontent.com/redstone-md/MossSpore/main/install.sh | sh

# 2. Start the relay
sudo systemctl start mossspore

# 3. Check that it's alive
curl http://127.0.0.1:9800/health
# → {"status":"ok","nat_type":"port_restricted_cone"}

# 4. Or run directly (no service)
mossspore --mesh-id my-mesh --identity-path ~/.mossspore/identity.key
```

---

## The Spore

In biology, a spore is the smallest self-sufficient unit of a fungus or moss. It
drifts on the wind, lands on bare ground, and grows into a new patch — expanding
the organism across the landscape.

MossSpore is the digital equivalent.

A spore does not generate user traffic. It **relays**, **routes**, and **extends**
the mesh. Each running MossSpore instance is another node on the network that helps
peers behind NATs reach each other, propagates gossip, and makes the whole system
more resilient.

| Biological spore | MossSpore |
|---|---|
| Carried by wind to new terrain | Discovered via trackers / LAN / static peers |
| Roots and becomes part of a colony | Connects and becomes a mesh relay node |
| Requires no external care | Zero configuration, runs headless |
| Expands the organism's range | Extends network coverage and redundancy |

---

## Quick Start

```bash
# 1. Build
git clone https://github.com/moss/MossSpore
cd MossSpore
make build

# 2. Run (zero-config, ephemeral identity)
./build/mossspore --mesh-id my-mesh

# 3. Check that it's alive
curl http://127.0.0.1:9800/health
# → {"status":"ok","nat_type":"public"}
```

**Run a Spore, grow the Moss.** That single command turns your machine into a
mesh relay node. No account, no registration, no central server.

---

## Installation

### One-line install (recommended)

```bash
curl -sSL https://raw.githubusercontent.com/redstone-md/MossSpore/main/install.sh | sh
```

This downloads the latest pre-built binary for your platform, installs it to `/usr/local/bin`,
and interactively asks whether you want a systemd service.

### From source

```bash
go build -o /usr/local/bin/mossspore ./cmd/mossspore
```

### Cross-compile

```bash
make build-linux    # → build/mossspore-linux-amd64
make build-windows  # → build/mossspore-windows-amd64.exe
make build-darwin   # → build/mossspore-darwin-arm64
```

Binaries are statically linked and require no runtime dependencies.

---

## Configuration

MossSpore works out of the box with sensible defaults tuned for relay operation.
By default a spore joins the shared relay mesh `moss-relay/1` — you do NOT set
`mesh_id` for that (relay-mesh mode overrides it; see [Relay-mesh mode](#relay-mesh-mode)).
Override anything else via a JSON config file:

```json
{
  "relay_mesh": { "enabled": true },
  "listen_port": 4001,
  "identity_path": "/var/lib/mossspore/identity.key",

  "relay": {
    "enabled": true,
    "max_bandwidth_kbps": 2048,
    "max_sessions": 200
  },

  "monitor": {
    "enabled": true,
    "listen": ":9800"
  }
}
```

> To run a standalone spore on a private mesh instead, opt out with
> `{ "relay_mesh": { "enabled": false }, "mesh_id": "my-private-mesh" }` — otherwise
> any `mesh_id` you set is silently replaced by `moss-relay/1`.

```bash
mossspore --config /etc/mossspore/config.json
```

### Options

| Field | Type | Default | Description |
|---|---|---|---|
| `mesh_id` | `string` | `moss-relay/1` (via relay-mesh mode; `global` only when opted out) | Mesh network identifier. **Ignored in relay-mesh mode** (the default) — set `relay_mesh.enabled=false` to honor it |
| `psk` | `string` | `""` | Pre-shared key (64 hex chars, 32 bytes) |
| `listen_port` | `int` | `0` (OS-assigned) | Peer connection port |
| `max_peers` | `int` | `200` | Maximum concurrent direct peers |
| `identity_path` | `string` | `~/.local/share/mossspore/identity.key` (auto) | Path to persist Ed25519 + Noise identity — always on, see [Identity Persistence](#identity-persistence) |
| `lan_discovery` | `bool` | `true` | LAN multicast peer discovery |
| `trackers` | `[]string` | Moss defaults | BitTorrent tracker announce URLs |
| `static_peers` | `[]string` | `[]` | Always-connect peer addresses |
| `announce_interval_sec` | `int` | `120` | Tracker re-announce interval |
| `bootstrap_timeout_sec` | `int` | `5` | Initial bootstrap timeout |
| `relay.enabled` | `bool` | `true` | Volunteer as relay / supernode |
| `relay.max_bandwidth_kbps` | `int` | `1024` | Relay throughput cap |
| `relay.max_sessions` | `int` | `100` | Max concurrent relay sessions |
| `relay.session_ttl_sec` | `int` | `1800` | Inactive session TTL |
| `relay.min_uptime_sec` | `int` | `60` | Grace period before supernode promotion |
| `nat.upnp` | `bool` | `true` | UPnP IGD port mapping |
| `nat.natpmp` | `bool` | `true` | NAT-PMP port mapping |
| `nat.pcp` | `bool` | `true` | PCP port mapping |
| `nat.hole_punch_attempts` | `int` | `3` | UDP hole-punch retries |
| `transport.high_throughput` | `bool` | `true` | Large buffers for relay traffic |
| `monitor.enabled` | `bool` | `true` | Enable monitoring HTTP endpoint |
| `monitor.listen` | `string` | `:9800` | Monitoring endpoint address |
| `onion_relay.enabled` | `bool` | `false` | Relay other people's onion traffic — see [Onion relay](#onion-relay) |
| `onion_relay.max_bandwidth_kbps` | `int` | `256` (Moss) | Cap on all onion forwarding, fast passes included; separate from `relay.max_bandwidth_kbps` |
| `onion_relay.operator` | `string` | `""` | Who runs the relay, at most 64 bytes; relays Mosh runs set `mosh` |
| `onion_relay.fast` | `object` | none | Fast relay: `issuer_key`, `issuer_name`, `certificate`, `pass_kbps` (`1024`), `spent_path` (`spent-tokens` beside the identity) |
| `relay_mesh.enabled` | `bool` | `true` | Join the shared relay mesh `moss-relay/1`, overriding `mesh_id` — see [Relay-mesh mode](#relay-mesh-mode). Set `false` for a standalone single-mesh spore |
| `auto_update.enabled` | `bool` | `false` | Automatic binary updates — off by default; safe to enable for hands-off fleets |
| `auto_update.interval` | `string` | `"24h"` | Update check interval |
| `verbose` | `bool` | `false` | Debug-level logging |

### Environment variables

A host that can set environment variables but cannot mount a config file,
such as Flux, configures the few fields a call relay needs through these.
They apply over the config file, or over the defaults when there is none,
and `--mesh-id`/`--listen-port` still win over them. An unset variable
changes nothing; a value that does not parse, including an empty one, stops
the spore at startup with an error naming the variable.

| Variable | Field | Value |
|---|---|---|
| `MOSSSPORE_LISTEN_PORT` | `listen_port` | `0` to `65535` |
| `MOSSSPORE_ONION_RELAY` | `onion_relay.enabled` | `on`/`off`, `true`/`false` or `1`/`0`, any case |
| `MOSSSPORE_ONION_OPERATOR` | `onion_relay.operator` | up to 64 bytes |
| `MOSSSPORE_ONION_MAX_KBPS` | `onion_relay.max_bandwidth_kbps` | non-negative integer; `0` leaves Moss's default |
| `MOSSSPORE_RELAY_MAX_KBPS` | `relay.max_bandwidth_kbps` | non-negative integer; `0` leaves Moss's default |

The operator and onion budget only matter with the onion relay on, and the
spore checks them by the same rules as the file (see [Onion relay](#onion-relay)).
Flux maps only the ports an app declares, so a spore there needs a fixed
Moss port with the same external and internal number, next to the monitor
on 9800 (Orbit's `APP_PORT`). A Flux component that relays calls for Mosh
sets:

```json
"ports": [65478, 51712],
"containerPorts": [9800, 51712],
"environmentParameters": [
  "MOSSSPORE_LISTEN_PORT=51712",
  "MOSSSPORE_ONION_RELAY=1",
  "MOSSSPORE_ONION_OPERATOR=mosh/flux"
]
```

---

## Relay-mesh mode

By default every spore joins **`moss-relay/1`**, a mesh shared by every
MossSpore instance and by mosh clients that ship a bundled relay-spore
bootstrap list — not whatever mesh `mesh_id` names. This is controlled by
`relay_mesh.enabled` (default `true`) and applied by `Config.Normalize()`,
which runs *after* the config file and environment variables load but
*before* `--mesh-id` / `--listen-port` flags, so an explicit `--mesh-id`
still wins.

Opt a spore out to run it as a standalone relay on a mesh of your choosing:

```json
{ "relay_mesh": { "enabled": false }, "mesh_id": "my-private-mesh" }
```

### Reachability requirement

A spore only becomes a **SuperNode** — a relay other peers can actually
route through — if its peer port (the single UDP+TCP port from
`listen_port`) is reachable from the internet, inbound. Behind a symmetric
NAT or CGNAT the spore still relays fine for its own traffic, but is never
promoted. Check `GET /info`'s `nat_type` and `supernode_ready` (below) to
confirm; promotion happens `relay.min_uptime_sec` (default `60`s) after
startup, once reachability is confirmed.

See **[docs/running-a-spore.md](docs/running-a-spore.md)** for a 2-minute
guide to running a reachable spore via VPS one-line install, Docker, or
Fly.io — including which ports to open for each.

---

## Onion relay

A spore can carry other people's onion routes: Moss's Sphinx routes,
rendezvous mailboxes and fast routes, where no relay learns both ends of a
call. It is off by default, and a spore without the `onion_relay` block
behaves exactly as before. The block is Moss's own and passes through
unchanged; Moss's `docs/API.md` (Onion Routes, Fast relays) has the detail.

```json
"onion_relay": {
  "enabled": true,
  "max_bandwidth_kbps": 4096,
  "operator": "mosh"
}
```

`max_bandwidth_kbps` caps everything the spore forwards for onion routes,
in KiB/s with a second of burst, and is separate from the relay budget in
`relay.max_bandwidth_kbps`. `operator` names who runs the relay so a route
can avoid two relays of one operator; every relay Mosh runs sets `mosh`.

A **fast relay** also carries routes paid for with Privacy Pass tokens,
each on a pass of its own. Clients count it as fast only with a
certificate from the fast relay authority they pin, issued for this
spore's relay id and the token issuer's key. Print the relay id with
`mossspore --relay-id <identity_path>` (see
[Identity Persistence](#identity-persistence)); for a relay Mosh runs, the
issuer's operator passes it to mosh-wake's `src/fast-relay-cert.ts`, which
prints the certificate:

```json
"onion_relay": {
  "enabled": true,
  "max_bandwidth_kbps": 4096,
  "operator": "mosh",
  "fast": {
    "issuer_key": "<base64 RFC 9578 Issuer Public Key>",
    "issuer_name": "<issuer name in the token challenge>",
    "certificate": "<base64 certificate from the fast relay authority>"
  }
}
```

A relay Mosh runs pins `"issuer_name": "mosh-fast-relays"` and the RFC 9578
encoding of mosh-wake's token key as `issuer_key`, the same key Mosh builds
pin.

A call holds two passes at each relay, one per direction, at `pass_kbps`
each (1024 by default), and the owner limit caps fast passes too. So a fast
relay needs `max_bandwidth_kbps` of at least 2048 for every call it should
carry at full rate; the spore refuses to start below one call. Spent tokens
go to `spent_path`, by default `spent-tokens` beside the identity file, so
a restart still refuses a replayed token.

---

## Monitoring API

MossSpore exposes a lightweight HTTP endpoint for health checks and operational
insight. Enabled by default on port `9800`.

### `GET /health`

Liveness check. Returns the detected NAT type.

```json
{
  "status": "ok",
  "nat_type": "port_restricted_cone"
}
```

### `GET /info`

Full mesh node state — peers, relay sessions, subscription channels, NAT profile,
public key — for a loopback caller, such as `curl 127.0.0.1:9800/info` on a
systemd host. Anyone else, and behind Docker's port mapping everyone, gets the
`/api/summary` view instead: the counts and health below plus `node_id`, a
16-hex key prefix, with no peer addresses and no full key, because the full
state lists everyone connected to the spore. A request carrying `Forwarded`,
`X-Forwarded-For` or `X-Real-IP` counts as remote, so a reverse proxy on the
same host that sets one of them keeps the full view local; one that sets none
makes every caller look local. The full view:

```json
{
  "mesh_id": "my-mesh",
  "listen_port": 47001,
  "advertised_addr": "203.0.113.42:47001",
  "nat_type": "public",
  "supernode_ready": true,
  "peer_count": 14,
  "relay_session_count": 3,
  "relay_route_count": 3,
  "public_key": "a1b2c3d4e5f6..."
}
```

### `GET /version`

Build metadata for inventory and debugging.

```json
{
  "version": "0.1.0-dev",
  "commit": "a1b2c3d4",
  "build_date": "2026-05-26T18:00:00Z",
  "go_version": "go1.26.1",
  "os": "linux",
  "arch": "amd64"
}
```

---

## Architecture

```
┌─────────────────────────────────────────────────┐
│                  MossSpore                      │
│  ┌───────────────────────────────────────────┐  │
│  │            Moss Node (moss)               │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐  │  │
│  │  │  P2P     │ │  Relay   │ │ GossipSub│  │  │
│  │  │  Mesh    │ │  Engine  │ │ Pub/Sub  │  │  │
│  │  └──────────┘ └──────────┘ └──────────┘  │  │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐  │  │
│  │  │  NAT     │ │  Noise   │ │ Tracker  │  │  │
│  │  │  Travs.  │ │  Crypt   │ │ Discovery│  │  │
│  │  └──────────┘ └──────────┘ └──────────┘  │  │
│  └───────────────────────────────────────────┘  │
│                                                   │
│  ┌───────────────────────────────────────────┐  │
│  │         Monitor (HTTP :9800)              │  │
│  │   /health    /info    /version            │  │
│  └───────────────────────────────────────────┘  │
│                                                   │
│  ┌───────────────────────────────────────────┐  │
│  │         Event Logger (structured JSON)    │  │
│  │   PeerJoined  SupernodePromoted  Tracker  │  │
│  └───────────────────────────────────────────┘  │
└─────────────────────────────────────────────────┘
```

### Layers

| Layer | Responsibility |
|---|---|
| **Moss Node** | Core P2P runtime — encrypted sessions, NAT traversal, gossip protocol, relay sessions |
| **Monitor** | HTTP health endpoint — `GET /health`, `/info`, `/version` |
| **Event Logger** | Structured JSON logging of lifecycle events |

### Events

MossSpore logs all significant network events as structured JSON, one per line:

```
{"type":"PeerJoined",       "code":1, "detail":"{\"peer\":\"a1b2...\",\"addr\":\"10.0.0.1:47001\"}"}
{"type":"SupernodePromoted","code":3, "detail":"{\"nat_type\":\"public\"}"}
{"type":"TrackerAnnounce",  "code":5, "detail":"{\"candidate_peers\":4,\"connected_peers\":1}"}
```

Consume these with `jq`, `journald`, or any log aggregator for real-time
visibility into mesh health.

---

## Identity Persistence

Each node needs a cryptographic identity (Ed25519 + Noise static keypair).
MossSpore stores it in the file specified by `identity_path`:

```json
{
  "identity_path": "/var/lib/mossspore/identity.key"
}
```

**Persistent identity is on by default.** If you leave `identity_path`
empty, `Config.Normalize()` fills in `~/.local/share/mossspore/identity.key`
rather than generating a throwaway identity — so a spore keeps a stable peer
id / SuperNode identity across restarts even with a bare-bones config. If
the file exists, the identity is loaded; otherwise a new one is generated
and written. Point `identity_path` at durable storage (a systemd
`StateDirectory`, a Docker/Fly volume — see
[docs/running-a-spore.md](docs/running-a-spore.md)) so it actually survives
restarts.

The identity file is 129 bytes: version byte (1) + ed25519 private key (64) +
Noise DH private key (32) + Noise DH public key (32). Keep it secret, keep
it safe.

`--relay-id` prints the node id of an identity file, the full 32-byte hex
public key, and exits without starting the node:

```bash
mossspore --relay-id /var/lib/mossspore/identity.key
```

It only reads the file. A missing or damaged identity is an error, where
starting the spore would replace it with a new one and a new id.

---

## Running as a Service

The [install.sh](install.sh) script handles all of this automatically on Linux:

```bash
curl -sSL https://raw.githubusercontent.com/redstone-md/MossSpore/main/install.sh | sh
```

### Manual systemd (Linux)

```ini
[Unit]
Description=MossSpore P2P Relay Daemon
Documentation=https://github.com/redstone-md/MossSpore
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/mossspore --config /etc/mossspore/config.json
Restart=always
RestartSec=30
User=mossspore
Group=mossspore
StateDirectory=mossspore
MemoryMax=256M

[Install]
WantedBy=multi-user.target
```

### Windows (NSSM)

```batch
nssm install MossSpore "C:\Program Files\MossSpore\mossspore.exe" "--config C:\ProgramData\MossSpore\config.json"
nssm set MossSpore AppStdout C:\ProgramData\MossSpore\stdout.log
nssm set MossSpore AppStderr C:\ProgramData\MossSpore\stderr.log
nssm set MossSpore AppRestartDelay 30000
nssm start MossSpore
```

### Docker / Fly.io

MossSpore ships a [`Dockerfile`](Dockerfile) and [`fly.toml`](fly.toml) for
container deployment — see **[docs/running-a-spore.md](docs/running-a-spore.md)**
for the full walkthrough (the build-context requirement from the `moss`
sibling module, port mapping, the persistent-identity volume, and Fly's
dedicated-IPv4 step for the peer port).

```bash
# from the directory that contains both MossSpore/ and moss/
docker build -f MossSpore/Dockerfile -t mossspore ..
docker run -d --restart=always \
  -p 4001:4001/tcp -p 4001:4001/udp -p 9800:9800/tcp \
  -v mossspore_data:/var/lib/mossspore \
  mossspore
```

---

## Project Map

```
cmd/mossspore/            CLI entry point — flags, config loading, lifecycle
internal/spore/           Core daemon — node management, event handling, monitor
internal/version/         Build version injection
.github/workflows/        CI + Release GitHub Actions workflows
install.sh                One-line installer (curl pipe)
mossspore.example.json    Documented configuration template
docker/config.json        Default relay-mesh config baked into the Docker image
docs/running-a-spore.md   2-minute deployment guide (VPS / Docker / Fly.io)
Dockerfile                Multi-stage image build (context = parent dir — see file header)
fly.toml                  Fly.io app config (peer TCP/UDP + monitor + identity volume)
Makefile                  Build targets for Linux / Windows / macOS
```

---

## Relationship to Moss

```
┌─────────────────────────────────────────────────────┐
│                   Ecosystem                          │
│                                                       │
│  ┌──────────────────┐   ┌────────────────────────┐  │
│  │   Moss (core)     │   │   MossSpore (daemon)   │  │
│  │   github.com/     │   │   github.com/         │  │
│  │   redstone-md/moss│   │   redstone-md/MossSpore│  │
│  │                   │   │                        │  │
│  │  • P2P protocol   │   │  • Standalone binary   │  │
│  │  • Mesh routing   │   │  • Relay-optimised     │  │
│  │  • NAT traversal  │   │  • Zero-config headless│  │
│  │  • C FFI library  │   │  • Monitor endpoint    │  │
│  │  • Go API (moss)  │   │  • Uses moss Go API    │  │
│  └──────────────────┘   └────────────────────────┘  │
│                                                       │
│  ┌──────────────────┐                                │
│  │   MOSH (client)   │                                │
│  │   github.com/     │                                │
│  │   redstone-md/mosh│                                │
│  │                   │                                │
│  │  • Desktop chat   │                                │
│  │  • FFI consumer   │                                │
│  └──────────────────┘                                │
└─────────────────────────────────────────────────────┘
```

- **Moss** — the core runtime, protocol, and C-shared library
- **MossSpore** — a standalone relay daemon built on top of the Moss Go API
- **MOSH** — a desktop chat client consuming Moss via the C FFI

All three are MIT-licensed open source.

---

## Development

```bash
git clone https://github.com/redstone-md/MossSpore
cd MossSpore

go test ./...
go vet ./...

make build
./build/mossspore --version
```

PRs and issues welcome. See the contribution guide in each repository for details.

---

## License

MIT — see [LICENSE](LICENSE) for the full text.

---

<p align="center">
  <strong>Run a Spore, grow the Moss.</strong><br>
  <sub>Decentralised infrastructure, one spore at a time.</sub>
</p>
