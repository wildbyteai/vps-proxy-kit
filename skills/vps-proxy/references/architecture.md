# Architecture

## Default topology

```text
Client
  ├─ XHTTP endpoints ── Cloudflare ── Caddy:443 ── Xray:127.0.0.1:8444
  ├─ REALITY rescue ───────────────────────────── Xray:0.0.0.0:selected-port
  └─ subscription URL ─ Cloudflare ── Caddy:443 ─ vps-proxy-sub:127.0.0.1:8765
```

Use two DNS names under one registered domain:

- `edge.example.com`: XHTTP host and SNI.
- `sub.example.com`: subscription endpoint.

Both may be proxied by Cloudflare. REALITY uses the VPS address directly.

## Modules and seams

### Xray data plane

Interface: independent XHTTP and REALITY UUIDs, XHTTP path, REALITY port/key/short ID/target/server name. XHTTP listens on loopback without TLS because Caddy owns TLS. REALITY listens publicly on its own explicitly selected port. Using separate UUIDs narrows credential rotation and leakage impact.

### Caddy edge adapter

Interface: two hostnames and two loopback upstreams. It routes only exact `/xhttp` plus `/xhttp/*`, and `/sub/*`; unmatched requests return 404. `/healthz` remains loopback-only by default. Cloudflare must use Full (strict), and CDN caching must be bypassed for proxy and subscription paths.

### Subscription module

Interface: one JSON configuration. The Go module validates once and pre-renders immutable outputs. It binds to loopback, exposes no admin API, compares tokens in constant time, returns 404 for invalid tokens, and sends `private, no-store` on subscriptions. Public paths are `/sub/<token>/clash.yaml` and `/sub/<token>/vless.txt`; local health is `/healthz`.

### Client selection

The operator supplies 1–32 explicit IP addresses or hostnames. If an entry is claimed to be a Cloudflare anycast IP, verify it against Cloudflare's current published CIDRs. Mihomo `url-test` evaluates the entries from the actual client network; DNS names can change independently and must be monitored. This is the correct seam for client-path quality.

## Removed from the default design

- Third-party Cloudflare IP scraping.
- VPS-side endpoint scoring presented as client quality.
- Runtime token rotation kept only in memory.
- Public generator/admin ports.
- Large remote rule-provider trees required for a minimal connection.

## Failure domains

- Cloudflare or DNS failure: REALITY may still work.
- REALITY port filtering: XHTTP may still work.
- Caddy failure: XHTTP and subscription fail; REALITY may work.
- Xray failure or VPS failure: both transports fail. A second VPS is required for host-level availability.

## Multi-VPS extension

Deploy the complete stack independently on each VPS. Give each VPS its own edge hostname, REALITY key, subscription configuration, monitoring, and rollback state. Aggregate the subscriptions at the client or a separately operated control plane; do not make one VPS depend on the other for its rescue path.
