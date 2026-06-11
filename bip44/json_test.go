package bip44

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestGeneratePublicWalletsJSONOmitsSensitiveFields(t *testing.T) {
	account, err := GeneratePublicWallets(Ethereum, mnemonic, "", 0, 1)
	if err != nil {
		t.Fatalf("GeneratePublicWallets returned error: %v", err)
	}

	raw, err := json.Marshal(account)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}

	for _, key := range []string{"Privkey", "PrivateKey", "Masterkey", "External", "Key"} {
		if bytes.Contains(raw, []byte(`"`+key+`"`)) {
			t.Fatalf("public wallet JSON contains sensitive key %q: %s", key, raw)
		}
	}
}

func TestGeneratePrivateWalletsJSONKeepsPrivateCompatibilityFields(t *testing.T) {
	account, err := GeneratePrivateWallets(Ethereum, mnemonic, "", 0, 1)
	if err != nil {
		t.Fatalf("GeneratePrivateWallets returned error: %v", err)
	}

	raw, err := json.Marshal(account)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}

	var payload struct {
		Addresses  []Address
		PrivateKey string
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}
	if payload.PrivateKey == "" {
		t.Fatalf("private wallet JSON is missing PrivateKey: %s", raw)
	}
	if len(payload.Addresses) != 1 {
		t.Fatalf("private wallet JSON has %d addresses, want 1: %s", len(payload.Addresses), raw)
	}
	if payload.Addresses[0].Privkey == "" {
		t.Fatalf("private wallet JSON is missing Addresses[0].Privkey: %s", raw)
	}
}
