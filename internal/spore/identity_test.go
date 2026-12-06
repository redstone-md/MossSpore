package spore

import (
	"bytes"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/redstone-md/moss"
)

// TestRelayIDIsTheNodeIDMossAdvertises pins RelayID to the bundled Moss: a
// node built on the identity file must report the same id.
func TestRelayIDIsTheNodeIDMossAdvertises(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identity.key")
	node, err := moss.NewNode("", nil, moss.Config{IdentityPath: path})
	if err != nil {
		t.Fatal(err)
	}
	want := node.PublicKey()

	got, err := RelayID(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != hex.EncodeToString(want[:]) {
		t.Fatalf("relay id %s, Moss node id %x", got, want)
	}
}

func TestRelayIDNeverCreatesAnIdentity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identity.key")
	if _, err := RelayID(path); err == nil {
		t.Fatal("a missing identity file must be an error")
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("RelayID must not create an identity file, stat: %v", err)
	}
}

// A damaged identity is one Moss would replace on start, so the id it
// holds is not the id the spore would run with.
func TestRelayIDRefusesADamagedIdentity(t *testing.T) {
	damage := map[string]func([]byte) []byte{
		"Ed25519 public half": func(raw []byte) []byte { raw[1+32] ^= 0xff; return raw },
		"Noise public key":    func(raw []byte) []byte { raw[len(raw)-1] ^= 0xff; return raw },
		"truncated":           func(raw []byte) []byte { return raw[:len(raw)-1] },
		"unknown version":     func(raw []byte) []byte { raw[0] = 2; return raw },
	}
	for name, damaged := range damage {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "identity.key")
			if _, err := moss.NewNode("", nil, moss.Config{IdentityPath: path}); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			raw = damaged(raw)
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				t.Fatal(err)
			}

			if _, err := RelayID(path); err == nil {
				t.Fatal("a damaged identity must be refused")
			}
			if after, _ := os.ReadFile(path); !bytes.Equal(after, raw) {
				t.Fatal("RelayID must not rewrite a damaged identity file")
			}
		})
	}
}
