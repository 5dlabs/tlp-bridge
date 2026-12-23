# tlp-bridge

Minimal Go service container for the Three Little Pigs Masonry integration bridge (Jobber, QuickBooks Online, Twilio SMS).

## Status
- Scaffold only — no OAuth credentials, live token exchange, Twilio keys, or cluster ingress deployed yet.
- Cluster target and ingress mechanism are pending confirmation (do not assume Cloudflare Tunnel).

## Planned Route Map (`PUBLIC_BASE_URL` example: `https://tlp-dev.5dlabs.ai`)
- `GET /health` — JSON health check and configured endpoint map
- `GET /oauth/jobber/callback` — Jobber OAuth 2.0 callback (planned)
- `GET /oauth/qbo/callback` — QuickBooks Online OAuth 2.0 callback (planned)
- `POST /webhooks/twilio/sms` — Twilio inbound SMS/MMS webhook (requires `X-Twilio-Signature`; planned)
- `POST /webhooks/twilio/voice` — Reserved for Phase 2 (`501 Not Implemented`)

## Local Verification
```bash
go test ./...
go run ./cmd/server
```
