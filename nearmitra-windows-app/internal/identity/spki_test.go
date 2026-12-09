package identity

import (
	"bytes"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestFingerprintSPKIKnownBytes(t *testing.T) {
	for _, test := range []struct {
		name string
		data []byte
		want string
	}{
		{"nil", nil, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"empty", []byte{}, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"abc", []byte("abc"), "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		{"zero_byte", []byte{0}, "6e340b9cffb37a989ca544e6bb780a2c78901d3fb33738768511a30617afa01d"},
		{"incrementing_bytes", []byte{0, 1, 2, 3}, "054edec1d0211f624fed0cbca9d4f9400b0e491c43742af2c5b0abebf0c990d8"},
		{"binary_high_bytes", []byte{0, 255, 128, 65}, "3507b01e644277ad3cd10dadd6e33cb801151e62e3cb899a67409ef701d6079c"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for repeat := 0; repeat < 3; repeat++ {
				got := FingerprintSPKI(test.data)
				if got != test.want || !ValidSPKIPin(got) {
					t.Fatal("fingerprint bytes, lowercase encoding or legacy format changed", got)
				}
			}
		})
	}
	// Empty/arbitrary input deliberately hashes: this primitive does not certify
	// that its input is a parsed SPKI or that anyone possesses a corresponding key.
}

func TestFingerprintSPKIDoesNotMutateOrRetainInput(t *testing.T) {
	input := []byte{0, 1, 2, 3}
	before := append([]byte(nil), input...)
	first := FingerprintSPKI(input)
	if !bytes.Equal(input, before) {
		t.Fatal("fingerprinting rewrote caller bytes")
	}
	input[1] = 255
	second := FingerprintSPKI(input)
	if first != "054edec1d0211f624fed0cbca9d4f9400b0e491c43742af2c5b0abebf0c990d8" || second == first {
		t.Fatal("returned fingerprint changed with caller storage or cached a prior result")
	}
	copy(input, before)
	if got := FingerprintSPKI(input); got != first || !bytes.Equal(input, before) {
		t.Fatal("prior call retained mutable input or changed repeat-call behavior")
	}
}

func TestValidSPKIPinPreservesStrictLegacyFormat(t *testing.T) {
	const known = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	for _, test := range []struct {
		name, pin string
		want      bool
	}{
		{"known_lowercase", known, true},
		{"all_zero_bytes", strings.Repeat("0", 64), true},
		{"all_ff_bytes", strings.Repeat("f", 64), true},
		{"empty", "", false},
		{"31_bytes", strings.Repeat("ab", 31), false},
		{"33_bytes", strings.Repeat("ab", 33), false},
		{"odd_short_length", known[:63], false},
		{"odd_long_length", known + "a", false},
		{"uppercase", strings.ToUpper(known), false},
		{"mixed_case", "B" + known[1:], false},
		{"invalid_hex", strings.Repeat("g", 64), false},
		{"hex_prefix", "0x" + known, false},
		{"leading_space", " " + known, false},
		{"trailing_space", known + " ", false},
		{"trailing_newline", known + "\n", false},
		{"embedded_space", known[:32] + " " + known[33:], false},
		{"embedded_nul", known[:32] + "\x00" + known[33:], false},
		{"colon_delimited", "ba:" + known[2:], false},
		{"non_ASCII", "é" + known[2:], false},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := test.pin
			for repeat := 0; repeat < 3; repeat++ {
				if got := ValidSPKIPin(test.pin); got != test.want || test.pin != before {
					t.Fatalf("pin syntax was normalized, cached or changed: got=%v want=%v", got, test.want)
				}
			}
		})
	}
	// A later valid value does not register an identity or change earlier input.
	if ValidSPKIPin(strings.ToUpper(known)) || !ValidSPKIPin(known) || ValidSPKIPin("") {
		t.Fatal("format validation acquired state across calls")
	}
}

func TestSPKIHelpersHaveOnlyApprovedStandardLibraryImports(t *testing.T) {
	packages, err := parser.ParseDir(token.NewFileSet(), ".", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"crypto/sha256": true, "encoding/hex": true, "strings": true}
	production := 0
	for _, pkg := range packages {
		for name, file := range pkg.Files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			production++
			for _, imported := range file.Imports {
				path, err := strconv.Unquote(imported.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if !allowed[path] {
					t.Errorf("identifier primitive imports an unapproved dependency %q", path)
				}
			}
		}
	}
	if production == 0 {
		t.Fatal("no production identifier primitive was checked")
	}
}
