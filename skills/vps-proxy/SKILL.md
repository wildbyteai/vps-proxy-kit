---
name: vps-proxy
description: 安全设计、生成、验证、部署和运维自建 VPS 代理订阅栈。用户提到 VPS 代理、VLESS、XHTTP、REALITY、Cloudflare CDN、Caddy、Mihomo/Clash 订阅、订阅 token、单 VPS 架构、代理节点故障或迁移时使用。
---

# VPS Proxy

把每次操作当作一次**变更窗口**：先确定目标和回滚点，再生成配置，验证通过后才触碰服务器。

## 入口判断

先判断请求需要哪些阶段；一次任务可以按顺序经过多个阶段：

- **设计**：比较拓扑、协议、域名、端口或高可用方案。读取 [architecture.md](references/architecture.md) 和 [security.md](references/security.md)。
- **生成**：创建订阅配置、Xray、Caddy 或 systemd 文件。使用 `assets/`，真实秘密只写到仓库外的临时或服务器路径。
- **首次安装**：读取 [fresh-install.md](references/fresh-install.md)、[cloudflare.md](references/cloudflare.md) 和 [compatibility.md](references/compatibility.md)。
- **部署/升级**：读取 [deployment.md](references/deployment.md)、[cloudflare.md](references/cloudflare.md) 和 [compatibility.md](references/compatibility.md)。
- **运维/排障**：读取 [operations.md](references/operations.md)，从健康检查和当前生效配置开始。
- **多 VPS**：先说明单 VPS 无法提供主机级高可用，再按 architecture 的扩展方案设计。

## 1. 建立变更窗口

确认以下事实：

1. 精确目标主机、环境和所有权。
2. 本次是只读诊断、生成文件，还是获准写入服务器。
3. 当前 Xray、Mihomo、Caddy 与操作系统版本。
4. 现有配置、监听端口、Cloudflare DNS/SSL 状态和可用回滚副本。
5. 客户端是否为支持 XHTTP/REALITY 的 Mihomo，以及精确版本。
6. Cloudflare endpoint 是 IP 还是主机名、来源、数量和 CIDR 核验结果。
7. 真实秘密将保存在哪里；公开仓库只保留占位符。

目标不明确时保持只读。完成标准：目标、权限、版本和回滚位置都能被复述且不存在猜测。

## 2. 选择架构

默认使用：

```text
XHTTP: 客户端 → Cloudflare → Caddy:443 → Xray:127.0.0.1:8444
REALITY: 客户端 → VPS_IP:已确认的独立端口 → Xray
订阅: 客户端 → Cloudflare → Caddy:443 → vps-proxy-sub:127.0.0.1:8765
```

关键决策：

- Caddy 终止 XHTTP TLS；本机到 Xray 使用明文回环连接。
- REALITY 使用独立公网端口、独立 UUID 和 `xtls-rprx-vision`，不经过 Cloudflare。
- 订阅服务默认只监听回环地址，没有公共管理端点。
- Cloudflare endpoint 由操作者显式提供，客户端 `url-test` 测量真实客户端路径。
- 服务端不抓第三方“优选 IP”网页，不把回源 TTFB 当作客户端质量。

完成标准：每条链路的 TLS 终止点、监听地址、失败域和救援路径均已写清。

## 3. 锁定兼容版本

按 [compatibility.md](references/compatibility.md) 核对官方文档并记录版本锁。不要把“最新版本”当作兼容性证明。

至少确认：

- Xray XHTTP 服务端字段与模板一致。
- Xray REALITY 用户包含 `flow: xtls-rprx-vision`。
- Mihomo 使用 `xhttp-opts.host/path` 和 `reality-opts`。
- Caddy upstream 协议与 Xray 本地监听一致。

完成标准：版本锁和四项协议契约都有验证证据。

## 4. 生成到 staging

把 `assets/` 中的模板复制到一个新建的 staging 目录，再替换占位符：

- `config.json.example` → `/etc/vps-proxy/config.json`
- `Caddyfile.example` → `/etc/caddy/Caddyfile`
- `xray.json.example` → `/etc/xray/config.json`
- `vps-proxy-sub.service` → `/etc/systemd/system/vps-proxy-sub.service`
- `versions.lock.example` → 本次部署的版本证据

分别生成 XHTTP UUID、REALITY UUID、订阅 token 和 REALITY 密钥；选择并验证 REALITY target/SNI 和公网端口。只显示必要结果，不写入日志或仓库。完成标准：staging 中没有未替换占位符，公开目录中没有真实秘密。

## 5. 本地验证

对 staging 和源码执行：

```bash
go test -race ./...
go vet ./...
go run ./cmd/vps-proxy-sub -config /path/to/config.json check
xray run -test -config /path/to/xray.json
caddy validate --config /path/to/Caddyfile
mihomo -t -f /path/to/generated-clash.yaml
python3 skills/vps-proxy/scripts/check-skill.py skills/vps-proxy
```

某个二进制不可用时，将该项标为“未验证”，不得改写成通过。完成标准：所有适用验证通过，未验证项明确列出且不会被部署步骤掩盖。

## 6. 应用、验证和回滚

服务器写入必须遵循 [deployment.md](references/deployment.md)：先备份、展示 diff、再次确认目标，再原子替换并重启。Cloudflare DNS、代理、SSL 与缓存规则是独立外部状态，按 [cloudflare.md](references/cloudflare.md) 单独记录前值和回滚动作。

验证顺序：

1. 本机端口和 systemd 状态。
2. 仅在 VPS 本机请求 `http://127.0.0.1:8765/healthz`。
3. 请求 `/sub/<token>/clash.yaml` 和 `/sub/<token>/vless.txt`，并确认无效 token 返回 404。
4. Mihomo 配置加载。
5. XHTTP 真实出站。
6. REALITY 真实出站。
7. 国内直连和国外代理规则。

任一关键项失败时停止扩散变更，恢复同一变更窗口开始前的配置和二进制。完成标准：主线路、救援线路和回滚路径都经过实际检查。

## 公开交付门禁

运行 `scripts/check-skill.py`、仓库测试和秘密扫描；逐文件检查即将公开的 diff。公开交付只包含占位符、文档网段和合成凭据，不包含本机路径、真实域名、服务器信息、token、UUID、密钥或 Cloudflare/SSH 凭据。
