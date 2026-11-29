package set1

import (
	"bufio"
	"encoding/hex"
	"os"
	"strings"

	"github.com/velevojvoda/cryptopals/lib"
)

func C04(path string) (int, byte, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, "", err
	}
	defer f.Close()

	bestScore := -1e18
	var bestLine int
	var bestKey byte
	var BestPT []byte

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
			return 0, 0, "", err
		}
		key, pt, score := lib.BreakSingleByteXOR(ct)
		if score > bestScore {
			bestScore, bestLine, bestKey, BestPT = score, lineNum, key, pt
		}
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, "", err
	}
	return bestLine, bestKey, string(BestPT), nil
}
