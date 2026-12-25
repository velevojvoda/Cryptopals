package set1

import (
	"strings"
	"testing"
)

func TestC07(t *testing.T) {
	got, err := C07("testdata/7.txt", "YELLOW SUBMARINE")
	if err != nil {
		t.Fatalf("C07() error = %v", err)
	}
	t.Logf("C07() got = %v", got)

	if !strings.Contains(got, "I'm back and I'm ringin' the bell") {
		t.Fatalf("unexpected C07() got = %v", got)
	}
}
