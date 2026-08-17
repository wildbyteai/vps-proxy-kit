# Operations

## Health sequence

1. `systemctl status xray caddy vps-proxy-sub`.
2. Confirm listeners for 443, 8444 loopback, 8765 loopback, and the REALITY port.
3. Request `http://127.0.0.1:8765/healthz` locally.
4. Request `/sub/<token>/clash.yaml` and `/sub/<token>/vless.txt` without printing the token in shared logs; verify an invalid token receives 404.
5. Validate the downloaded Mihomo file.
6. Test XHTTP and REALITY separately with real outbound requests.

## Common failures

- Caddy 502 on XHTTP: check whether Xray expects TLS while Caddy sends plaintext, or whether the path differs.
- XHTTP subscription loads but nodes fail: confirm `xhttp-opts.host`, SNI, path, Cloudflare proxy state, SSL mode, and cache bypass.
- REALITY fails: confirm public port, firewall, public/private key pair, short ID, server name, and matching Vision flow.
- Subscription returns 404: confirm the durable token in `/etc/vps-proxy/config.json`, the requested path, and the running process start time.
- Config works after start but breaks after restart: compare the durable config with the previously running state; runtime-only mutation is intentionally unsupported.

## Rotation

Generate a new token, prepare a new protected config, validate it, atomically replace the file, restart `vps-proxy-sub`, then update clients. Keep the previous config only inside the protected rollback directory and remove it after the change window closes.

Rotate the XHTTP UUID, REALITY UUID, or REALITY keys as coordinated but independently scoped data-plane changes. Maintain an overlap window only when the selected Xray configuration supports two explicit users; remove the old user after all clients move.

## Monitoring

Monitor service restarts, Caddy 4xx/5xx rates without logging subscription paths, health failures, certificate renewal, disk pressure, clock skew, and both real client transports. A VPS-side HTTP probe cannot replace a client-side connectivity test.
