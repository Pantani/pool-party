package pool_party

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Pantani/pool-party/bip44"
)

const testMnemonic = "rent slogan lemon nerve soup annual depend shift olympic similar bounce wait often fury slush fish crazy bring police level economy crush can energy"

func TestPoolGeneratePrivateAddressPoolRequiresMnemonic(t *testing.T) {
	pool := NewPool(bip44.Ethereum)

	addresses, err := pool.GeneratePrivateAddressPool(0, 1)

	if err == nil {
		t.Fatal("expected an error for an empty mnemonic")
	}
	if addresses != nil {
		t.Fatalf("expected no addresses, got %d", len(addresses))
	}
}

func TestPoolGeneratePrivateAddressPoolReturnsDeterministicAddress(t *testing.T) {
	pool := NewPoolWithSecret(bip44.Ethereum, testMnemonic, "")

	addresses, err := pool.GeneratePrivateAddressPool(0, 1)
	if err != nil {
		t.Fatalf("GeneratePrivateAddressPool returned error: %v", err)
	}
	if len(addresses) != 1 {
		t.Fatalf("expected 1 address, got %d", len(addresses))
	}
	if addresses[0].Address != "0xd2D51E93d40bbeE9CE4a190Acc659325C5dAc3c5" {
		t.Fatalf("unexpected address: %s", addresses[0].Address)
	}
	if addresses[0].Index != 0 {
		t.Fatalf("expected index 0, got %d", addresses[0].Index)
	}
}

func TestPoolGeneratePrivateAddressPoolRejectsNegativeRanges(t *testing.T) {
	pool := NewPoolWithSecret(bip44.Ethereum, testMnemonic, "")

	for _, tc := range []struct {
		name   string
		start  int
		length int
	}{
		{name: "negative start", start: -1, length: 1},
		{name: "negative length", start: 0, length: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			addresses, err := pool.GeneratePrivateAddressPool(tc.start, tc.length)
			if err == nil {
				t.Fatal("expected invalid range error")
			}
			if addresses != nil {
				t.Fatalf("expected no addresses, got %d", len(addresses))
			}
		})
	}
}

func TestPoolStringRedactsSecrets(t *testing.T) {
	pool := NewPoolWithSecret(bip44.Ethereum, testMnemonic, "test-passphrase")

	if fmt.Sprint((*Pool)(nil)) != "Pool<nil>" {
		t.Fatalf("nil pool rendered unexpectedly: %s", fmt.Sprint((*Pool)(nil)))
	}

	for _, rendered := range []string{
		fmt.Sprint(pool),
		fmt.Sprintf("%+v", pool),
		fmt.Sprintf("%#v", pool),
	} {
		if strings.Contains(rendered, testMnemonic) {
			t.Fatalf("rendered pool leaked mnemonic: %s", rendered)
		}
		if strings.Contains(rendered, "test-passphrase") {
			t.Fatalf("rendered pool leaked passphrase: %s", rendered)
		}
		if !strings.Contains(rendered, "mnemonic:<redacted>") {
			t.Fatalf("rendered pool did not indicate redacted mnemonic: %s", rendered)
		}
	}
}

func TestPoolGeneratePublicAddressPoolOmitsPrivateKeys(t *testing.T) {
	pool := NewPoolWithSecret(bip44.Ethereum, testMnemonic, "")

	addresses, err := pool.GeneratePublicAddressPool(0, 1)
	if err != nil {
		t.Fatalf("GeneratePublicAddressPool returned error: %v", err)
	}
	if len(addresses) != 1 {
		t.Fatalf("expected 1 address, got %d", len(addresses))
	}
	if addresses[0].Address != "0xd2D51E93d40bbeE9CE4a190Acc659325C5dAc3c5" {
		t.Fatalf("unexpected address: %s", addresses[0].Address)
	}
	if strings.Contains(fmt.Sprintf("%+v", addresses[0]), "Privkey") {
		t.Fatalf("public address exposes private key field: %+v", addresses[0])
	}
}
