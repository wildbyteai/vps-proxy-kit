package subscription

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"strings"
)

type Config struct {
	Listen            string     `json:"listen"`
	AllowPublicListen bool       `json:"allow_public_listen"`
	XHTTPUUID         string     `json:"xhttp_uuid"`
	EdgeDomain        string     `json:"edge_domain"`
	SubscriptionToken string     `json:"subscription_token"`
	XHTTPPath         string     `json:"xhttp_path"`
	Endpoints         []Endpoint `json:"endpoints"`
	Reality           *Reality   `json:"reality,omitempty"`
}

type Endpoint struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Reality struct {
	Name       string `json:"name"`
	UUID       string `json:"uuid,omitempty"`
	Address    string `json:"address"`
	Port       int    `json:"port"`
	PublicKey  string `json:"public_key"`
	ShortID    string `json:"short_id"`
	ServerName string `json:"server_name"`
}

type Summary struct {
	Listen        string `json:"listen"`
	EdgeDomain    string `json:"edge_domain"`
	XHTTPPath     string `json:"xhttp_path"`
	EndpointCount int    `json:"endpoint_count"`
	HasReality    bool   `json:"has_reality"`
}

var (
	uuidPattern      = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)
	tokenPattern     = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)
	publicKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	shortIDPattern   = regexp.MustCompile(`^[0-9a-fA-F]{2,16}$`)
)

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected trailing JSON value")
		}
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	applyDefaults(&cfg)
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Listen == "" {
		cfg.Listen = "127.0.0.1:8765"
	}
	if cfg.XHTTPPath == "" {
		cfg.XHTTPPath = "/xhttp"
	}
	for i := range cfg.Endpoints {
		if cfg.Endpoints[i].Name == "" {
			cfg.Endpoints[i].Name = fmt.Sprintf("XHTTP-%02d", i+1)
		}
	}
	if cfg.Reality != nil {
		if cfg.Reality.Name == "" {
			cfg.Reality.Name = "REALITY"
		}
	}
}

func (cfg Config) Validate() error {
	var problems []string
	if !uuidPattern.MatchString(cfg.XHTTPUUID) {
		problems = append(problems, "xhttp_uuid must be a valid RFC 4122 UUID")
	}
	if !validHostname(cfg.EdgeDomain) || net.ParseIP(cfg.EdgeDomain) != nil {
		problems = append(problems, "edge_domain must be a DNS hostname")
	}
	if !tokenPattern.MatchString(cfg.SubscriptionToken) {
		problems = append(problems, "subscription_token must be 32-128 URL-safe characters")
	}
	if strings.ContainsAny(cfg.XHTTPPath, "?# \t\r\n") || !strings.HasPrefix(cfg.XHTTPPath, "/") {
		problems = append(problems, "xhttp_path must be an absolute path without query or fragment")
	}
	if len(cfg.Endpoints) == 0 {
		problems = append(problems, "at least one XHTTP endpoint is required")
	}
	if len(cfg.Endpoints) > 32 {
		problems = append(problems, "at most 32 XHTTP endpoints are allowed")
	}
	seenNames := map[string]bool{}
	for i, endpoint := range cfg.Endpoints {
		if strings.TrimSpace(endpoint.Name) == "" {
			problems = append(problems, fmt.Sprintf("endpoints[%d].name is required", i))
		}
		if seenNames[endpoint.Name] {
			problems = append(problems, fmt.Sprintf("endpoint name %q is duplicated", endpoint.Name))
		}
		seenNames[endpoint.Name] = true
		if net.ParseIP(endpoint.Address) == nil && !validHostname(endpoint.Address) {
			problems = append(problems, fmt.Sprintf("endpoints[%d].address must be an IP or DNS hostname", i))
		}
	}
	if err := validateListen(cfg.Listen, cfg.AllowPublicListen); err != nil {
		problems = append(problems, err.Error())
	}
	if cfg.Reality != nil {
		if !uuidPattern.MatchString(cfg.Reality.UUID) {
			problems = append(problems, "reality.uuid must be a valid RFC 4122 UUID")
		}
		if net.ParseIP(cfg.Reality.Address) == nil && !validHostname(cfg.Reality.Address) {
			problems = append(problems, "reality.address must be an IP or DNS hostname")
		}
		if cfg.Reality.Port < 1 || cfg.Reality.Port > 65535 {
			problems = append(problems, "reality.port must be between 1 and 65535")
		}
		if !publicKeyPattern.MatchString(cfg.Reality.PublicKey) {
			problems = append(problems, "reality.public_key must be a 43-character X25519 public key")
		}
		if !shortIDPattern.MatchString(cfg.Reality.ShortID) || len(cfg.Reality.ShortID)%2 != 0 {
			problems = append(problems, "reality.short_id must be 2-16 hexadecimal characters with even length")
		}
		if !validHostname(cfg.Reality.ServerName) {
			problems = append(problems, "reality.server_name must be a DNS hostname")
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

func validateListen(value string, allowPublic bool) error {
	host, port, err := net.SplitHostPort(value)
	if err != nil || port == "" {
		return errors.New("listen must be in host:port form")
	}
	if allowPublic {
		return nil
	}
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("listen must use a loopback address unless allow_public_listen is true")
	}
	return nil
}

func validHostname(value string) bool {
	if value == "" || len(value) > 253 || strings.ContainsAny(value, " <>/\\\t\r\n") {
		return false
	}
	value = strings.TrimSuffix(value, ".")
	labels := strings.Split(value, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, c := range label {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	return true
}

func (cfg Config) Summary() Summary {
	return Summary{
		Listen:        cfg.Listen,
		EdgeDomain:    cfg.EdgeDomain,
		XHTTPPath:     cfg.XHTTPPath,
		EndpointCount: len(cfg.Endpoints),
		HasReality:    cfg.Reality != nil,
	}
}
