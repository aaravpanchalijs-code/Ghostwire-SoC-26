# Ghostwire architecture

Ghostwire separates identity and authorization decisions from packet transport. The coordination service does not carry normal peer application traffic. It authenticates enrollment and device credentials, stores topology and policy, and returns the peer configuration an agent is allowed to apply.

## Components

```mermaid
flowchart TB
  subgraph Control plane
    Browser[React dashboard]
    API[Go coordination API]
    Store[(SQLite database via GORM)]
    OIDC[Google OIDC]
    Browser -->|enrollment and dashboard API| API
    API -->|authorization code and ID token validation| OIDC
    API <--> Store
  end

  subgraph Linux endpoint A
    AgentA[Ghostwire Go agent]
    WGA[WireGuard kernel interface]
    NATA[Per-peer UDP proxy]
    FW[nftables Ghostwire rules]
    AgentA --> WGA
    AgentA --> NATA
    AgentA --> FW
  end

  subgraph Linux endpoint B
    AgentB[Ghostwire Go agent]
    WGB[WireGuard kernel interface]
    AgentB --> WGB
  end

  AgentA -->|session refresh, check-in, peer refresh| API
  AgentB -->|session refresh, check-in, peer refresh| API
  NATA <-->|STUN mapping and direct UDP| NATA_B[Peer UDP proxy]
  NATA_B --> AgentB
  WGA <-->|encrypted WireGuard traffic| WGB
  NATA <-->|TLS/TCP framed opaque packets| Relay[TLS relay service]
  Relay <-->|TLS/TCP framed opaque packets| AgentB
```

## Identity and enrollment

The browser starts a Google OAuth authorization-code flow with PKCE. The coordination server stores short-lived enrollment state in process memory and validates the returned OIDC identity. Device registration sends a WireGuard **public** key and returns a device ID, virtual IP, and device credentials. The server stores hashes of access and refresh tokens. The private WireGuard key and refresh-token file remain on the device.

The optional bootstrap email grants SUPERADMIN only to the matching verified identity and only while no active SUPERADMIN exists. Existing user rows are migrated to USER. Admin middleware validates the Ghostwire bearer token and reads the current role from SQLite on every protected request; the React role is a presentation hint only.

## Coordination and policy

SQLite persists users, devices, group membership, policies, relay registrations, and audit events. Peer refresh computes effective peer relationships from same-owner and shared-group relationships plus enabled policy rules. A matching block rule overrides grants; absent a base relationship or matching allow, access is denied. Revoked users and deleted devices are excluded.

The agent uses the existing ten-second check-in/peer-refresh loop. Policy updates therefore affect peers on a subsequent refresh; there is no separate admin-driven push channel. A peer disappearing from the authorized result is removed from the agent's WireGuard configuration and owned firewall state.

## NAT traversal and WireGuard

The agent's UDP proxy socket is used for STUN discovery, peer packet forwarding, and hole-punch attempts. The observed STUN mapping is a candidate endpoint, not proof that a remote peer can reach it. Hole punching is best-effort and depends on the NAT/firewall behavior at both endpoints.

The Linux agent configures a kernel WireGuard interface using its locally held private key and authorized peers' public keys. WireGuard encrypts packets end to end. Allowed IPs choose WireGuard peers and routes; Ghostwire's nftables rules provide an additional interface-scoped packet filter for supported Linux operation.

## Relay fallback

The coordination API issues short-lived Ed25519-signed tickets only for a currently authorized device pair. The relay validates the ticket and binds connected sessions to that pair. It forwards length-framed WireGuard-shaped datagrams over TLS/TCP and never decrypts their WireGuard content. Limits cover sessions, packet length, per-IP connections, byte rates, and idle time.

The agent starts with direct connectivity attempts, consults WireGuard handshake state and direct packet observations, and can enable relay transport after the configured timeout. It keeps direct attempts active and prefers the direct path when verified. Tests cover ticket validation and opaque packet forwarding; full encrypted tunnel traffic and handover through a deployed relay still require external Linux validation.

## Data flow

```text
Google identity
    → Ghostwire device enrollment and registration
    → authenticated check-in and endpoint report
    → policy-filtered peer refresh
    → direct UDP/STUN/hole-punch attempt
    → WireGuard handshake and encrypted traffic
    → authorized TLS relay path if direct connectivity is not verified
```

The first four steps are control-plane operations. The final two are data-plane transport. A successful API response, STUN mapping, or recent check-in does not establish that the WireGuard data plane is working.

## Trust boundaries

- Google proves an identity during enrollment; Ghostwire controls whether that identity is an approved user and which devices/policies it receives.
- API bearer credentials authorize device calls and must stay local. The server stores only their hashes.
- Coordination returns peer public keys, addresses, and scoped rules; it never receives WireGuard private keys.
- Relay tickets are short lived and device-pair bound. The relay can observe connection metadata and packet sizes/timing, but cannot read WireGuard payloads.
- The agent's nftables manager owns only its Ghostwire table. It must not flush unrelated host firewall tables.

## State and scaling

SQLite and the enrollment-session map are currently single-service state. Compose persists the database on a volume, but the enrollment sessions are lost on restart. Multi-instance coordination requires shared/durable session state and a database strategy designed for concurrency; use a PostgreSQL migration before horizontally scaling rather than sharing a local SQLite file among server replicas.
