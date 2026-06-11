package main

import (
	"fmt"
	"log"

	pool_party "github.com/Pantani/pool-party"

	"github.com/Pantani/pool-party/bip44"
)

func main() {
	pool := pool_party.NewPoolWithSecret(bip44.Ethereum, "simple habit juice brush blush derive biology busy clown sister maple recipe", "1234")

	// OR

	pool = pool_party.NewPool(bip44.Ethereum)

	// Generate new mnemonic with 128 bits
	err := pool.GenerateMnemonic(128, "")
	if err != nil {
		log.Fatal(err)
	}

	// Generate new mnemonic with 256 bits
	err = pool.GenerateMnemonic(256, "")
	if err != nil {
		log.Fatal(err)
	}

	// Generate 100 addresses starting at index 50 (indices 50-149)
	start := 50
	length := 100
	result, err := pool.GeneratePublicAddressPool(start, length)
	if err != nil {
		log.Fatal(err)
	}

	for i, addr := range result {
		fmt.Printf("%d %s\n", start+i, addr.Address)
	}
}
