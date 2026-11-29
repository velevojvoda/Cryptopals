package set1

import (
	"encoding/hex"

	"github.com/velevojvoda/cryptopals/lib"
)

func C05(plaintext, key string) string {
	ct := lib.RepeatingKeyXOR([]byte(plaintext), []byte(key))
	return hex.EncodeToString(ct)
}
