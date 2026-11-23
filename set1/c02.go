package set1

import (
	"encoding/hex"
	"fmt"
)

func FixedXOR(a, b string) (string, error) {
	x, err := hex.DecodeString(a)
	if err != nil {
		return "", err
	}
	y, err := hex.DecodeString(b)
	if err != nil {
		return "", err
	}
	if len(x) != len(y) {
		return "", fmt.Errorf("inputs must be of equal length")
	}
	out := make([]byte, len(x))
	for i := range x {
		out[i] = x[i] ^ y[i]
	}
	return hex.EncodeToString(out), nil
}
