package main

import "fmt"

func Caesar(text string, shift int) string {
	shift = ((shift % 26) + 26) % 26

	out := []byte(text)

	for i, c := range out {
		if c >= 'A' && c <= 'Z' {
			out[i] = 'A' + (c-'A'+byte(shift))%26
		}
	}
	return string(out)
}

func main() {

	enc := "STDW UGFKAVWJ VWNAUW JWDQ"

	for k := 0; k < 26; k++ {
		dec := Caesar(enc, k)
		fmt.Println(dec)
	}
}
