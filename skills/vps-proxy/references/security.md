# Security model

## Protected values

Treat these as secrets or sensitive infrastructure data:

- Subscription token.
- XHTTP and REALITY UUIDs.
- REALITY private key.
- VPS address and SSH configuration.
- Cloudflare API credentials and origin information.
- Live subscription URLs and logs containing their paths.

Store server configuration outside the repository with mode `0600`. Return public keys and redacted summaries in reports; keep private keys and tokens out of command output whenever possible.

## Network surface

Default public ports are the already-confirmed SSH port, HTTP/HTTPS for Caddy, and the explicitly selected REALITY port. Bind Xray XHTTP and `vps-proxy-sub` to loopback. Use both the provider firewall and host firewall deliberately; never replace SSH rules until a second connection proves access still works.

Do not expose an HTTP admin API. Rotate a subscription token by replacing the protected JSON configuration and restarting the service, so the durable configuration and running state cannot diverge.

Keep `/healthz` on loopback unless the operator explicitly accepts public service fingerprinting. Use independent XHTTP and REALITY UUIDs so one leaked client credential does not force both transports to rotate.

## Cloudflare endpoint input

The default project accepts 1–32 operator-supplied endpoint IPs or DNS names and never downloads a third-party candidate table. Record the source and verification time. If an extension imports IPs, require all of the following before probing:

1. HTTPS source with a bounded response size.
2. IP parsing and private/reserved range rejection.
3. Allowlisting against current Cloudflare-published CIDRs.
4. A bounded candidate count, concurrency, timeout, and request rate.
5. A label that distinguishes server reachability from client-path quality.

## Public repository check

Before every push, inspect tracked files and the staged diff for:

- PEM/private-key markers.
- token, secret, password, cookie, bearer, or authorization assignments.
- non-documentation public IPs.
- domains other than `example.com` examples.
- home-directory paths, usernames, internal company names, logs, dumps, backups, and generated subscriptions.

An automated scan is supporting evidence, not permission to publish. Manually inspect the full staged diff.
