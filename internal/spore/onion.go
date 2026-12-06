package spore

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/redstone-md/moss"
)

const (
	// defaultFastPassKBPS is the pass Moss gives a tokened route when
	// pass_kbps is zero (Moss docs/API.md, Fast relays).
	defaultFastPassKBPS = 1024
	// passesPerCall: a call holds one pass per direction at each relay.
	passesPerCall = 2
	// fastCertificateSize is a fast relay certificate: expires (8 bytes) ||
	// the authority's Ed25519 signature (64 bytes).
	fastCertificateSize = 8 + 64
)

// validateOnionRelay refuses an enabled onion_relay block that would start
// but not work: a negative budget, or a fast relay that clients would treat
// as plain or that could not carry a single call at full rate. A disabled
// block never reaches Moss, so it is not checked.
func validateOnionRelay(relay moss.OnionRelayConfig) error {
	if !relay.Enabled {
		return nil
	}
	if relay.MaxBandwidthKBPS < 0 {
		return fmt.Errorf("max_bandwidth_kbps must not be negative, got %d", relay.MaxBandwidthKBPS)
	}
	if relay.Fast == nil {
		return nil
	}
	if err := validateFastRelay(*relay.Fast); err != nil {
		return fmt.Errorf("fast: %w", err)
	}
	pass := relay.Fast.PassKBPS
	if pass == 0 {
		pass = defaultFastPassKBPS
	}
	// Divided rather than multiplied, so a huge pass cannot overflow into a fit.
	if relay.MaxBandwidthKBPS/passesPerCall < pass {
		return fmt.Errorf("max_bandwidth_kbps %d cannot carry one call on a fast relay: it needs two passes of %d per call",
			relay.MaxBandwidthKBPS, pass)
	}
	return nil
}

// validateFastRelay checks that the fast block names its issuer and carries
// a certificate of the right size; Moss verifies the key and signature.
func validateFastRelay(fast moss.FastRelayConfig) error {
	if fast.PassKBPS < 0 {
		return fmt.Errorf("pass_kbps must not be negative, got %d", fast.PassKBPS)
	}
	if _, err := decodeRequired(fast.IssuerKey); err != nil {
		return fmt.Errorf("issuer_key %w", err)
	}
	if fast.IssuerName == "" {
		return errors.New("issuer_name is required")
	}
	cert, err := decodeRequired(fast.Certificate)
	if err != nil {
		return fmt.Errorf("certificate %w", err)
	}
	if len(cert) != fastCertificateSize {
		return fmt.Errorf("certificate is %d bytes, want %d", len(cert), fastCertificateSize)
	}
	return nil
}

// decodeRequired decodes a required standard base64 value.
func decodeRequired(encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, errors.New("is required")
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("is not base64")
	}
	return raw, nil
}
