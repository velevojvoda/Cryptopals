package lib

import (
	"crypto/aes"
	"fmt"
)

func DecryptAES(ct, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	bs := block.BlockSize()
	if len(ct)%bs != 0 {
		return nil, fmt.Errorf("ciphertext is not a multiple of the block size")
	}

	pt := make([]byte, len(ct))
	for i := 0; i < len(ct); i += bs {
		block.Decrypt(pt[i:i+bs], ct[i:i+bs])
	}
	return pt, nil
}
