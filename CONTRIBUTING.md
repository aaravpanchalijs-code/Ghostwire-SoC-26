# Contributing

Thanks for helping improve Ghostwire. It is an experimental networking project, so focused changes with reproducible tests and clear scope are especially helpful.

## Before opening a pull request

1. Open or find an issue for substantial changes and describe the behavior you intend to change.
2. Keep a pull request focused on one concern. Avoid combining unrelated UI, API, and network changes.
3. Add or update tests for behavior changes. Document any check that requires Linux privileges, external UDP, multiple devices, or deployed infrastructure.
4. Run the affected module's tests and format changed Go code with `gofmt`.
5. Never include credentials, `.env`, private keys, refresh tokens, local databases, `node_modules`, or build output.

## Project modules

- `coordination/`: Go coordination API, OIDC, GORM, SQLite, policy and admin handlers.
- `client-backend/`: Linux device agent, NAT/STUN, WireGuard and firewall logic.
- `relay-server/`: TLS relay service.
- `shared/relayticket/`: ticket claims and signing/verification shared by coordination and relay.
- `client-frontend/`: React, TypeScript, and Vite dashboard.

Each Go directory is an independent module. Run checks from the module directory, for example:

```sh
cd coordination && go test ./...
```

For networking changes, include the exact level of validation: unit test, local packet test, namespace test, or multi-host test. Do not describe endpoint discovery as a successful WireGuard connection unless a handshake and traffic were observed.

## Review expectations

- Server-side authorization remains authoritative; UI route guards are not security controls.
- Policy and revocation changes should fail closed and should not disturb unrelated host firewall rules.
- Logs and test output must not contain tokens, passwords, OAuth secrets, or private keys.
- API and database changes should include safe migration behavior and compatibility notes.

Use the pull request template to summarize the change, associated issue, tests, and any deployment limitations.
