package subscription

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Bundle struct {
	config    Config
	clash     []byte
	vless     []byte
	clashETag string
	vlessETag string
}

func NewBundle(cfg Config) (*Bundle, error) {
	applyDefaults(&cfg)
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	clash := renderClash(cfg)
	vless := renderVLESS(cfg)
	return &Bundle{
		config:    cfg,
		clash:     clash,
		vless:     vless,
		clashETag: etag(clash),
		vlessETag: etag(vless),
	}, nil
}

func (b *Bundle) Clash() ([]byte, string) {
	return append([]byte(nil), b.clash...), b.clashETag
}

func (b *Bundle) VLESS() ([]byte, string) {
	return append([]byte(nil), b.vless...), b.vlessETag
}

func (b *Bundle) Config() Config { return b.config }

func renderClash(cfg Config) []byte {
	var b strings.Builder
	b.WriteString(`mixed-port: 7890
allow-lan: false
mode: rule
log-level: info
ipv6: false
external-controller: "127.0.0.1:9090"
unified-delay: true
tcp-concurrent: true

dns:
  enable: true
  ipv6: false
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  default-nameserver:
    - 223.5.5.5
    - 119.29.29.29
  nameserver:
    - "https://doh.pub/dns-query"
    - "https://dns.alidns.com/dns-query"
    - "https://1.1.1.1/dns-query"

proxies:
`)
	for _, endpoint := range cfg.Endpoints {
		fmt.Fprintf(&b, `  - name: %s
    type: vless
    server: %s
    port: 443
    uuid: %s
    network: xhttp
    tls: true
    udp: true
    servername: %s
    client-fingerprint: chrome
    xhttp-opts:
      host: %s
      path: %s
`, yamlString(endpoint.Name), yamlString(endpoint.Address), yamlString(cfg.XHTTPUUID), yamlString(cfg.EdgeDomain), yamlString(cfg.EdgeDomain), yamlString(cfg.XHTTPPath))
	}
	if cfg.Reality != nil {
		r := cfg.Reality
		fmt.Fprintf(&b, `  - name: %s
    type: vless
    server: %s
    port: %d
    uuid: %s
    network: tcp
    tls: true
    udp: true
    flow: xtls-rprx-vision
    servername: %s
    client-fingerprint: chrome
    reality-opts:
      public-key: %s
      short-id: %s
`, yamlString(r.Name), yamlString(r.Address), r.Port, yamlString(r.UUID), yamlString(r.ServerName), yamlString(r.PublicKey), yamlString(r.ShortID))
	}

	b.WriteString("\nproxy-groups:\n")
	b.WriteString("  - name: \"AUTO\"\n    type: url-test\n    proxies:\n")
	for _, endpoint := range cfg.Endpoints {
		fmt.Fprintf(&b, "      - %s\n", yamlString(endpoint.Name))
	}
	b.WriteString("    url: \"https://cp.cloudflare.com\"\n    interval: 300\n    tolerance: 50\n    lazy: true\n")

	if cfg.Reality != nil {
		b.WriteString("  - name: \"FAILOVER\"\n    type: fallback\n    proxies:\n      - \"AUTO\"\n")
		fmt.Fprintf(&b, "      - %s\n", yamlString(cfg.Reality.Name))
		b.WriteString("    url: \"https://cp.cloudflare.com\"\n    interval: 60\n\n")
	}

	b.WriteString("  - name: \"PROXY\"\n    type: select\n    proxies:\n      - \"AUTO\"\n")
	if cfg.Reality != nil {
		b.WriteString("      - \"FAILOVER\"\n")
		fmt.Fprintf(&b, "      - %s\n", yamlString(cfg.Reality.Name))
	}
	b.WriteString("      - \"DIRECT\"\n\nrules:\n  - GEOIP,CN,DIRECT\n  - MATCH,PROXY\n")
	return []byte(b.String())
}

func renderVLESS(cfg Config) []byte {
	links := make([]string, 0, len(cfg.Endpoints)+1)
	for _, endpoint := range cfg.Endpoints {
		q := url.Values{}
		q.Set("type", "xhttp")
		q.Set("encryption", "none")
		q.Set("security", "tls")
		q.Set("sni", cfg.EdgeDomain)
		q.Set("fp", "chrome")
		q.Set("path", cfg.XHTTPPath)
		q.Set("host", cfg.EdgeDomain)
		links = append(links, fmt.Sprintf("vless://%s@%s:443?%s#%s", cfg.XHTTPUUID, endpoint.Address, q.Encode(), url.QueryEscape(endpoint.Name)))
	}
	if cfg.Reality != nil {
		r := cfg.Reality
		q := url.Values{}
		q.Set("type", "tcp")
		q.Set("encryption", "none")
		q.Set("security", "reality")
		q.Set("flow", "xtls-rprx-vision")
		q.Set("sni", r.ServerName)
		q.Set("fp", "chrome")
		q.Set("pbk", r.PublicKey)
		q.Set("sid", r.ShortID)
		links = append(links, fmt.Sprintf("vless://%s@%s:%d?%s#%s", r.UUID, r.Address, r.Port, q.Encode(), url.QueryEscape(r.Name)))
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(strings.Join(links, "\n")))
	return []byte(encoded + "\n")
}

func yamlString(value string) string { return strconv.Quote(value) }

func etag(data []byte) string {
	sum := sha256.Sum256(data)
	return fmt.Sprintf(`"%x"`, sum[:16])
}
