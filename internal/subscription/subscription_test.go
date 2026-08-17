package subscription

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testConfig() Config {
	return Config{
		Listen:            "127.0.0.1:8765",
		XHTTPUUID:         "11111111-1111-4111-8111-111111111111",
		EdgeDomain:        "edge.example.com",
		SubscriptionToken: "0123456789abcdef0123456789abcdef",
		XHTTPPath:         "/xhttp",
		Endpoints: []Endpoint{
			{Name: "XHTTP-A", Address: "192.0.2.10"},
			{Name: "XHTTP-B", Address: "198.51.100.20"},
		},
		Reality: &Reality{
			Name:       "REALITY",
			UUID:       "22222222-2222-4222-8222-222222222222",
			Address:    "203.0.113.30",
			Port:       9446,
			PublicKey:  "WwhzUUl8oZ1I3D9Iu2n6bhwGTTuG8IF2K8USl38NjEc",
			ShortID:    "a1b2c3d4",
			ServerName: "www.cloudflare.com",
		},
	}
}

func TestConfigRejectsPublicListenByDefault(t *testing.T) {
	cfg := testConfig()
	cfg.Listen = "0.0.0.0:8765"
	if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("expected loopback validation error, got %v", err)
	}
}

func TestLoadConfigRejectsUnknownAndTrailingJSON(t *testing.T) {
	for name, content := range map[string]string{
		"unknown":  `{"unexpected":true}`,
		"trailing": `{} {}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadConfig(path); err == nil {
				t.Fatalf("expected invalid JSON/config to fail: %s", content)
			}
		})
	}
}

func TestClashUsesCurrentMihomoFields(t *testing.T) {
	bundle, err := NewBundle(testConfig())
	if err != nil {
		t.Fatal(err)
	}
	data, _ := bundle.Clash()
	text := string(data)
	for _, required := range []string{
		"network: xhttp",
		"xhttp-opts:",
		"host: \"edge.example.com\"",
		"reality-opts:",
		"flow: xtls-rprx-vision",
		"GEOIP,CN,DIRECT",
	} {
		if !strings.Contains(text, required) {
			t.Fatalf("generated Clash config missing %q\n%s", required, text)
		}
	}
	if strings.Contains(text, "\n    reality:\n") {
		t.Fatal("legacy reality field must not be emitted")
	}
	if strings.Contains(text, "global-client-fingerprint:") {
		t.Fatal("removed global-client-fingerprint field must not be emitted")
	}
	if !strings.Contains(text, `uuid: "22222222-2222-4222-8222-222222222222"`) {
		t.Fatal("REALITY must use its independently rotatable UUID")
	}
}

func TestVLESSSubscriptionContainsBothTransports(t *testing.T) {
	bundle, err := NewBundle(testConfig())
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := bundle.VLESS()
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil {
		t.Fatal(err)
	}
	text := string(decoded)
	if strings.Count(text, "type=xhttp") != 2 || !strings.Contains(text, "security=reality") || !strings.Contains(text, "22222222-2222-4222-8222-222222222222") {
		t.Fatalf("unexpected VLESS subscription: %s", text)
	}
}

func TestClashWithoutRealityOmitsSingleMemberFallback(t *testing.T) {
	cfg := testConfig()
	cfg.Reality = nil
	bundle, err := NewBundle(cfg)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := bundle.Clash()
	text := string(data)
	if strings.Contains(text, `name: "FAILOVER"`) || strings.Contains(text, `name: "REALITY"`) {
		t.Fatalf("unexpected rescue groups without REALITY:\n%s", text)
	}
}

func TestHandlerHidesInvalidTokensAndSupportsETag(t *testing.T) {
	bundle, err := NewBundle(testConfig())
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(bundle)

	bad := httptest.NewRecorder()
	handler.ServeHTTP(bad, httptest.NewRequest(http.MethodGet, "/sub/wrong/clash.yaml", nil))
	if bad.Code != http.StatusNotFound {
		t.Fatalf("invalid token should look absent, got %d", bad.Code)
	}

	path := "/sub/0123456789abcdef0123456789abcdef/clash.yaml"
	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, path, nil))
	if first.Code != http.StatusOK || first.Header().Get("ETag") == "" {
		t.Fatalf("unexpected first response: code=%d etag=%q", first.Code, first.Header().Get("ETag"))
	}

	secondRequest := httptest.NewRequest(http.MethodGet, path, nil)
	secondRequest.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	handler.ServeHTTP(second, secondRequest)
	if second.Code != http.StatusNotModified {
		t.Fatalf("expected 304, got %d", second.Code)
	}
}
