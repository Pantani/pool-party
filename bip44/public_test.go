package bip44

import (
	"fmt"
	"strings"
	"testing"
)

func TestGeneratePublicWalletsOmitsPrivateKeys(t *testing.T) {
	account, err := GeneratePublicWallets(Ethereum, mnemonic, "", 0, 1)
	if err != nil {
		t.Fatalf("GeneratePublicWallets returned error: %v", err)
	}
	if account.Coin != "Ethereum" {
		t.Fatalf("Coin = %s, want Ethereum", account.Coin)
	}
	if account.CoinType != 60 {
		t.Fatalf("CoinType = %d, want 60", account.CoinType)
	}
	if len(account.Addresses) != 1 {
		t.Fatalf("expected 1 address, got %d", len(account.Addresses))
	}
	if account.Addresses[0].Address != "0xd2D51E93d40bbeE9CE4a190Acc659325C5dAc3c5" {
		t.Fatalf("unexpected address: %s", account.Addresses[0].Address)
	}

	rendered := fmt.Sprintf("%+v", account)
	for _, secretMarker := range []string{"Privkey:", "PrivateKey:", "Masterkey:", "External:"} {
		if strings.Contains(rendered, secretMarker) {
			t.Fatalf("public account exposes %s in %+v", secretMarker, account)
		}
	}
}

func TestAddressesPublicCopiesPublicFields(t *testing.T) {
	addresses := Addresses{
		{
			Address: "addr",
			Pubkey:  "pub",
			Privkey: "secret",
			Index:   7,
		},
	}

	public := addresses.Public()
	if len(public) != 1 {
		t.Fatalf("expected 1 public address, got %d", len(public))
	}
	if public[0].Address != "addr" || public[0].Pubkey != "pub" || public[0].Index != 7 {
		t.Fatalf("unexpected public address: %+v", public[0])
	}
	if strings.Contains(fmt.Sprintf("%+v", public[0]), "secret") {
		t.Fatalf("public address leaked private key: %+v", public[0])
	}
}
