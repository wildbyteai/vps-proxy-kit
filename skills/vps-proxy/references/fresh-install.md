# Fresh Debian installation

Use this only for an operator-owned blank Debian host. It is a preparation phase, not permission to connect or write.

## Baseline and rollback

1. Confirm Debian release, CPU architecture, provider console access, current SSH port, active session, provider firewall, and host firewall.
2. Capture installed packages, listeners, systemd units, disk space, time sync, DNS, and whether `/etc/xray`, `/etc/caddy`, `/etc/vps-proxy`, or matching users already exist.
3. Create a provider snapshot when available. Also define uninstall rollback: files, users, packages, units, firewall entries, DNS records, and Cloudflare settings to remove or restore.
4. Keep the current SSH session open. Add rules before removing any old rule, then prove access through a second connection.

## Trusted installation sources

- Select explicit stable versions from the official Xray-core, Caddy, Mihomo, and Go release channels.
- Download to staging; do not pipe network output into a shell.
- Verify the publisher-provided checksum or signature before installing. Record URLs, hashes, versions, architecture, and verification time in `versions.lock` or the change record.
- Build `vps-proxy-sub` from a reviewed commit of the `vps-proxy-kit` repository root. The Skill package by itself does not contain the Go application source.
- Install Xray and Caddy systemd units using their official package/release guidance, then inspect the exact unit files and runtime users before enabling them.

## First-start order

1. Create protected runtime identities and directories.
2. Install verified binaries without starting public listeners.
3. Stage and validate Xray, Caddy, subscription, and Mihomo configurations.
4. Establish firewall rules with SSH lockout protection.
5. Start Xray and the loopback subscription service; validate locally.
6. Configure Cloudflare and origin TLS using [cloudflare.md](cloudflare.md).
7. Start Caddy, then perform external XHTTP and subscription checks.
8. Open the selected REALITY port and test it separately.

Do not declare success until the removal rollback and the real client paths have both been exercised.
