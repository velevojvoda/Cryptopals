package set1

import (
	"strings"
	"testing"

	"github.com/velevojvoda/cryptopals/lib"
)

func TestHammingDistance(t *testing.T) {
	d, err := lib.HammingDistance([]byte("this is a test"), []byte("wokka wokka!!!"))
	if err != nil {
		t.Fatal(err)
	}
	if d != 37 {
		t.Fatalf("got %d, want 37", d)
	}
}

func TestC06(t *testing.T) {
	key, pt, err := C06("testdata/6.txt")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("key=%q", key)

	if key != "Terminator X: Bring the noise" {
		t.Fatalf("wrong key: %q", key)
	}
	if !strings.HasPrefix(pt, "I'm back and I'm ringin' the bell") {
		t.Fatalf("unexpected plaintext start: %q", pt[:40])
	}
}
