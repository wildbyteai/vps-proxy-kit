# Cloudflare state and origin TLS

Cloudflare is external mutable state. Read current values first and do not infer authorization to change them from permission to edit the VPS.

## Required decisions

Record for both hostnames:

- zone and account ownership;
- DNS value, TTL, and proxy state;
- SSL/TLS mode;
- origin certificate strategy;
- cache, WAF, rate-limit, and redirect rules that can affect `/xhttp`, `/sub/*`, or Web traffic;
- previous values and exact rollback actions.

Use `edge.example.com` for XHTTP and `sub.example.com` for subscriptions. Keep REALITY outside Cloudflare and point clients directly to the authorized VPS address.

## Origin TLS

Use Full (strict). Choose one origin-certificate path explicitly:

1. Caddy public ACME certificate: confirm public DNS and challenge reachability before relying on automatic HTTPS.
2. DNS-01: use a Caddy build containing the reviewed Cloudflare DNS module and a narrowly scoped token; do not assume the standard binary contains that module.
3. Cloudflare Origin CA: install the certificate and protected private key explicitly, configure Caddy to use them, and record renewal ownership.

The bundled Caddyfile assumes Caddy public ACME. If another path is chosen, modify the staged Caddyfile and validate that exact file; never leave the choice implicit.

## Routing and cache contract

- XHTTP is allowed only at exact `/xhttp` and `/xhttp/*`.
- Subscriptions are allowed only at `/sub/<token>/clash.yaml` and `/sub/<token>/vless.txt` through the `/sub/*` route.
- `/healthz` stays local by default.
- Bypass CDN caching for XHTTP and subscription paths. Preserve streaming behaviour and do not add redirects or transformations to them.
- After adapting the Caddyfile, inspect route order and make request-level checks: valid paths reach their upstream; `/xhttpfoo`, `/healthz`, missing tokens, and unrelated paths do not.

Cloudflare rollback must restore DNS, proxy status, SSL mode, certificates, cache/WAF rules, and provider firewall state together with the server rollback.
