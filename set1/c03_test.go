package set1

import "testing"

func TestC03(t *testing.T) {
	input := "1b37373331363f78151b7f2b783431333d78397828372d363c78373e783a393b3736"
	key, got, err := C03(input)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Key: %q, Plaintext: %q", key, got)

	want := "Cooking MC's like a pound of bacon"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
