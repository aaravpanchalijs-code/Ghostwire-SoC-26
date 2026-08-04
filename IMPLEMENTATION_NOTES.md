# Implementation notes

This is a maintainer-oriented map of the implementation. User-facing setup lives in [README](README.md) and [Development guide](docs/DEVELOPMENT.md). Architecture and trust boundaries are described in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Coordination API

The `coordination/` module starts the Go HTTP server. `coordination/routes/general/enroll.go` handles Google OIDC with PKCE and in-memory enrollment sessions; `register.go` verifies Google identity and creates/reuses device records; `login.go` rotates device tokens; `device_auth.go` validates bearer access credentials. The database layer in `coordination/database/` uses GORM for ordinary persistence and retains `database/sql` transactions for operations that must update several records together.

Access and refresh values are generated with timestamped random bytes and returned to the client once. SQLite stores SHA-256 hashes. Access credentials last 24 hours and refresh credentials 30 days; refresh endpoints rotate the token pair. Browser storage is session-scoped; Linux agent token files should have mode `0600`.

## Enrollment, bootstrap, and roles

On first schema migration, existing accounts are set to USER. Bootstrap checks the configured verified email and permits SUPERADMIN only if there is no active superadmin. Remove `GHOSTWIRE_BOOTSTRAP_ADMIN_EMAIL` after initialization. Admin middleware resolves the authenticated device and current role from the database for each request. Admin state in React only affects navigation.

Enrollment sessions live in memory for a short period and disappear on server restart. Later unapproved Google identities remain pending; the current dashboard has no approval queue.

## Device lifecycle and refresh

The API register endpoint assigns device ID and virtual IP. Each agent stores its WireGuard private key locally, uses a protected refresh-token file, and checks in with its public key, virtual address, health, and external endpoint when STUN succeeds. A missing endpoint is allowed so relay-only peers are still possible.

One existing periodic agent loop handles check-in and peer refresh. It retrieves only authorized peer data and reconciles peer state. Server-side peer availability is based on recent check-in time; this value is not a WireGuard handshake indicator.

## Peer policy

`coordination/database/devices.go` computes effective peer access from same-owner relationships, group membership, and enabled policy records. Explicit relationships grant access; allow policies can extend access; matching block policies override grants. Without a relationship or matching allow, access is denied. Disabled users and removed devices are excluded from usable peer configuration.

Policy includes source/destination user, group, or device selectors, action, enablement, priority, bidirectional state, and optional protocol/port fields. Linux agents reconcile per-flow policy through the Ghostwire-owned nftables table. Priority provides deterministic ordering; deny precedence is absolute. Existing peer refresh propagates changes; there is no push channel.

## WireGuard and firewall

`client-backend/wireguard/manager.go` owns creation, configuration, peer reconciliation, and cleanup of a Linux kernel WireGuard interface. `client-backend/firewall/` installs policy in a dedicated Ghostwire nftables table scoped to the interface and removes relevant conntrack state when access changes. The agent expects `nftables` and `conntrack-tools`; it fails closed when its rules cannot be established. Real host firewall behavior needs disposable-host validation.

WireGuard AllowedIPs select routes/cryptokey peers and are not by themselves a complete application firewall. The relay carries packets but does not decrypt them.

## NAT and relay

`client-backend/nat/` implements STUN discovery, the local UDP proxy, endpoint learning, and best-effort hole punching. A STUN mapping is only a candidate; endpoint-dependent NAT or firewall behavior can still prevent inbound traffic. An explicit `GHOSTWIRE_WG_ENDPOINT` override skips STUN and is intended for controlled testing.

`shared/relayticket/` defines Ed25519-signed, short-lived, pair-bound tickets. Coordination issues a ticket only after peer authorization and chooses a healthy configured relay. `relay-server/` validates ticket claims and forwards bounded, framed UDP packets over TLS/TCP. It supports multiple sessions and enforces connection/session/packet/rate/idle limits. The agent keeps direct attempts active and can switch paths based on WireGuard handshake state and direct packet evidence.

Local tests cover ticket checks, packet forwarding, session cleanup, resource limits, and fallback decision logic. The project has not yet demonstrated an encrypted WireGuard handshake and traffic through a deployed relay or actual direct/relay recovery between two remote agents.

## Administration and dashboard

`coordination/routes/general/admin_auth.go` provides reusable authentication, admin, and superadmin middleware. `admin_handlers.go` exposes overview, account/device/group/policy/relay/audit APIs; database mutations that support auditing record actor and resource details. Relay heartbeats use their own shared secret. User APIs remain owner-scoped.

The frontend is a React/Vite app. The browser dashboard may create a demo public key record for account UI; this is not a usable WireGuard device. Real Linux agents must register their own keys. Dashboard status is derived from API data and recent check-ins, not fabricated metrics or live handshake reports.

## Database and migrations

SQLite is opened by GORM with a single connection, foreign keys enabled, and safe schema migrations. The migrations add role defaults, policy metadata, relay records, peer endpoint candidates, and audit storage. Legacy GORM many-to-many columns are renamed to their current snake-case join names without dropping membership rows. SQLite remains a single-service deployment choice; multi-instance coordination needs shared enrollment state and a database designed for concurrent access.

## Operational limits

- Compose provides the current documented self-hosted deployment path; no Vercel or serverless backend configuration is included.
- The coordination API and relay are long-running services. SQLite must persist on durable storage and be backed up.
- OAuth credentials, relay signing keys, heartbeat tokens, TLS private keys, device keys, and device tokens must be supplied out of band.
- Full multi-host WireGuard/NAT/relay behavior, privileged nftables enforcement, production TLS, backups, and disaster recovery remain deployment validation work.
