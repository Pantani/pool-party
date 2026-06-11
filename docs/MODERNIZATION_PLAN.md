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

## Next Work

1. Replace or deprecate the legacy internal `bip32` package.
2. Add race-safe BIP39 wordlist handling.
3. Add JSON-focused tests for public/private response shapes.
4. Add CI that runs:
   - `go test -mod=readonly ./...`
   - `go vet ./...`
   - optional `go test -race ./...`
5. Decide whether the private-key exporting API should be moved behind explicit naming in a future major version.

## Release Notes To Include

- Breaking behavior: Ethereum and other BIP44 address fixtures may differ from old releases because modern btcsuite `Derive` follows standard BIP32 behavior; legacy `Child` behavior is now upstream `DeriveNonStandard`.
- Breaking behavior: `bip39.NewSeed` now applies Unicode NFKD normalization to mnemonic and password inputs; use `bip39.NewSeedLegacy` only to recover historical non-normalized non-ASCII wallets.
- Security improvement: safe public address generation no longer returns private-key fields.
- Compatibility: private-key exporting APIs still exist, but should be treated as sensitive.
