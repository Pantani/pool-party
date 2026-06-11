// Package bip32 provides Pool Party's BIP32 compatibility surface.
//
// New BIP32 code should use github.com/btcsuite/btcd/btcutil/hdkeychain
// directly. This package is retained for callers that still import Pool Party's
// historical bip32 package, but its derivation and extended-key serialization
// are backed by hdkeychain.
package bip32
