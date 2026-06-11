# Modernization Plan

## Goal

Keep Pool Party useful as a current Go library for deterministic BIP39/BIP44 address generation while making safe usage the default path.

## Completed In This Pass

1. Modernize direct dependencies and migrate broken btcsuite APIs.
2. Preserve deterministic coverage with updated standard-derivation fixtures.
3. Add validation for invalid address ranges.
4. Add public address-only APIs.
5. Redact `Pool` formatting and remove secret-bearing log params.
6. Normalize BIP39 seed inputs with UTF-8 NFKD.
7. Improve README and examples.
8. Add a project harness under `.claude/`.
9. Add `bip39.NewSeedLegacy` and migration notes for older non-normalized seed derivations.
10. Replaced the legacy internal `bip32` implementation with a compatibility wrapper around `hdkeychain`.
11. Moved private-key exporting APIs behind explicit names: `GeneratePrivateAddressPool` and `bip44.GeneratePrivateWallets`.
12. Added race-safe BIP39 wordlist access with defensive copies for `SetWordList` and `GetWordList`.
13. Added JSON-focused tests for public and private BIP44 response shapes.
14. Confirmed the existing GitHub Actions CI runs `go test -mod=readonly ./...`, `go vet ./...`, and `go test -race ./...`.
15. Made `bip39.SetWordList` reject malformed custom wordlists.
16. Removed old Factom-era BIP32 helper dependencies.

## Next Work

1. In a future major version, consider removing the `bip32` compatibility package entirely and directing callers to `hdkeychain`.

## Private API Direction

Private-key exporting APIs now use explicit names. The default public path remains address-only and avoids returning private keys, WIF strings, extended keys, master keys, seeds, mnemonics, or passphrases.

## Release Notes To Include

- Breaking behavior: Ethereum and other BIP44 address fixtures may differ from old releases because modern btcsuite `Derive` follows standard BIP32 behavior; legacy `Child` behavior is now upstream `DeriveNonStandard`.
- Breaking behavior: `bip39.NewSeed` now applies Unicode NFKD normalization to mnemonic and password inputs; use `bip39.NewSeedLegacy` only to recover historical non-normalized non-ASCII wallets.
- Breaking behavior: private-key exporting APIs now require explicit private names.
- Breaking behavior: `bip39.SetWordList` now rejects malformed custom wordlists.
- Security improvement: safe public address generation no longer returns private-key fields.
- Security improvement: BIP39 wordlist state now uses defensive copies and race-safe package-global access.
- Compatibility: private-key exporting APIs still exist under explicit names, but should be treated as sensitive.
- Compatibility: the `bip32` package remains available as a wrapper around `github.com/btcsuite/btcd/btcutil/hdkeychain`.
