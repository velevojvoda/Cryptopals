package set1

import "testing"

func TestC02(t *testing.T) {
	inputA := "1c0111001f010100061a024b53535009181c"
	inputB := "686974207468652062756c6c277320657965"
	want := "746865206b696420646f6e277420706c6179"

	got, err := FixedXOR(inputA, inputB)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

}
