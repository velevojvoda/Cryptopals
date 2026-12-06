package lib

func GuessKeySize(ct []byte, minSize, maxSize int) int {
	best, bestDist := 0, 1e18
	for ks := minSize; ks <= maxSize; ks++ {
		blocks := len(ct)/ks - 1
		if blocks < 1 {
			break
		}
		total := 0.0
		for i := 0; i < blocks; i++ {
			a := ct[i*ks : (i+1)*ks]
			b := ct[(i+1)*ks : (i+2)*ks]
			d, _ := HammingDistance(a, b)
			total += float64(d) / float64(ks)
		}
		if avg := total / float64(blocks); avg < bestDist {
			best, bestDist = ks, avg
		}
	}
	return best
}

func BreakRepeatingKeyXOR(ct []byte) (key, pt []byte) {
	ks := GuessKeySize(ct, 2, 40)

	key = make([]byte, ks)
	for col := 0; col < ks; col++ {
		var column []byte
		for i := col; i < len(ct); i += ks {
			column = append(column, ct[i])
		}
		key[col], _, _ = BreakSingleByteXOR(column)
	}

	return key, RepeatingKeyXOR(ct, key)
}
