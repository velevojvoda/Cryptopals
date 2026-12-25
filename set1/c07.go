package set1

import (
	"encoding/base64"
	"os"

	"github.com/velevojvoda/cryptopals/lib"
)

func C07(path, hey string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	ct, err := base64.StdEncoding.DecodeString(string(data))
	if err != nil {
		return "", err
	}

	pt, err := lib.DecryptAES(ct, []byte(hey))
	if err != nil {
		return "", err
	}
	return string(pt), nil
}
