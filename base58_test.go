package main

import (
	"bytes"
	"testing"
)

// TestBase58RoundTripLeadingZeros reproduces the reported bug: a hash starting
// with 0x00 bytes loses those leading zero bytes after an encode/decode cycle.
func TestBase58RoundTripLeadingZeros(t *testing.T) {
	// Hash from the report: 00010966776006953D5567439E5E39F86A0D273BEED61967F6
	input, err := hexDecode("00010966776006953D5567439E5E39F86A0D273BEED61967F6")
	if err != nil {
		t.Fatalf("decode hex: %v", err)
	}

	encoded := Base58Encode(input)
	decoded := Base58Decode(encoded)

	if !bytes.Equal(decoded, input) {
		t.Fatalf("round trip mismatch\n input:  %x\n decoded: %x", input, decoded)
	}
}

// TestBase58AddressRoundTrip covers the real wallet-address payload: a 0x00
// version byte followed by a 20-byte pubkey hash and 4-byte checksum.
func TestBase58AddressRoundTrip(t *testing.T) {
	input, err := hexDecode("00f54a5851e9372b87810a8e60cdd2e7cfd80b6e31c7f18fe8")
	if err != nil {
		t.Fatalf("decode hex: %v", err)
	}

	encoded := Base58Encode(input)
	decoded := Base58Decode(encoded)

	if !bytes.Equal(decoded, input) {
		t.Fatalf("address round trip mismatch\n input:  %x\n decoded: %x", input, decoded)
	}
}

func hexDecode(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		s = "0" + s
	}
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		hi, ok1 := hexVal(s[2*i])
		lo, ok2 := hexVal(s[2*i+1])
		if !ok1 || !ok2 {
			return nil, bytes.ErrTooLarge // non-nil sentinel error
		}
		out[i] = hi<<4 | lo
	}
	return out, nil
}

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
