# Security policy

Ghostwire is under active development and has not completed a production security audit. Do not use it to protect sensitive production networks without an independent review and deployment-specific testing.

## Reporting a vulnerability

Please do not publish exploitable vulnerability details in a public issue. When GitHub private vulnerability reporting is available for this repository, use it. If private reporting is not enabled, contact the repository maintainer through the GitHub account that publishes this project and request a private reporting channel before sending technical details.

Include the affected component and version/commit, impact, reproduction steps, and a suggested mitigation if known. Redact real credentials, access tokens, private keys, personal data, and public IPs not needed to reproduce the issue.

## Security-sensitive areas

- Google OIDC enrollment and device token rotation.
- Role checks and user/device ownership enforcement in the coordination API.
- SQLite migrations, policy evaluation, and audit events.
- WireGuard key handling and Linux interface lifecycle.
- nftables/conntrack changes made by the agent.
- Relay ticket validation, TLS configuration, packet/session limits, and heartbeat credentials.

Use test credentials and disposable Linux hosts for security and networking experiments. Never submit `.env`, token files, TLS private keys, WireGuard private keys, database files, or production logs containing credentials.
