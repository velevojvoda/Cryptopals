package lib

var englishFreq = map[byte]float64{
	'a': 8.2, 'b': 1.5, 'c': 2.8, 'd': 4.3, 'e': 12.7, 'f': 2.2, 'g': 2.0,
	'h': 6.1, 'i': 7.0, 'j': 0.15, 'k': 0.77, 'l': 4.0, 'm': 2.4, 'n': 6.7,
	'o': 7.5, 'p': 1.9, 'q': 0.095, 'r': 6.0, 's': 6.3, 't': 9.1, 'u': 2.8,
	'v': 0.98, 'w': 2.4, 'x': 0.15, 'y': 2.0, 'z': 0.074, ' ': 13.0,
}

func ScoreEnglish(b []byte) float64 {
	var score float64
	for _, c := range b {
		if freq, ok := englishFreq[c]; ok {
			score += freq
		} else if c > 126 || (c < 32 && c != '\n') {
			score -= 50
		}
	}
	return score
}

func BreakSingleByteXOR(ct []byte) (key byte, pt []byte, score float64) {
	score = -1e9
	for k := 0; k < 256; k++ {
		candidate := SingleByteXOR(ct, byte(k))
		candidateScore := ScoreEnglish(candidate)
		if candidateScore > score {
			score = candidateScore
			key = byte(k)
			pt = candidate
		}
	}
	return key, pt, score
}
