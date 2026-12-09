package spore

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultConfigIsRoomlessRelay(t *testing.T) {
	c := DefaultConfig()
	if c.MeshID != "" {
		t.Fatalf("default spore should be a roomless relay (empty mesh_id), got %q", c.MeshID)
	}
}

func TestNormalizePreservesMeshID(t *testing.T) {
	c := DefaultConfig()
	c.MeshID = "my-room"
	c.Normalize()
	if c.MeshID != "my-room" {
		t.Fatalf("Normalize must preserve an explicit mesh_id, got %q", c.MeshID)
	}
}

func TestNormalizeDefaultsPersistentIdentity(t *testing.T) {
	c := DefaultConfig()
	c.IdentityPath = ""
	c.Normalize()
	if c.IdentityPath == "" {
		t.Fatal("empty identity_path should default to a persistent state-dir path")
	}
}

func TestNormalizeKeepsExplicitIdentity(t *testing.T) {
	c := DefaultConfig()
	c.IdentityPath = "/custom/id.key"
	c.Normalize()
	if c.IdentityPath != "/custom/id.key" {
		t.Fatalf("explicit identity_path must be preserved, got %q", c.IdentityPath)
	}
}

// fileConfig differs from DefaultConfig and from every value the env tests
// set, so an override is visible on both bases. Its onion relay is on, so
// "on" shows over the default and "off" over the file.
const fileConfig = `{"listen_port": 4001, "relay": {"enabled": true, "max_bandwidth_kbps": 2048},
	"onion_relay": {"enabled": true, "max_bandwidth_kbps": 4096, "operator": "file"}}`

func TestApplyEnvOverridesConfig(t *testing.T) {
	cases := []struct {
		name, env, value string
		field            func(Config) any
		want             any
	}{
		{"listen port", "MOSSSPORE_LISTEN_PORT", "51712", func(c Config) any { return c.ListenPort }, 51712},
		{"onion relay on", "MOSSSPORE_ONION_RELAY", "1", func(c Config) any { return c.OnionRelay.Enabled }, true},
		{"onion relay off", "MOSSSPORE_ONION_RELAY", "OFF", func(c Config) any { return c.OnionRelay.Enabled }, false},
		{"onion operator", "MOSSSPORE_ONION_OPERATOR", "mosh/flux", func(c Config) any { return c.OnionRelay.Operator }, "mosh/flux"},
		{"onion budget", "MOSSSPORE_ONION_MAX_KBPS", "8192", func(c Config) any { return c.OnionRelay.MaxBandwidthKBPS }, 8192},
		{"relay budget", "MOSSSPORE_RELAY_MAX_KBPS", "512", func(c Config) any { return c.Relay.MaxBandwidthKBPS }, 512},
	}
	bases := map[string]func(*testing.T) Config{
		"default": func(*testing.T) Config { return DefaultConfig() },
		"file":    func(t *testing.T) Config { return loadConfig(t, fileConfig) },
	}
	for _, tc := range cases {
		for baseName, base := range bases {
			t.Run(tc.name+" over "+baseName, func(t *testing.T) {
				t.Setenv(tc.env, tc.value)
				c := base(t)
				if err := c.ApplyEnv(); err != nil {
					t.Fatal(err)
				}
				if got := tc.field(c); got != tc.want {
					t.Fatalf("%s=%s gave %v, want %v", tc.env, tc.value, got, tc.want)
				}
			})
		}
	}
}

func TestApplyEnvLeavesConfigWhenUnset(t *testing.T) {
	for _, name := range []string{"MOSSSPORE_LISTEN_PORT", "MOSSSPORE_ONION_RELAY",
		"MOSSSPORE_ONION_OPERATOR", "MOSSSPORE_ONION_MAX_KBPS", "MOSSSPORE_RELAY_MAX_KBPS"} {
		t.Setenv(name, "") // restores the caller's value afterwards
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []Config{DefaultConfig(), loadConfig(t, fileConfig)} {
		got := want
		if err := got.ApplyEnv(); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("no MOSSSPORE_* variables changed the config to %+v", got)
		}
	}
}

func TestApplyEnvRefusesInvalidValues(t *testing.T) {
	cases := []struct{ env, value string }{
		{"MOSSSPORE_LISTEN_PORT", "abc"},
		{"MOSSSPORE_LISTEN_PORT", "65536"},
		{"MOSSSPORE_LISTEN_PORT", "-1"},
		{"MOSSSPORE_LISTEN_PORT", ""},
		{"MOSSSPORE_ONION_RELAY", "maybe"},
		{"MOSSSPORE_ONION_RELAY", ""},
		{"MOSSSPORE_ONION_MAX_KBPS", "-1"},
		{"MOSSSPORE_ONION_MAX_KBPS", "4k"},
		{"MOSSSPORE_RELAY_MAX_KBPS", "-5"},
		{"MOSSSPORE_RELAY_MAX_KBPS", "1.5"},
	}
	for _, tc := range cases {
		t.Run(tc.env+"="+tc.value, func(t *testing.T) {
			t.Setenv(tc.env, tc.value)
			c := DefaultConfig()
			err := c.ApplyEnv()
			if err == nil || !strings.Contains(err.Error(), tc.env) {
				t.Fatalf("want an error naming %s, got %v", tc.env, err)
			}
		})
	}
}

// A budget the env sets meets the same rules as one from the file once
// Validate runs, as resolveConfig does after ApplyEnv.
func TestValidateChecksEnvBudget(t *testing.T) {
	t.Setenv("MOSSSPORE_ONION_MAX_KBPS", "1024")
	c := DefaultConfig()
	c.OnionRelay = fastRelay(4096, validFast())
	if err := c.ApplyEnv(); err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "max_bandwidth_kbps") {
		t.Fatalf("a fast relay budget from the env below one call must be refused, got %v", err)
	}
}
