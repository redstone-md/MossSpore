package spore

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"os"
)

// Moss's identity file: a version byte, the Ed25519 private key (seed ||
// public key), then the Noise X25519 private and public keys. Moss keeps
// the decoder internal; TestRelayIDIsTheNodeIDMossAdvertises pins this
// layout to the bundled Moss.
const (
	identityVersion  = 1
	noiseKeySize     = 32
	noiseKeyOffset   = 1 + ed25519.PrivateKeySize
	identityFileSize = noiseKeyOffset + 2*noiseKeySize
)

// RelayID returns the node id of the identity file at path: its Ed25519
// public key in lowercase hex, the id Moss advertises and a fast relay
// certificate covers. Unlike starting a node, which replaces a missing or
// damaged identity with a new one, it only reads the file, and refuses one
// Moss would replace.
func RelayID(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(raw) != identityFileSize || raw[0] != identityVersion {
		return "", fmt.Errorf("%s is not a version %d Moss identity file", path, identityVersion)
	}
	private := ed25519.PrivateKey(raw[1:noiseKeyOffset])
	public := ed25519.NewKeyFromSeed(private.Seed())[ed25519.SeedSize:]
	if !bytes.Equal(public, private[ed25519.SeedSize:]) {
		return "", fmt.Errorf("%s is damaged: its Ed25519 public key does not match its seed", path)
	}
	noise, err := ecdh.X25519().NewPrivateKey(raw[noiseKeyOffset : noiseKeyOffset+noiseKeySize])
	if err != nil || !bytes.Equal(noise.PublicKey().Bytes(), raw[noiseKeyOffset+noiseKeySize:]) {
		return "", fmt.Errorf("%s is damaged: its Noise public key does not match its private key", path)
	}
	return hex.EncodeToString(public), nil
}
