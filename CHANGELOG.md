# Changelog

## Unreleased

### Breaking Changes

- BIP44 derivation now uses standard btcsuite `hdkeychain.ExtendedKey.Derive`. Older Pool Party releases used the historical `Child` behavior, which upstream now exposes as `DeriveNonStandard`. Existing address vectors may differ for the same mnemonic and path.
- `bip39.NewSeed` now applies Unicode NFKD normalization to both mnemonic and password before PBKDF2, as required by BIP39. ASCII-only inputs are unchanged. Non-ASCII mnemonic or passphrase inputs can derive different seeds than older Pool Party releases.
- Private-key exporting APIs now use explicit names. Use `GeneratePrivateAddressPool` instead of `GenerateAddressPool`, and `bip44.GeneratePrivateWallets` instead of `bip44.GenerateWallets`.
- `bip39.SetWordList` now returns an error and rejects malformed custom word lists that are not exactly 2048 unique non-empty words.
- `bip32.NewMasterKey` now follows `hdkeychain.NewMaster` seed-length validation and rejects seeds outside the standard 128-512 bit range.
- The module target is now Go `1.26.4`.

### Migration

1. For existing wallets, derive a known historical receive address with the upgraded code.
2. If the address differs and the original mnemonic or passphrase used non-ASCII characters, compare `bip39.NewSeed(mnemonic, passphrase)` with `bip39.NewSeedLegacy(mnemonic, passphrase)`.
3. Use the derivation path that reproduces the known address history for recovery.
4. Use `bip39.NewSeed` for all newly created wallets.

### Added

- `GeneratePublicAddressPool` and `bip44.GeneratePublicWallets` for address-only output.
- `GeneratePrivateAddressPool` and `bip44.GeneratePrivateWallets` for explicit private-key exporting output.
- `bip39.NewSeedLegacy` for recovering wallets created by older non-normalizing releases.
- Tests covering invalid address ranges, global chain config safety, public-only responses, secret redaction, and normalized versus legacy BIP39 seed derivation.

### Changed

- Replaced the legacy `bip32` implementation with a compatibility wrapper around `github.com/btcsuite/btcd/btcutil/hdkeychain`.
- Removed old Factom-era BIP32 helper dependencies.
