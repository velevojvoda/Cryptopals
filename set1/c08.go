package set1

import (
	"bufio"
	"encoding/hex"
	"errors"
	"os"
	"strings"

	"github.com/velevojvoda/cryptopals/lib"
)

func C08(path string) (int, string, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", 0, err
	}
	defer f.Close()

	var bestLine, bestRepeats int
	var bestHex string

	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		ct, err := hex.DecodeString(line)
		if err != nil {
			return 0, "", 0, err
		}

		if r := lib.CountRepeatedBlocks(ct, 16); r > bestRepeats {
			bestLine, bestHex, bestRepeats = lineNum, line, r
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, "", 0, err
	}
	if bestRepeats == 0 {
		return 0, "", 0, errors.New("no ECB ciphertext found")
	}
	return bestLine, bestHex, bestRepeats, nil
}
