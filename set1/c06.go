package set1

import (
	"encoding/base64"
	"os"
	"strings"

	"github.com/velevojvoda/cryptopals/lib"
)

func C06(path string) (string, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}

	b64 := strings.ReplaceAll(string(data), "\n", "")
	b64 = strings.ReplaceAll(b64, "\r", "")

	ct, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", "", err
	}

	key, pt := lib.BreakRepeatingKeyXOR(ct)
	return string(key), string(pt), nil
}
