package bip32

import (
	"encoding/binary"
	"encoding/hex"
	"errors"

	"github.com/btcsuite/btcd/btcutil/base58"
	"github.com/btcsuite/btcd/btcutil/hdkeychain"
	"github.com/btcsuite/btcd/chaincfg"
)

const (
	// FirstHardenedChild is the index of the first hardened child key as per the
	// BIP32 spec.
	FirstHardenedChild = uint32(0x80000000)

	// PublicKeyCompressedLength is the byte count of a compressed public key.
	PublicKeyCompressedLength = 33
)

var (
	// PrivateWalletVersion is the version flag for serialized private keys.
	PrivateWalletVersion, _ = hex.DecodeString("0488ADE4")

	// PublicWalletVersion is the version flag for serialized public keys.
	PublicWalletVersion, _ = hex.DecodeString("0488B21E")

	// ErrSerializedKeyWrongSize is returned when trying to deserialize a key that
	// has an incorrect length.
	ErrSerializedKeyWrongSize = errors.New("serialized keys should by exactly 82 bytes")

	// ErrHardnedChildPublicKey is returned when trying to create a hardened child
	// of the public key.
	ErrHardnedChildPublicKey = errors.New("can't create hardened child for public key")

	// ErrInvalidChecksum is returned when deserializing a key with an incorrect
	// checksum.
	ErrInvalidChecksum = errors.New("checksum doesn't match")

	// ErrInvalidPrivateKey is returned when a derived private key is invalid.
	ErrInvalidPrivateKey = errors.New("invalid private key")

	// ErrInvalidPublicKey is returned when a derived public key is invalid.
	ErrInvalidPublicKey = errors.New("invalid public key")

	// BitcoinBase58Encoding is the encoding used for Bitcoin extended keys.
	BitcoinBase58Encoding = Base58Encoding{}
)

// Base58Encoding provides the small subset of the old base58 encoding surface
// exposed by this package, backed by btcsuite's current base58 implementation.
type Base58Encoding struct{}

// EncodeToString encodes data in Bitcoin base58.
func (Base58Encoding) EncodeToString(data []byte) string {
	return base58.Encode(data)
}

// DecodeString decodes data from Bitcoin base58.
func (Base58Encoding) DecodeString(data string) ([]byte, error) {
	decoded := base58.Decode(data)
	if len(decoded) == 0 && data != "" {
		return nil, errors.New("invalid base58 string")
	}
	return decoded, nil
}

// Key represents a BIP32 extended key.
type Key struct {
	Key         []byte // 32 bytes for private keys, 33 bytes for public keys
	Version     []byte // 4 bytes
	ChildNumber []byte // 4 bytes
	FingerPrint []byte // 4 bytes
	ChainCode   []byte // 32 bytes
	Depth       byte   // 1 byte
	IsPrivate   bool
}

// NewMasterKey creates a new master extended key from a seed.
func NewMasterKey(seed []byte) (*Key, error) {
	extended, err := hdkeychain.NewMaster(seed, &chaincfg.MainNetParams)
	if err != nil {
		return nil, mapHDKeyError(err)
	}
	return keyFromExtendedKey(extended)
}

// NewChildKey derives a child key from a given parent as outlined by BIP32.
func (key *Key) NewChildKey(childIdx uint32) (*Key, error) {
	extended, err := key.extendedKey().Derive(childIdx)
	if err != nil {
		return nil, mapHDKeyError(err)
	}
	return keyFromExtendedKey(extended)
}

// PublicKey returns the public version of key or a public key copy.
func (key *Key) PublicKey() *Key {
	extended, err := key.extendedKey().Neuter()
	if err != nil {
		return nil
	}
	public, err := keyFromExtendedKey(extended)
	if err != nil {
		return nil
	}
	return public
}

// Serialize returns a serialized extended key with its checksum.
func (key *Key) Serialize() ([]byte, error) {
	return base58.Decode(key.String()), nil
}

// B58Serialize encodes the Key in the standard Bitcoin base58 encoding.
func (key *Key) B58Serialize() string {
	return key.String()
}

// String encodes the Key in the standard Bitcoin base58 encoding.
func (key *Key) String() string {
	return key.extendedKey().String()
}

// Deserialize converts a serialized extended key with checksum into a Key.
func Deserialize(data []byte) (*Key, error) {
	if len(data) != 82 {
		return nil, ErrSerializedKeyWrongSize
	}
	return B58Deserialize(base58.Encode(data))
}

// B58Deserialize deserializes a Key encoded in base58 encoding.
func B58Deserialize(data string) (*Key, error) {
	extended, err := hdkeychain.NewKeyFromString(data)
	if err != nil {
		return nil, mapHDKeyError(err)
	}
	return keyFromExtendedKey(extended)
}

func (key *Key) extendedKey() *hdkeychain.ExtendedKey {
	return hdkeychain.NewExtendedKey(
		copyBytes(key.Version),
		copyBytes(key.Key),
		copyBytes(key.ChainCode),
		copyBytes(key.FingerPrint),
		uint8(key.Depth),
		uint32FromBytes(key.ChildNumber),
		key.IsPrivate,
	)
}

func keyFromExtendedKey(extended *hdkeychain.ExtendedKey) (*Key, error) {
	var keyBytes []byte
	if extended.IsPrivate() {
		privateKey, err := extended.ECPrivKey()
		if err != nil {
			return nil, mapHDKeyError(err)
		}
		keyBytes = privateKey.Serialize()
	} else {
		publicKey, err := extended.ECPubKey()
		if err != nil {
			return nil, mapHDKeyError(err)
		}
		keyBytes = publicKey.SerializeCompressed()
	}

	return &Key{
		Key:         copyBytes(keyBytes),
		Version:     copyBytes(extended.Version()),
		ChildNumber: uint32Bytes(extended.ChildIndex()),
		FingerPrint: uint32Bytes(extended.ParentFingerprint()),
		ChainCode:   copyBytes(extended.ChainCode()),
		Depth:       byte(extended.Depth()),
		IsPrivate:   extended.IsPrivate(),
	}, nil
}

func mapHDKeyError(err error) error {
	switch {
	case errors.Is(err, hdkeychain.ErrDeriveHardFromPublic):
		return ErrHardnedChildPublicKey
	case errors.Is(err, hdkeychain.ErrBadChecksum):
		return ErrInvalidChecksum
	case errors.Is(err, hdkeychain.ErrInvalidKeyLen):
		return ErrSerializedKeyWrongSize
	default:
		return err
	}
}

func copyBytes(data []byte) []byte {
	return append([]byte(nil), data...)
}

func uint32Bytes(i uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, i)
	return b
}

func uint32FromBytes(data []byte) uint32 {
	if len(data) >= 4 {
		return binary.BigEndian.Uint32(data[len(data)-4:])
	}
	var padded [4]byte
	copy(padded[4-len(data):], data)
	return binary.BigEndian.Uint32(padded[:])
}
