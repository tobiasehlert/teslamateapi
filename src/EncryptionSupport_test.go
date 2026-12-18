package main

import (
	"encoding/base64"
	"testing"
)

func TestDecryptAccessToken(t *testing.T) {
	// Fixture uses AES-256-GCM with the TeslaMate header and AES256GCM AAD.
	const fixture = "AQR0YWcxMDEyMzQ1Njc4OWFiH8niN4rvgVMCs/SU6es6KJo6cjPmxbUroR8d/mRTfxI1gfZR"
	data, err := base64.StdEncoding.DecodeString(fixture)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("valid token", func(t *testing.T) {
		got := decryptAccessToken(string(data), "test-encryption-key")
		if got != "fixture-access-token" {
			t.Errorf("decrypted token = %q, want %q", got, "fixture-access-token")
		}
	})

	tampered := append([]byte(nil), data...)
	tampered[len(tampered)-1] ^= 1
	for _, tt := range []struct {
		name string
		data []byte
		key  string
	}{
		{"wrong key", data, "wrong-key"},
		{"tampered ciphertext", tampered, "test-encryption-key"},
		{"truncated payload", data[:10], "test-encryption-key"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected decryption to reject invalid input")
				}
			}()
			decryptAccessToken(string(tt.data), tt.key)
		})
	}
}

func TestGetCarRegionAPI(t *testing.T) {
	token := func(payload string) string {
		return "header." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".signature"
	}
	tests := []struct {
		name  string
		token string
		want  CarRegionAPI
	}{
		{"china issuer", token(`{"iss":"https://auth.tesla.cn/oauth2/v3"}`), ChinaAPI},
		{"global issuer", token(`{"iss":"https://auth.tesla.com/oauth2/v3"}`), GlobalAPI},
		{"cn in path only", token(`{"iss":"https://auth.tesla.com/china.cn"}`), GlobalAPI},
		{"invalid URL", token(`{"iss":"https://%zz"}`), GlobalAPI},
		{"invalid JSON", token(`{"iss":`), GlobalAPI},
		{"invalid base64", "header.!.signature", GlobalAPI},
		{"invalid token format", "not-a-token", GlobalAPI},
		// The extra claim makes the base64url payload contain '_', which
		// standard-base64 decoding rejects.
		{"china issuer, base64url payload", token(`{"iss":"https://auth.tesla.cn/oauth2/v3","x":"???"}`), ChinaAPI},
		{"missing iss", token(`{"sub":"1"}`), GlobalAPI},
		{"iss not a string", token(`{"iss":123}`), GlobalAPI},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getCarRegionAPI(tt.token); got != tt.want {
				t.Errorf("getCarRegionAPI() = %q, want %q", got, tt.want)
			}
		})
	}
}
