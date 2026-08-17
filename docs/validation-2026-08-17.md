# Validation record: 2026-08-17

This record covers local schema, rendering, and routing checks on macOS arm64. It is evidence for this repository revision, not a permanent compatibility promise.

## Versions exercised

- Go `1.26.5`
- Xray-core `26.3.27`
- Caddy `2.11.4`
- Mihomo `1.19.30`

The Xray archive SHA-256 matched the digest published beside its official release asset. Other binaries were downloaded from their official GitHub release assets for this disposable local check; this record does not replace signature or checksum verification during a real deployment.

## Results

- `go test -race ./...`: passed.
- `go vet ./...`: passed.
- subscription configuration `check`: passed with redacted output.
- repository public-data scan: passed.
- official Codex Skill quick validation: passed.
- Xray staged template: `Configuration OK` with independent synthetic XHTTP and REALITY UUIDs.
- Caddy staged template: `validate` passed; `adapt` placed each reverse-proxy route before its fallback 404.
- Mihomo rendered YAML: `-t` passed after its first-run GeoIP data initialization.

Request-level Caddy checks used loopback-only temporary listeners:

| Request | Expected | Observed |
|---|---:|---:|
| subscription path with valid synthetic token | upstream 200 | 200 |
| public `/healthz` | Caddy fallback | 404 |
| exact `/xhttp` | XHTTP upstream | upstream response |
| `/xhttpfoo` | Caddy fallback | 404 |

## Not covered

- No VPS, SSH session, production service, Cloudflare zone, DNS record, certificate, or firewall was accessed or changed.
- No real XHTTP or REALITY internet path was exercised.
- Provider-specific Debian installation and rollback still require validation on the exact authorized host.
- Future versions must repeat the executable compatibility checks rather than relying on this record.
