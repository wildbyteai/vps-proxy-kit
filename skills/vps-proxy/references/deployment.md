# Deployment

## Prepare

For a blank host, complete [fresh-install.md](fresh-install.md) first. Run build commands from the `vps-proxy-kit` repository root containing `cmd/vps-proxy-sub`; an installed Skill directory alone is not the application source tree.

1. Record the exact target host and authorization.
2. Capture `systemctl status`, active listeners, current versions, and current configuration hashes.
3. Create a timestamped backup directory owned by root.
4. Copy current Xray, Caddy, subscription config, service unit, and binary into that directory. If this is the first install, record a baseline of absent files/services and prepare an uninstall rollback.
5. Render all new files in a local staging directory.

Create the runtime identity before installing the service:

```bash
useradd --system --home /nonexistent --shell /usr/sbin/nologin vps-proxy
install -d -o vps-proxy -g vps-proxy -m 0750 /etc/vps-proxy
install -o vps-proxy -g vps-proxy -m 0600 config.json /etc/vps-proxy/config.json
```

## Validate before upload

Run repository tests, subscription config check, Xray config test, Caddy validation, and Mihomo config test. Record the versions used for each validation in `versions.lock`.

Build the target binary explicitly for the server architecture, for example:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o vps-proxy-sub ./cmd/vps-proxy-sub
```

## Review

Show a redacted diff between current and staged configuration. Confirm:

- XHTTP upstream is loopback and plaintext after Caddy TLS termination.
- REALITY server user and client both use `xtls-rprx-vision`.
- XHTTP and REALITY use independently rotatable UUIDs.
- subscription and XHTTP paths match Caddy routes.
- public firewall rules expose only intended ports.
- the old configuration and binary remain recoverable.

## Apply

Apply only after the exact host and diff are approved. Upload to temporary paths on the same filesystem, set ownership and permissions, then rename into place. Reload systemd only after unit validation. Restart one module at a time in dependency order: Xray, subscription server, Caddy. Treat Cloudflare DNS, proxy, SSL, cache, and provider-firewall changes as separate approved steps with captured previous values.

## Verify

Check local listeners and logs first, then `/healthz`, subscription downloads, Mihomo parsing, XHTTP outbound, REALITY outbound, and routing behaviour. Do not call a deployment successful from process status alone.

## Roll back

Stop after the first failed critical check. Restore the complete backup set from the same change window, reload systemd, restart the previous services, and repeat the verification sequence. Never roll back only one binary when its schema or configuration changed with another module.
