# VPS Proxy Kit

VPS Proxy Kit is a small, auditable toolkit for a self-hosted VLESS subscription stack:

- VLESS XHTTP behind Cloudflare and Caddy as the primary path.
- VLESS REALITY on a separate port as the rescue path.
- A deterministic Go subscription server for Mihomo (Clash-compatible) and VLESS clients. Legacy Clash is not assumed to support XHTTP or REALITY.
- A `vps-proxy` Codex Skill that plans, validates, deploys, verifies, and rolls back the stack.

The project is intentionally conservative. It does not claim that one VPS is highly available, and it does not rank Cloudflare IPs from the VPS and call that client-path quality.

> Status: early public release. Validate the exact Xray, Mihomo, and Caddy versions before touching a server.

## Architecture

```text
Mihomo / VLESS client
  ├─ XHTTP endpoints → Cloudflare → Caddy:443 → Xray:127.0.0.1:8444
  └─ REALITY rescue → VPS_IP:selected port → Xray

Subscription URL → Cloudflare → Caddy:443 → vps-proxy-sub:127.0.0.1:8765
```

The subscription server owns one small interface: a JSON configuration file. It validates the interface once, then renders immutable Clash and VLESS subscriptions behind tokenized paths. It has no public admin endpoint and never changes credentials at runtime.

Read the canonical design in [`skills/vps-proxy/references/architecture.md`](skills/vps-proxy/references/architecture.md), the threat model in [`skills/vps-proxy/references/security.md`](skills/vps-proxy/references/security.md), and the latest executable validation record in [`docs/validation-2026-08-17.md`](docs/validation-2026-08-17.md).

## Local verification

```bash
go test -race ./...
go vet ./...
go run ./cmd/vps-proxy-sub -config configs/config.test.json check
go run ./cmd/vps-proxy-sub -config configs/config.test.json render-clash
python3 skills/vps-proxy/scripts/check-skill.py skills/vps-proxy
```

`configs/config.test.json` contains documentation-only IP ranges and synthetic credentials. Copy [`skills/vps-proxy/assets/config.json.example`](skills/vps-proxy/assets/config.json.example) outside the repository and replace every placeholder before deployment.

## Subscription endpoints

Public, tokenized endpoints:

- `/sub/TOKEN/clash.yaml`
- `/sub/TOKEN/vless.txt`

The local-only health endpoint is `/healthz`. Serve tokenized subscriptions behind Caddy, but keep health checks on the loopback listener unless public exposure is explicitly accepted. The default listener is loopback-only. Invalid tokens return 404 so the endpoint does not act as a token oracle.

## Deployment model

This repository does not contain a blind remote installer. For a blank Debian host, start with [`fresh-install.md`](skills/vps-proxy/references/fresh-install.md) and [`cloudflare.md`](skills/vps-proxy/references/cloudflare.md). Then use the `vps-proxy` Skill or follow [`deployment.md`](skills/vps-proxy/references/deployment.md): render locally, validate every component, back up the target, inspect the diff, then apply to the exact authorized host.

## Security

Never commit real server addresses, domains, UUIDs, subscription tokens, REALITY private keys, Cloudflare credentials, or SSH configuration. See [SECURITY.md](SECURITY.md) for reporting and supported boundaries.

Use this project only on systems and networks you are authorized to operate, and comply with local law and provider terms.
