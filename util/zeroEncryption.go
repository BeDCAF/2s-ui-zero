package util

import (
	"crypto/ecdh"
	"crypto/mlkem"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// ZeroEncryptionFromDecryption derives the client-side encryption string that
// matches the server's decryption string. The two are asymmetric by design:
// decryption holds private keys (X25519 32B, ML-KEM-768 seed 64B), encryption
// holds the matching public keys (X25519 32B, ML-KEM-768 encapsulation key
// 1184B). Sending private keys to the client would be catastrophic -- they are
// only ever used on the server.
//
// Format (both sides share prefix, mode and padding):
//
//	mlkem768x25519plus.{mode}.{seconds|rtt}.{padding}.{keys...}
//
// where:
//
//	mode:    native | xorpub | random  (same on both sides)
//	seconds: Ns[-Ms]s on server, 0rtt | 1rtt on client
//	padding: same on both sides
//	keys:    private on server, public on client
//
// Returns "" if decryption is empty or "none", meaning no encryption layer.
func ZeroEncryptionFromDecryption(decryption string) (string, error) {
	decryption = strings.TrimSpace(decryption)
	if decryption == "" || decryption == "none" {
		return "", nil
	}

	parts := strings.Split(decryption, ".")
	if len(parts) < 4 {
		return "", fmt.Errorf("zero: decryption has too few components")
	}
	if parts[0] != "mlkem768x25519plus" {
		return "", fmt.Errorf("zero: unsupported decryption prefix %q", parts[0])
	}

	mode := parts[1]
	switch mode {
	case "native", "xorpub", "random":
	default:
		return "", fmt.Errorf("zero: unknown decryption mode %q", mode)
	}

	// seconds → rtt: 0s / 0-0s ⇒ 1rtt (no 0-RTT tickets), anything non-zero ⇒ 0rtt.
	secondsToken := strings.TrimSuffix(strings.TrimSpace(parts[2]), "s")
	if secondsToken == "" {
		return "", fmt.Errorf("zero: invalid decryption seconds segment")
	}
	values := strings.SplitN(secondsToken, "-", 2)
	ns, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		return "", fmt.Errorf("zero: parse decryption seconds_from: %w", err)
	}
	var ms int64
	if len(values) == 2 && values[1] != "" {
		ms, err = strconv.ParseInt(values[1], 10, 64)
		if err != nil {
			return "", fmt.Errorf("zero: parse decryption seconds_to: %w", err)
		}
	}
	rtt := "1rtt"
	if ns > 0 || ms > 0 {
		rtt = "0rtt"
	}

	// Walk the rest: padding segments first, then key segments. Mirrors
	// parseServerDecryption's walk in the fork's protocol/zero/inbound.go so
	// the two never disagree about where padding ends and keys begin.
	var paddingParts []string
	var publicKeys []string
	paddingPhase := true
	for _, segment := range parts[3:] {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			return "", fmt.Errorf("zero: empty segment in decryption")
		}
		raw, err := base64.RawURLEncoding.DecodeString(segment)
		if err != nil {
			if paddingPhase {
				paddingParts = append(paddingParts, segment)
				continue
			}
			return "", fmt.Errorf("zero: invalid key segment %q", segment)
		}
		var pubBytes []byte
		switch len(raw) {
		case 32:
			priv, err := ecdh.X25519().NewPrivateKey(raw)
			if err != nil {
				return "", fmt.Errorf("zero: parse x25519 private: %w", err)
			}
			pubBytes = priv.PublicKey().Bytes()
		case 64:
			dk, err := mlkem.NewDecapsulationKey768(raw)
			if err != nil {
				return "", fmt.Errorf("zero: parse mlkem768 private: %w", err)
			}
			pubBytes = dk.EncapsulationKey().Bytes()
		default:
			return "", fmt.Errorf("zero: decryption key has unsupported length %d", len(raw))
		}
		paddingPhase = false
		publicKeys = append(publicKeys, base64.RawURLEncoding.EncodeToString(pubBytes))
	}
	if len(publicKeys) == 0 {
		return "", fmt.Errorf("zero: decryption has no keys")
	}

	out := []string{"mlkem768x25519plus", mode, rtt}
	out = append(out, paddingParts...)
	out = append(out, publicKeys...)
	return strings.Join(out, "."), nil
}
