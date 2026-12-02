# Ghostwire

Ghostwire is a self-hosted Zero Trust remote-access system. It combines a central Go coordination server and Linux device agent with WireGuard so enrolled devices can discover and connect to policy-authorized peers. The coordination server simulates the control plane while  WireGuard simulates the data plane carries encrypted peer traffic directly whenever possible.


## Why Ghostwire

Traditional remote-access networks often trust a device after it joins a broad network. Ghostwire aims to make device identity and explicit relationships part of the connectivity decision: register devices, evaluate user/group/device policies centrally, and return only authorized peers. The project is technically interesting because it joins identity, SQLite-backed coordination, Linux networking, STUN/UDP traversal, WireGuard configuration, host firewall rules, and a packet-forwarding relay into one system.

## Architecture

```mermaid
%%{init: {"theme":"base","themeVariables":{"background":"#192734","primaryColor":"#243b4d","primaryTextColor":"#f3f4f6","primaryBorderColor":"#58bfd5","lineColor":"#58bfd5","secondaryColor":"#1d3040","tertiaryColor":"#2d7bba","clusterBkg":"#1b2c3b","clusterBorder":"#58bfd5","fontFamily":"Inter, Arial"}}}%%
flowchart TB
  subgraph CP[CONTROL PLANE  ·  identity, policy and coordination]
    direction LR
    Browser[React dashboard]
    OIDC[Google OIDC]
    API[Go coordination API]
    DB[(SQLite  ·  GORM)]
    Browser -->|Sign in| OIDC
    Browser <-->|HTTPS  ·  dashboard APIs| API
    API <-->|Validate identity| OIDC
    API <-->|Users  ·  devices  ·  policies  ·  relay state| DB
  end

  subgraph DP[DATA PLANE  ·  Linux endpoints]
    direction LR
    subgraph DA[DEVICE A]
      direction TB
      AgentA[Ghostwire agent]
      ProxyA[UDP proxy]
      WGA[WireGuard interface]
      FWA[Ghostwire nftables rules]
      AgentA -->|manages| WGA
      AgentA -->|discovers and forwards UDP| ProxyA
      AgentA -->|manages| FWA
    end
    subgraph DB2[DEVICE B]
      direction TB
      AgentB[Ghostwire agent]
      ProxyB[UDP proxy]
      WGB[WireGuard interface]
      FWB[Ghostwire nftables rules]
      AgentB -->|manages| WGB
      AgentB -->|discovers and forwards UDP| ProxyB
      AgentB -->|manages| FWB
    end
  end

  AgentA -->|HTTPS  ·  refresh  ·  check-in  ·  peer refresh| API
  API -->|Authorized peers  ·  endpoints  ·  short-lived relay ticket| AgentA
  AgentB -->|HTTPS  ·  refresh  ·  check-in  ·  peer refresh| API
  API -->|Authorized peers  ·  endpoints  ·  short-lived relay ticket| AgentB

  STUN[External STUN service]
  ProxyA -.->|Public UDP mapping discovery| STUN
  ProxyB -.->|Public UDP mapping discovery| STUN

  ProxyA <-->|1  ·  Direct UDP / NAT traversal| ProxyB
  WGA <-->|WireGuard encrypted peer traffic| WGB
  Relay[TLS relay service]
  ProxyA <-->|2  ·  Fallback only  ·  opaque WireGuard packets| Relay
  Relay <-->|Opaque packets| ProxyB

  classDef service fill:#243b4d,stroke:#58bfd5,color:#f3f4f6,stroke-width:2px;
  classDef endpoint fill:#1d3040,stroke:#2d7bba,color:#f3f4f6,stroke-width:2px;
  classDef accent fill:#203c4b,stroke:#f58235,color:#f3f4f6,stroke-width:2px;
  class Browser,OIDC,API,DB,STUN service;
  class AgentA,ProxyA,WGA,FWA,AgentB,ProxyB,WGB,FWB endpoint;
  class Relay accent;
```
### Control plane and data plane

- **Control plane:** the browser and device agents use HTTPS/HTTP API requests to authenticate, register devices, refresh tokens, report endpoints, and retrieve authorized peer configuration. The Go coordination server stores users, devices, groups, roles, policy records, relay state, and audit events in SQLite through GORM.
- **Data plane:** Linux agents configure kernel WireGuard peers. They attempt direct UDP connectivity using STUN-discovered endpoints and hole punching. When direct connectivity has not produced verified handshake evidence, the agent can use an authorized relay session. The relay forwards packet frames and does not decrypt WireGuard payloads.

### System flow

1. A user completes Google OIDC enrollment using a state-checked authorization flow with PKCE.
2. A Linux device creates a WireGuard keypair and registers the public key with the coordination API.
3. The server assigns a device ID and virtual address and issues device credentials. Token hashes, rather than plaintext tokens, are stored server-side.
4. The agent refreshes its device session and periodically checks in with its key and current public endpoint, if available.
5. The server evaluates same-owner, group, and policy relationships and returns permitted peers.
6. Agents attempt direct UDP traversal and configure WireGuard. If direct connectivity is not verified in time, they may establish a relay session using a short-lived, device-bound ticket.
7. WireGuard encrypts peer traffic end to end. A relay transports opaque packets only.

## Technology

| Area | Technology |
| --- | --- |
| Coordination and agent | Go (separate modules) |
| Persistence | SQLite, GORM, additive schema migration |
| Identity | Google OpenID Connect and OAuth 2.0 PKCE |
| Tunnel | WireGuard on Linux |
| NAT traversal | STUN and UDP hole punching |
| Relay | Go TLS/TCP service with signed, short-lived tickets |
| Firewall | Linux nftables and conntrack-tools |
| Dashboard | React, TypeScript, Vite, Tailwind CSS |
| Deployment | Docker Compose, Caddy, Nginx |

## Feature status

### Implemented in the repository

- Google OIDC enrollment and configurable first-superadmin bootstrap.
- Device registration, hashed access/refresh credentials, token rotation, authenticated check-in, and device revocation.
- GORM persistence for users, devices, groups, policies, relay configuration, and audit records.
- Role-based admin APIs and dashboard; server-side checks are authoritative.
- Peer discovery based on ownership, group membership, and centrally stored allow/block policy.
- Linux WireGuard manager, per-peer proxy sockets, STUN endpoint discovery, and best-effort UDP hole punching.
- Ghostwire-owned nftables rule management designed to scope changes to the Ghostwire interface/table.
- TLS relay client/server components with ticket validation, session limits, packet bounds, rate limits, and health reporting.
- Docker Compose, health checks, Caddy configuration, and environment examples.

### Tested locally

- Unit and local integration suites for all four Go modules.
- API/authentication, role checks, database migration, policy evaluation, relay ticket and forwarding behavior, NAT packet handling, WireGuard configuration, and firewall rule generation.
- Frontend production build.

### Not yet demonstrated end to end

- Two independent deployed Linux agents completing WireGuard handshakes and exchanging application traffic.
- Public NAT traversal through distinct real-world NATs, especially symmetric NAT and carrier-grade NAT.
- Encrypted WireGuard packets traversing a deployed relay and successful direct/relay path handover.
- nftables policy enforcement under real traffic on a supported host and distribution.
- Production operations including OAuth setup, backup/restore, monitoring, and recovery.

See [Project status](PROJECT_STATUS.md) for evidence, deployment caveats, and prioritized remaining work.

## Repository structure

```text
coordination/              Go coordination API, OIDC, GORM/SQLite, policies and admin APIs
client-backend/            Linux device agent, NAT/STUN, WireGuard, firewall and relay client
client-frontend/           React + TypeScript user/admin dashboard
relay-server/              TLS/TCP opaque packet relay
shared/relayticket/        Shared signed relay-ticket format and validation
docs/                       Architecture and development guides
.github/workflows/          CI for Go modules and frontend build
compose.yaml                Local/self-hosted container topology
Caddyfile                   HTTPS reverse-proxy configuration
```

## Getting started

### Prerequisites

- Go version listed in each module's `go.mod` (currently Go 1.26.x).
- Node.js 22.12 or newer and npm for the dashboard.
- Google OAuth Web client credentials for sign-in.
- Linux with WireGuard kernel support, `nftables`, and `conntrack-tools` to run the real agent. The agent needs root or equivalent network-administration capabilities to configure the interface and firewall.

### Run locally

Start the coordination API. Create a Google OAuth Web client and configure this redirect URI:

```text
http://127.0.0.1:8000/enroll/callback
```

```sh
cd coordination
export GOOGLE_CLIENT_ID='your-client-id.apps.googleusercontent.com'
export GOOGLE_CLIENT_SECRET='your-client-secret'
export GOOGLE_REDIRECT_URI='http://127.0.0.1:8000/enroll/callback'
export GHOSTWIRE_BOOTSTRAP_ADMIN_EMAIL='you@example.com' # first admin only
go run .
```

The server defaults to `127.0.0.1:8000` and a `test.db` file in its working directory. For the first verified Google sign-in, the configured bootstrap email may become SUPERADMIN only when no active SUPERADMIN exists. Remove the bootstrap variable after initial setup. New users default to USER.

In another terminal, start the dashboard:

```sh
cd client-frontend
npm ci
npm run dev
```

Open <http://127.0.0.1:3000>. The Vite development proxy forwards `/api` and `/enroll` to the local coordination API. Follow [Development guide](docs/DEVELOPMENT.md) to enroll a real Linux device and run its agent. A browser-created dashboard device is a demo record; it is not a live WireGuard endpoint.

### Environment configuration

Copy `.env.example` to `.env` for Compose deployment and replace placeholder values locally. Never commit `.env` or device keys/tokens.

| Variable | Used by | Purpose |
| --- | --- | --- |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | coordination | Required Google OAuth client credentials |
| `GOOGLE_REDIRECT_URI` | coordination | OAuth callback URL; must match Google console configuration |
| `GHOSTWIRE_BOOTSTRAP_ADMIN_EMAIL` | coordination | Optional one-time first-superadmin email |
| `GHOSTWIRE_LISTEN_ADDR` | coordination | HTTP listen address; defaults to `127.0.0.1:8000` |
| `GHOSTWIRE_DATABASE_PATH` | coordination | SQLite database path; defaults to `test.db` in the current working directory |
| `GHOSTWIRE_COORDINATION_URL` | agent | Coordination API base URL; defaults to local port 8000 |
| `GHOSTWIRE_DEVICE_ID`, `GHOSTWIRE_GW_IP` | agent | Registered device ID and assigned tunnel IPv4 address |
| `GHOSTWIRE_REFRESH_TOKEN_FILE`, `GHOSTWIRE_WG_PRIVATE_KEY_FILE` | agent | Paths to protected local credential and WireGuard key files |
| `GHOSTWIRE_WG_INTERFACE`, `GHOSTWIRE_WG_LISTEN_PORT` | agent | Optional interface name and local WireGuard UDP port |
| `GHOSTWIRE_NAT_BIND_ADDRESS` | agent | Optional local UDP bind address for NAT proxy |
| `GHOSTWIRE_WG_ENDPOINT` | agent | Optional endpoint override for controlled testing; skips STUN discovery |
| `GHOSTWIRE_RELAY_FALLBACK_TIMEOUT` | agent | Delay before attempting relay fallback; defaults to 30 seconds |
| `GHOSTWIRE_RELAY_*` | coordination/relay | Relay ID, ticket keys, heartbeat token, endpoint, and resource limits; see `.env.example` |

See [Development guide](docs/DEVELOPMENT.md) for full registration commands, token handling, and agent startup configuration.

## Tests and builds

Each Go component is an independent module. Run its suite from its directory:

```sh
(cd coordination && go test ./...)
(cd client-backend && go test ./...)
(cd relay-server && go test ./...)
(cd shared/relayticket && go test ./...)
(cd client-frontend && npm ci && npm run build)
```

The external STUN integration check is opt-in and needs outbound UDP:

```sh
cd client-backend
RUN_STUN_TEST=1 go test ./nat -run '^TestDiscoverPublicAddr$' -count=1 -v
```

The Linux namespace walkthrough is in [NETNS E2E guide](client-backend/scripts/NETNS_E2E.md). It requires network-administration privileges and validates local tunnel behavior, not public NAT traversal or relay handover.

## Limitations and roadmap

- Validate two real Linux agents, then repeat across separate networks and verify `wg show` handshakes and traffic counters.
- Exercise WireGuard packet delivery and path switching through a deployed relay.
- Run nftables changes on disposable VMs across supported distributions and verify startup, policy update, and shutdown cleanup.
- Move enrollment session state out of process memory before multi-instance deployment.
- Define backup/restore, upgrade, observability, and recovery procedures; evaluate PostgreSQL before concurrent or horizontally scaled operation.
- Add pending-account approval/recovery workflows and improve account/device lifecycle UX.
- Add automated security/dependency scanning and deployment validation to CI.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [Development and local device setup](docs/DEVELOPMENT.md)
- [Project status and remaining work](PROJECT_STATUS.md)
- [Implementation notes](IMPLEMENTATION_NOTES.md)
- [Network namespace test](client-backend/scripts/NETNS_E2E.md)
- [Contributing](CONTRIBUTING.md)
- [Security reporting](SECURITY.md)

## License

This repository includes the existing [GNU General Public License v3.0](LICENSE).
