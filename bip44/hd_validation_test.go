package bip44

import (
	"testing"

	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

func TestGeneratePrivateWalletsRejectsInvalidRanges(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start int
		qty   int
	}{
		{name: "negative start", start: -1, qty: 1},
		{name: "negative quantity", start: 0, qty: -1},
		{name: "hardened address index", start: int(hdkeychain.HardenedKeyStart), qty: 1},
		{name: "range crosses hardened address index", start: int(hdkeychain.HardenedKeyStart) - 1, qty: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			account, err := GeneratePrivateWallets(Ethereum, mnemonic, "", tc.start, tc.qty)
			if err == nil {
				t.Fatal("expected invalid range error")
			}
			if account != nil {
				t.Fatalf("expected no account, got %#v", account)
			}
		})
	}
}

func TestGeneratePrivateWalletsAllowsEmptyRange(t *testing.T) {
	account, err := GeneratePrivateWallets(Ethereum, mnemonic, "", 0, 0)
	if err != nil {
		t.Fatalf("GeneratePrivateWallets returned error: %v", err)
	}
	if account == nil {
		t.Fatal("expected account")
	}
	if len(account.Addresses) != 0 {
		t.Fatalf("expected no addresses, got %d", len(account.Addresses))
	}
}

func TestGeneratePrivateWalletsDoesNotMutateMainNetParams(t *testing.T) {
	original := chaincfg.MainNetParams
	defer func() {
		chaincfg.MainNetParams = original
	}()

	_, err := GeneratePrivateWallets(Litecoin, mnemonic, "", 0, 1)
	if err != nil {
		t.Fatalf("GeneratePrivateWallets returned error: %v", err)
	}

	if chaincfg.MainNetParams.PubKeyHashAddrID != original.PubKeyHashAddrID {
		t.Fatalf("PubKeyHashAddrID mutated: got %d, want %d", chaincfg.MainNetParams.PubKeyHashAddrID, original.PubKeyHashAddrID)
	}
	if chaincfg.MainNetParams.PrivateKeyID != original.PrivateKeyID {
		t.Fatalf("PrivateKeyID mutated: got %d, want %d", chaincfg.MainNetParams.PrivateKeyID, original.PrivateKeyID)
	}
}
