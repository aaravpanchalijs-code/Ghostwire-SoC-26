# Ghostwire

This project is being built as a part of DevlUp-Labs Summer Of Code 2026. [Repository](https://github.com/devlup-labs/Ghostwire)

Ghostwire is a self-hosted remote-access system built around a Go coordination server, Linux device agents, and WireGuard. The coordination server authenticates users and devices, applies peer-access policy, and distributes connection configuration. Agents use WireGuard to carry encrypted peer traffic directly when the network permits it, with a configured relay available as a fallback.

## Why Ghostwire

Traditional remote-access networks often trust a device after it joins a broad network. Ghostwire aims to make device identity and explicit relationships part of the connectivity decision: register devices, evaluate user/group/device policies centrally, and return only authorized peers. The project is technically interesting because it joins identity, SQLite-backed coordination, Linux networking, STUN/UDP traversal, WireGuard configuration, host firewall rules, and a packet-forwarding relay into one system.

## Architecture

The diagrams below were made during development. They show the intended system in five views, from the service boundaries down to peer discovery. The current repository still follows the main design: a Go coordination service distributes identity and policy decisions, Linux agents configure WireGuard, and peer packets take a direct UDP path when possible. Some labels in the original drawings predate the current implementation. Notes below each figure identify those differences so the drawings are not mistaken for proof of a working two-device tunnel.

### 1. System overview

<img width="100%" alt="Ghostwire system overview showing management, identity coordination, and peer data planes" src="docs/images/architecture/system-overview.png" />

This is the broadest view. The management plane is the React dashboard and its administrative actions; the control plane is the coordination API, OIDC identity flow, and SQLite state; the data plane is traffic between device agents. The coordination server returns authorized peer configuration, while WireGuard carries the encrypted peer traffic.

**What matches today:** the repository has the dashboard, Google OIDC enrollment, one Go coordination API, SQLite persistence, a Linux agent, WireGuard, UDP traversal, and an optional TLS relay. The coordination API listens on `127.0.0.1:8000` by default and serves both user/device routes and `/api/v1/admin/...` routes. There is no separate “Admin dashboard API” service and no admin polling channel for pending registration requests. A valid Google identity must already map to an approved Ghostwire user. A relay is available only when configured and healthy. The diagram’s “active tunnel” is an intended result; the repository status below records that a two-agent tunnel has not yet been demonstrated end to end.

### 2. Device agent and control plane

<img width="100%" alt="Device agent, coordination API, policy engine, database, and WireGuard interfaces" src="docs/images/architecture/device-agent-and-control-plane.png" />

This view focuses on what runs on a device and how it receives updates. A local agent needs privileged access to configure the operating system’s WireGuard interface and host firewall. The coordination service supplies peer keys, virtual addresses, and effective policy; it does not carry normal peer application traffic.

**What matches today:** the Go agent configures a Linux kernel WireGuard interface and Ghostwire-owned nftables rules, then asks the coordination service for authorized peers. **What has changed:** the screenshot’s “Client app (GUI/CLI) → local IPC → Go device agent” is not the current layout. The repository contains a browser dashboard and a separately launched Go agent; it does not implement a desktop client or a local IPC bridge between them. The agent refreshes peer state on its 10-second loop. The SQLite database is local to the coordination service, rather than a multi-instance database shared across servers.

### 3. First-time device enrollment

<img width="100%" alt="Device enrollment flow from Google sign-in through registration and device credentials" src="docs/images/architecture/device-enrollment.png" />

Enrollment establishes the user identity first, then binds a device identity to a WireGuard public key. The agent keeps its private key locally; the server needs only the public key to create the device record and issue credentials.

The current flow uses Google OAuth/OIDC with state validation and PKCE, followed by `POST /api/v1/register`. The default local coordination port is `8000`, not `10500`. Registration verifies the Google token and requires an existing, enabled Ghostwire user; a new or revoked user is rejected until an administrator grants access. There is no per-device “pending admin approval” queue in this flow. A successful registration returns the device ID, virtual IP, and access/refresh credentials. The server stores credential hashes. A browser-created dashboard device is a demo record with a placeholder key, not a live WireGuard endpoint.

### 4. Check-in and peer refresh

<img width="100%" alt="Authenticated device check-in, authorization lookup, configuration response, and periodic refresh" src="docs/images/architecture/device-check-in.png" />

A check-in lets the server update a device’s last-seen time and observed public endpoint. The agent then fetches the current peer list and reconciles WireGuard and firewall state against the authorized result. These control-plane responses describe configuration; they do not confirm that a remote peer completed a WireGuard handshake.

The implemented routes are `POST /api/v1/checkin` and `GET /api/v1/peers`, authenticated with the device access token. In the agent, check-in and peer retrieval are part of the same refresh routine, which runs every 10 seconds. The older diagram’s approximately 60-second check-in interval and single “return config” response do not describe the current loop. If STUN cannot produce a usable public endpoint, the agent can still check in without one; that can support relay-capable discovery but does not guarantee connectivity.

### 5. Peer discovery and NAT traversal

<img width="100%" alt="Two Ghostwire clients reporting STUN endpoints, discovering peers, and attempting UDP hole punching" src="docs/images/architecture/peer-discovery-and-nat.png" />

Each agent reports its endpoint candidate and requests peers permitted by ownership, group membership, and policy. The agents attempt UDP hole punching and configure WireGuard using the peer public keys and virtual addresses. STUN reveals a mapping observed by a STUN server; it cannot establish that the other peer can reach that mapping. NAT and firewall behavior can prevent a direct path, especially with restrictive or symmetric NATs.

This drawing is directionally consistent with the current code, but it simplifies the sequence: the server’s check-in updates endpoint and last-seen state, and a separate peer request returns authorized peer configuration. The code uses a 90-second server-side online window; this is based on recent API activity, not a WireGuard handshake. The agent’s path decision uses handshake state and direct-packet evidence. An authorized TLS/TCP relay can be returned when configured, and the agent can attempt it after the fallback timeout. Local tests cover the individual pieces, but successful public two-device NAT traversal, encrypted relay traffic, and live direct/relay handover remain unverified.

### Implementation alignment at a glance

| Diagram concept | Current repository status |
| --- | --- |
| React dashboard and central coordination API | Implemented; dashboard and admin endpoints use the same API service |
| Google sign-in, device registration, approved users | Implemented with OIDC/PKCE; users must already be approved |
| Local GUI/CLI communicating with an agent over IPC | Not implemented; browser dashboard and Go agent are separate programs |
| SQLite-backed users, devices, groups, policies, and relay records | Implemented for a single coordination service |
| Periodic peer authorization and WireGuard reconciliation | Implemented; the agent refreshes every 10 seconds |
| STUN endpoint discovery and best-effort UDP hole punching | Implemented and locally tested; public two-NAT success is not established |
| TLS relay with pair-bound tickets | Implemented and locally tested; deployed encrypted tunnel traffic is not yet demonstrated |
| Live tunnel between two independently deployed agents | Not yet demonstrated end to end |

For protocol details, trust boundaries, and scaling limits, see [Architecture notes](docs/ARCHITECTURE.md). For evidence and remaining validation work, see [Project status](PROJECT_STATUS.md).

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
