package set1

import "testing"

func TestC04(t *testing.T) {
	line, key, got, err := C04("testdata/4.txt")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("line=%d key=%q plaintext=%q", line, key, got)

	want := "Now that the party is jumping\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
