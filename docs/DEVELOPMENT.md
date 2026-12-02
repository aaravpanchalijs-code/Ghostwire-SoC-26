# Development guide

This guide covers local dashboard/server development and registering a real Linux device. The browser dashboard may create a demo device record for account views; its demo key is not a tunnel endpoint. Register the Linux agent separately with a real WireGuard keypair.

## Requirements

- Go toolchain matching the `go` directive in each module (`1.26.4` at the time this repo was prepared).
- Node.js 22.12+ and npm.
- Google OAuth Web client for the login flow.
- Linux with WireGuard kernel support, `nftables`, and `conntrack-tools` for the device agent.
- The agent needs root or equivalent `CAP_NET_ADMIN` privileges to configure its interface, routes, and Ghostwire-owned firewall rules.

## Start the coordination API

In Google Cloud Console, create an OAuth Web client. For local work, configure this redirect URI:

```text
http://127.0.0.1:8000/enroll/callback
```

From the repository root:

```sh
cd coordination
export GOOGLE_CLIENT_ID='your-client-id.apps.googleusercontent.com'
export GOOGLE_CLIENT_SECRET='your-client-secret'
export GOOGLE_REDIRECT_URI='http://127.0.0.1:8000/enroll/callback'
export GHOSTWIRE_BOOTSTRAP_ADMIN_EMAIL='you@example.com'
go run .
```

The server defaults to `127.0.0.1:8000`. Without `GHOSTWIRE_DATABASE_PATH`, SQLite uses `test.db` in the server's working directory. Set the bootstrap email only for the first verified sign-in, then remove it. A new installation with no configured bootstrap account does not gain a default administrator.

## Start the dashboard

In another terminal:

```sh
cd client-frontend
npm ci
npm run dev
```

Open <http://127.0.0.1:3000>. The Vite server forwards `/api` and `/enroll` to `http://127.0.0.1:8000`.

## Register a Linux device

Build the agent and create a private/public keypair. The keygen command refuses to overwrite an existing private key and sets mode `0600`.

```sh
cd client-backend
go build -o "$HOME/ghostwire-agent" .
install -d -m 700 "$HOME/.config/ghostwire"
go run . -wg-keygen "$HOME/.config/ghostwire/device.key"
PUBLIC_KEY=$(go run . -wg-public-key "$HOME/.config/ghostwire/device.key")
```

Start an OIDC enrollment session and open its URL in a browser:

```sh
SERVER=http://127.0.0.1:8000
ENROLLMENT=$(curl -fsS -X POST "$SERVER/enroll")
SESSION_ID=$(jq -er '.sessionId' <<<"$ENROLLMENT")
printf '%s\n' "$(jq -er '.authUrl' <<<"$ENROLLMENT")"
```

After completing sign-in and callback, register the public key. This command keeps the ID token and refresh token out of printed output and saves the refresh token with restrictive permissions.

```sh
ID_TOKEN=$(curl -fsS "$SERVER/enroll/status?sessionId=$SESSION_ID" | jq -er '.idToken')
REGISTRATION=$(curl -fsS -X POST "$SERVER/api/v1/register" \
  -H 'Content-Type: application/json' \
  --data "$(jq -cn --arg idToken "$ID_TOKEN" --arg publicKey "$PUBLIC_KEY" \
    '{idToken:$idToken,publicKey:$publicKey,isHealthy:true}')")
DEVICE_ID=$(jq -er '.deviceId' <<<"$REGISTRATION")
VIRTUAL_IP=$(jq -er '.virtualIp' <<<"$REGISTRATION")
umask 077
jq -er '.refreshToken' <<<"$REGISTRATION" > "$HOME/.config/ghostwire/refresh-token"
chmod 600 "$HOME/.config/ghostwire/refresh-token"
unset ID_TOKEN ENROLLMENT REGISTRATION
printf 'Device ID: %s\nVirtual IP: %s\n' "$DEVICE_ID" "$VIRTUAL_IP"
```

Google ID tokens are only for registration. The saved Ghostwire refresh token is used by the agent and rotated in place. Keep both the token file and private key on this device; do not commit or copy them into public logs.

## Start the Linux agent

Install runtime dependencies first (on Ubuntu/Debian, package names are `wireguard-tools`, `nftables`, and `conntrack`). Then:

```sh
sudo env \
  GHOSTWIRE_COORDINATION_URL="$SERVER" \
  GHOSTWIRE_DEVICE_ID="$DEVICE_ID" \
  GHOSTWIRE_REFRESH_TOKEN_FILE="$HOME/.config/ghostwire/refresh-token" \
  GHOSTWIRE_GW_IP="$VIRTUAL_IP" \
  GHOSTWIRE_WG_PRIVATE_KEY_FILE="$HOME/.config/ghostwire/device.key" \
  "$HOME/ghostwire-agent"
```

The agent refreshes its device session at startup, discovers a public UDP endpoint through STUN when possible, checks in, and refreshes peer configuration on its existing loop. It may continue without a STUN mapping so relay-only configuration can be used. `sudo wg show` exposes interface and latest handshake state. A registered device or discovered endpoint alone does not confirm a peer tunnel.

Optional agent settings include `GHOSTWIRE_WG_INTERFACE`, `GHOSTWIRE_WG_LISTEN_PORT`, `GHOSTWIRE_NAT_BIND_ADDRESS`, and `GHOSTWIRE_RELAY_FALLBACK_TIMEOUT`. `GHOSTWIRE_WG_ENDPOINT` is a testing override and skips STUN; do not set it for normal discovery.

## Tests

Run each Go module independently:

```sh
(cd coordination && go test ./...)
(cd client-backend && go test ./...)
(cd relay-server && go test ./...)
(cd shared/relayticket && go test ./...)
(cd client-frontend && npm ci && npm run build)
```

The opt-in public STUN test needs external UDP:

```sh
cd client-backend
RUN_STUN_TEST=1 go test ./nat -run '^TestDiscoverPublicAddr$' -count=1 -v
```

The local two-node Linux network namespace walkthrough is at [client-backend/scripts/NETNS_E2E.md](../client-backend/scripts/NETNS_E2E.md). It requires Linux networking privileges and does not test internet NAT behavior.

## Compose deployment

Copy `.env.example` to `.env`, set the domain and Google credentials, configure the matching production callback URI, and run `docker compose up -d --build`. Compose expects the coordination API and SQLite to remain on a stateful host and uses Caddy for HTTPS. The optional relay has its own TLS certificate/key and raw TLS/TCP listener. See [README deployment section](../README.md#environment-configuration) and `compose.yaml`. Docker image builds and a full hosted deployment must be validated in the target environment.
