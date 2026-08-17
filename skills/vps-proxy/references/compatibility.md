# Compatibility contract

Xray, XHTTP, REALITY, and Mihomo evolve independently. Treat compatibility as evidence captured for one deployment, not a permanent property of this repository.

The generated YAML targets Mihomo's Clash-compatible format. Do not infer XHTTP or REALITY support from the name "Clash" alone; record the exact client and version.

## Version lock

Record these fields before deployment:

```text
verified_at_utc=
xray_version=
mihomo_version=
caddy_version=
go_version=
xray_asset_sha256=
mihomo_asset_sha256=
caddy_asset_sha256=
xray_config_sha256=
caddy_config_sha256=
generated_clash_sha256=
caddy_route_test=
```

Use official release pages and current official configuration documentation. Record whether a selected release is stable or prerelease.

## Contract checks

- The bundled Xray template follows the current `streamSettings.method` form. If the selected Xray version uses another schema, update the staged file and validate it with that exact binary.
- XHTTP TLS terminates at Caddy, so Xray XHTTP security is `none` on a loopback listener.
- REALITY uses a public listener and the server-side client entry includes `flow: xtls-rprx-vision`.
- Mihomo nodes use `network: xhttp`, `xhttp-opts.host`, `xhttp-opts.path`, and `reality-opts`.
- Set `client-fingerprint` on each proxy. Do not emit the removed top-level `global-client-fingerprint` field.
- Caddy's upstream to Xray is plain HTTP unless the upstream is explicitly configured as HTTPS with a matching trust policy.
- Adapt the Caddyfile and confirm `handle` routes precede the fallback 404; syntax validation alone does not prove routing semantics.

## Required commands

```bash
xray version
xray run -test -config /path/to/xray.json
caddy version
caddy validate --config /path/to/Caddyfile
caddy adapt --config /path/to/Caddyfile --pretty
mihomo -v
mihomo -t -f /path/to/clash.yaml
go version
```

If any required binary is unavailable, mark that contract unverified. Do not substitute a documentation read for executable validation.

## Official references

- [Xray transport configuration](https://xtls.github.io/en/config/transport.html)
- [Xray XHTTP transport](https://xtls.github.io/en/config/transports/xhttp.html)
- [Xray VLESS inbound](https://xtls.github.io/en/config/inbounds/vless.html)
- [Mihomo VLESS proxy](https://wiki.metacubex.one/en/config/proxies/vless/)
- [Mihomo XHTTP transport](https://wiki.metacubex.one/en/config/proxies/transport/xhttp/)
- [Caddy reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
