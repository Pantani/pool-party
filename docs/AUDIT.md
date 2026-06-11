# Pool Party Audit

Date: 2026-06-10

## Summary

The project was audited with the local harness flow for crypto correctness, dependency health, public API safety, documentation, and verification gates.

## Fixed

- Updated btcsuite imports to the modern module family:
  - `github.com/btcsuite/btcd/btcec/v2`
  - `github.com/btcsuite/btcd/btcutil`
  - `github.com/btcsuite/btcd/btcutil/hdkeychain`
- Updated `go-ethereum` to `v1.17.3` to avoid the removed legacy `btcec` import path.
- Updated direct support dependencies, including `github.com/Pantani/errors`, `github.com/Pantani/logger`, `golang.org/x/crypto`, and `golang.org/x/text`.
- Migrated HD derivation from legacy `Child` to standard `Derive`.
- Documented the derivation change because old btcsuite `Child` behavior maps to upstream `DeriveNonStandard`.
- Added range validation for negative and hardened-address indexes.
- Stopped mutating `chaincfg.MainNetParams` globally while deriving altcoin addresses.
- Added `GeneratePublicWallets`, `GeneratePublicAddressPool`, `PublicAccount`, and `PublicAddress` for address-only flows.
- Added `Pool.String` and `Pool.GoString` redaction for mnemonic/passphrase.
- Removed derived extended key material from internal error log parameters.
- Added BIP39 NFKD normalization for mnemonic seed derivation.
- Added `bip39.NewSeedLegacy` and upgrade notes for recovering older non-normalized non-ASCII seed derivations.

## Remaining Risks

- `bip32/` still contains an internal historical implementation that uses old Factom-era base58/curve helpers. It is covered by BIP32 vectors, but it should be replaced or deprecated in a focused follow-up.
- `Address.Privkey`, `Account.Key`, `Account.External`, `Account.Masterkey`, and `Account.PrivateKey` remain available for backward compatibility. Prefer public APIs unless private key export is required.
- BIP39 wordlist state is still package-global and mutable. A follow-up should validate custom wordlists, return copies, and add race coverage.
- Secure memory wiping and encrypted storage are out of scope for this package.

## Verification

Commands run after the fixes:

```bash
rtk go test -mod=readonly ./...
rtk go vet ./...
rtk go test -race ./...
```

All passed in the local workspace.
