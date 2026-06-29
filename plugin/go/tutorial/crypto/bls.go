package crypto

import parentcrypto "github.com/canopy-network/go-plugin/crypto"

// Re-export BLS12-381 types and functions from the parent plugin crypto package
// to avoid duplicating ~100 lines of cryptographic code.

const (
	BLS12381PrivKeySize   = parentcrypto.BLS12381PrivKeySize
	BLS12381PubKeySize    = parentcrypto.BLS12381PubKeySize
	BLS12381SignatureSize = parentcrypto.BLS12381SignatureSize
)

type BLS12381PrivateKey = parentcrypto.BLS12381PrivateKey
type BLS12381PublicKey = parentcrypto.BLS12381PublicKey

var BytesToBLS12381PrivateKey = parentcrypto.BytesToBLS12381PrivateKey
var StringToBLS12381PrivateKey = parentcrypto.StringToBLS12381PrivateKey
var BytesToBLS12381PublicKey = parentcrypto.BytesToBLS12381PublicKey
var StringToBLS12381PublicKey = parentcrypto.StringToBLS12381PublicKey
