package spore

import (
	"encoding/base64"
	"encoding/json"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/redstone-md/moss"
)

// testCertificate has the shape of a fast relay certificate: expires (8) ||
// Ed25519 signature (64).
var testCertificate = base64.StdEncoding.EncodeToString(make([]byte, 72))

func fastRelay(maxKBPS int, fast moss.FastRelayConfig) moss.OnionRelayConfig {
	return moss.OnionRelayConfig{Enabled: true, MaxBandwidthKBPS: maxKBPS, Operator: "mosh", Fast: &fast}
}

func validFast() moss.FastRelayConfig {
	return moss.FastRelayConfig{IssuerKey: "aXNzdWVy", IssuerName: "mosh", Certificate: testCertificate}
}

func loadConfig(t *testing.T, raw string) Config {
	t.Helper()
	cfg := DefaultConfig()
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestOnionRelayIsOffByDefault(t *testing.T) {
	s := &Spore{cfg: loadConfig(t, `{}`)}
	if got := s.toMossConfig().OnionRelay; got != nil {
		t.Fatalf("a config without onion_relay must not reach Moss, got %+v", got)
	}
}

func TestDisabledOnionRelayDoesNotReachMoss(t *testing.T) {
	s := &Spore{cfg: loadConfig(t, `{"onion_relay": {"enabled": false, "operator": "mosh"}}`)}
	if got := s.toMossConfig().OnionRelay; got != nil {
		t.Fatalf("a disabled onion_relay must not reach Moss, got %+v", got)
	}
}

func TestOnionRelayPassesThroughWithMossKeys(t *testing.T) {
	s := &Spore{cfg: loadConfig(t, `{"onion_relay": {
		"enabled": true, "max_bandwidth_kbps": 4096, "operator": "mosh",
		"fast": {"issuer_key": "aXNzdWVy", "issuer_name": "mosh", "pass_kbps": 512,
			"spent_path": "/var/lib/mossspore/spent", "certificate": "Y2VydA=="}}}`)}

	want := &moss.OnionRelayConfig{
		Enabled: true, MaxBandwidthKBPS: 4096, Operator: "mosh",
		Fast: &moss.FastRelayConfig{
			IssuerKey: "aXNzdWVy", IssuerName: "mosh", PassKBPS: 512,
			SpentPath: "/var/lib/mossspore/spent", Certificate: "Y2VydA==",
		},
	}
	if got := s.toMossConfig().OnionRelay; !reflect.DeepEqual(got, want) {
		t.Fatalf("onion_relay reached Moss as %+v, want %+v", got, want)
	}
}

func TestMossTakesTheOnionRelayBlock(t *testing.T) {
	cfg := loadConfig(t, `{"axiom": {"disabled": true},
		"onion_relay": {"enabled": true, "max_bandwidth_kbps": 4096, "operator": "mosh"}}`)
	cfg.IdentityPath = filepath.Join(t.TempDir(), "identity.key")
	node, err := moss.NewNode("", nil, (&Spore{cfg: cfg}).toMossConfig())
	if err != nil {
		t.Fatal(err)
	}

	want := moss.OnionRelayConfig{Enabled: true, MaxBandwidthKBPS: 4096, Operator: "mosh"}
	if got := node.OnionRelay(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Moss runs onion relay %+v, want %+v", got, want)
	}
}

func TestNormalizeKeepsSpentTokensBesideIdentity(t *testing.T) {
	c := DefaultConfig()
	c.IdentityPath = "/var/lib/mossspore/identity.key"
	c.OnionRelay = fastRelay(2048, validFast())
	c.Normalize()
	if got := c.OnionRelay.Fast.SpentPath; got != filepath.Join("/var/lib/mossspore", "spent-tokens") {
		t.Fatalf("a fast relay must keep spent tokens across restarts, got spent_path %q", got)
	}
}

func TestNormalizeKeepsExplicitSpentPath(t *testing.T) {
	fast := validFast()
	fast.SpentPath = "/srv/spent"
	c := DefaultConfig()
	c.OnionRelay = fastRelay(2048, fast)
	c.Normalize()
	if got := c.OnionRelay.Fast.SpentPath; got != "/srv/spent" {
		t.Fatalf("explicit spent_path must be preserved, got %q", got)
	}
}

func TestValidateOnionRelay(t *testing.T) {
	with := func(edit func(*moss.FastRelayConfig)) moss.FastRelayConfig {
		f := validFast()
		edit(&f)
		return f
	}
	cases := []struct {
		name  string
		relay moss.OnionRelayConfig
		err   string
	}{
		{"off", moss.OnionRelayConfig{}, ""},
		{"disabled block is ignored", moss.OnionRelayConfig{MaxBandwidthKBPS: -1, Fast: &moss.FastRelayConfig{}}, ""},
		{"plain relay", moss.OnionRelayConfig{Enabled: true, Operator: "mosh"}, ""},
		{"negative budget", moss.OnionRelayConfig{Enabled: true, MaxBandwidthKBPS: -1}, "max_bandwidth_kbps"},
		{"fast relay with one call", fastRelay(2048, validFast()), ""},
		{"fast relay on the default budget", fastRelay(0, validFast()), "max_bandwidth_kbps"},
		{"fast relay below one call", fastRelay(2047, validFast()), "max_bandwidth_kbps"},
		{"smaller passes fit a smaller budget", fastRelay(1024, with(func(f *moss.FastRelayConfig) { f.PassKBPS = 512 })), ""},
		{"a pass too large to double", fastRelay(4096, with(func(f *moss.FastRelayConfig) { f.PassKBPS = math.MaxInt/2 + 1 })), "max_bandwidth_kbps"},
		{"negative pass", fastRelay(2048, with(func(f *moss.FastRelayConfig) { f.PassKBPS = -1 })), "pass_kbps"},
		{"no issuer key", fastRelay(2048, with(func(f *moss.FastRelayConfig) { f.IssuerKey = "" })), "issuer_key"},
		{"issuer key not base64", fastRelay(2048, with(func(f *moss.FastRelayConfig) { f.IssuerKey = "not base64!" })), "issuer_key"},
		{"no issuer name", fastRelay(2048, with(func(f *moss.FastRelayConfig) { f.IssuerName = "" })), "issuer_name"},
		{"no certificate", fastRelay(2048, with(func(f *moss.FastRelayConfig) { f.Certificate = "" })), "certificate"},
		{"truncated certificate", fastRelay(2048, with(func(f *moss.FastRelayConfig) { f.Certificate = "Y2VydA==" })), "certificate"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := DefaultConfig()
			c.OnionRelay = tc.relay
			err := c.Validate()
			switch {
			case tc.err == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)):
				t.Fatalf("want an error naming %q, got %v", tc.err, err)
			}
		})
	}
}

func TestValidateRefusesWhitespaceInMeshID(t *testing.T) {
	c := DefaultConfig()
	c.MeshID = "my room"
	if err := c.Validate(); err == nil {
		t.Fatal("a mesh_id with whitespace must be refused")
	}
}
