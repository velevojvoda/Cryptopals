package set1

import "testing"

func TestC08(t *testing.T) {
	line, ct, repeats, err := C08("testdata/8.txt")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("line=%d repeats=%d ct=%s", line, repeats, ct)

	if line != 133 {
		t.Fatalf("got line %d, want 133", line)
	}
}
