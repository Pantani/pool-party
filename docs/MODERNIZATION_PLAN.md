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
10. Deprecated the legacy internal `bip32` package and documented `hdkeychain` as the replacement.
11. Decided that private-key exporting APIs remain compatible in the current v0/v1 surface, with explicit private names planned for a future major version.
12. Added race-safe BIP39 wordlist access with defensive copies for `SetWordList` and `GetWordList`.
13. Added JSON-focused tests for public and private BIP44 response shapes.
14. Confirmed the existing GitHub Actions CI runs `go test -mod=readonly ./...`, `go vet ./...`, and `go test -race ./...`.

## Next Work

1. In a future major version, remove the deprecated `bip32` package or replace its public surface with a compatibility wrapper around `hdkeychain`.
2. In a future major version, move private-key exporting APIs behind explicit names.
3. Decide whether `bip39.SetWordList` should reject malformed custom wordlists, which would be a behavior change for callers that currently pass arbitrary slices.

## Future Major API Direction

The current v0/v1-compatible API keeps `GenerateAddressPool` and `bip44.GenerateWallets` unchanged because callers may depend on the existing private-key exporting response shapes.

In a future major version, private-key exporting APIs should move behind explicit names such as `GeneratePrivateWallets` and `GeneratePrivateAddressPool`. The default public path should remain address-only and avoid returning private keys, WIF strings, extended keys, master keys, seeds, mnemonics, or passphrases.

## Release Notes To Include

- Breaking behavior: Ethereum and other BIP44 address fixtures may differ from old releases because modern btcsuite `Derive` follows standard BIP32 behavior; legacy `Child` behavior is now upstream `DeriveNonStandard`.
- Breaking behavior: `bip39.NewSeed` now applies Unicode NFKD normalization to mnemonic and password inputs; use `bip39.NewSeedLegacy` only to recover historical non-normalized non-ASCII wallets.
- Security improvement: safe public address generation no longer returns private-key fields.
- Security improvement: BIP39 wordlist state now uses defensive copies and race-safe package-global access.
- Compatibility: private-key exporting APIs still exist, but should be treated as sensitive.
- Deprecation: the legacy internal `bip32` package is deprecated in favor of `github.com/btcsuite/btcd/btcutil/hdkeychain`.
