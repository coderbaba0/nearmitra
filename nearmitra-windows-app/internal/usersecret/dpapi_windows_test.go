package usersecret

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// These test-only native calls freeze the original current-user DPAPI flags.
// No real saved credentials or OS certificate/key installation is involved.
func directDPAPI(data []byte, decrypt bool) ([]byte, error) {
	input := windows.DataBlob{Size: uint32(len(data))}
	if len(data) > 0 {
		input.Data = &data[0]
	}
	var output windows.DataBlob
	var err error
	if decrypt {
		err = windows.CryptUnprotectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output)
	} else {
		err = windows.CryptProtectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	native := unsafe.Slice(output.Data, int(output.Size))
	if decrypt {
		defer clear(native)
	}
	return append([]byte(nil), native...), nil
}

func TestCurrentUserDPAPIInteroperatesWithLegacyNativeBytes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plain []byte
	}{
		{"zero byte", []byte{0}},
		{"binary", []byte{0, 1, 255, 128, 3}},
		{"JSON", []byte(`{"fixture":"temporary only","value":0}`)},
		{"64KiB payload", bytes.Repeat([]byte{1, 2, 3, 0}, 16384)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]byte(nil), tc.plain...)
			ciphertext, err := Protect(tc.plain)
			if err != nil {
				t.Fatal(err)
			}
			plain, err := directDPAPI(ciphertext, true)
			if err != nil || !bytes.Equal(plain, tc.plain) || !bytes.Equal(tc.plain, before) {
				t.Fatal("protected bytes or input ownership differ from native DPAPI", err)
			}
			legacy, err := directDPAPI(tc.plain, false)
			if err != nil {
				t.Fatal(err)
			}
			legacyBefore := append([]byte(nil), legacy...)
			plain, err = Unprotect(legacy)
			if err != nil || !bytes.Equal(plain, tc.plain) || !bytes.Equal(legacy, legacyBefore) {
				t.Fatal("native ciphertext did not decrypt without changing caller storage", err)
			}
		})
	}
}

func TestCurrentUserDPAPIEmptyBufferPreservesNativeFailure(t *testing.T) {
	// The native call with a nil DATA_BLOB pointer/zero length rejects this
	// input on Windows. JSON marshaling in the existing wrapper is never empty.
	_, nativeErr := directDPAPI(nil, false)
	ciphertext, err := Protect(nil)
	if nativeErr == nil || !errors.Is(err, nativeErr) || ciphertext != nil {
		t.Fatal("empty-buffer native error/nil-output behavior changed", err)
	}
}

func TestCurrentUserDPAPIBuffersRemainOwnedAfterNativeRelease(t *testing.T) {
	input := []byte("temporary fixture secret")
	want := append([]byte(nil), input...)
	ciphertext, err := Protect(input)
	if err != nil {
		t.Fatal(err)
	}
	clear(input)
	first, err := Unprotect(ciphertext)
	if err != nil || !bytes.Equal(first, want) {
		t.Fatal("ciphertext retained the caller plaintext buffer", err)
	}
	clear(first)
	second, err := Unprotect(ciphertext)
	if err != nil || !bytes.Equal(second, want) {
		t.Fatal("returned plaintext buffers alias each other", err)
	}
	clear(ciphertext)
	for i := 0; i < 4; i++ {
		other, err := Protect([]byte("another temporary fixture"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Unprotect(other); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(second, want) {
		t.Fatal("returned Go plaintext changed after native buffer reuse or input mutation")
	}
}

func TestCurrentUserDPAPIRejectsInvalidCiphertextWithoutPlaintext(t *testing.T) {
	valid, err := Protect([]byte("temporary fixture secret"))
	if err != nil {
		t.Fatal(err)
	}
	corrupt := append([]byte(nil), valid...)
	corrupt[len(corrupt)/2] ^= 1
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"nil", nil}, {"empty", []byte{}}, {"unrelated bytes", []byte("invalid fixture")},
		{"truncated", valid[:len(valid)/2]}, {"modified", corrupt},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]byte(nil), tc.data...)
			plain, err := Unprotect(tc.data)
			if err == nil || plain != nil || !bytes.Equal(tc.data, before) {
				t.Fatal("invalid ciphertext returned plaintext or rewrote caller bytes", err)
			}
		})
	}
}

func TestCurrentUserDPAPIKeepsOnlyUserScopeAndNoUIFlags(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "dpapi_windows.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	calls := map[string]int{}
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		function, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (function.Sel.Name != "CryptProtectData" && function.Sel.Name != "CryptUnprotectData") {
			return true
		}
		calls[function.Sel.Name]++
		if len(call.Args) != 7 {
			t.Error("native DPAPI argument contract changed")
			return true
		}
		flags, ok := call.Args[5].(*ast.SelectorExpr)
		if !ok || flags.Sel.Name != "CRYPTPROTECT_UI_FORBIDDEN" {
			t.Error("DPAPI flags added machine scope, UI or unreviewed options")
		}
		return true
	})
	if calls["CryptProtectData"] != 1 || calls["CryptUnprotectData"] != 1 {
		t.Fatal("expected one shared native primitive per direction", calls)
	}
}
