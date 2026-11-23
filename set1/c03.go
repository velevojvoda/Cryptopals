package set1

import (
	"encoding/hex"

	"github.com/velevojvoda/cryptopals/lib"
)

func C03(h string) (byte, string, error) {
	ct, err := hex.DecodeString(h)
	if err != nil {
		return 0, "", err
	}
	key, pt, _ := lib.BreakSingleByteXOR(ct)
	return key, string(pt), nil
}
