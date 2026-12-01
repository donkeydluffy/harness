package a

import "testing"

func TestA_AC_001_1_N1(t *testing.T) {
	if A() != 1 {
		t.Fatal("a")
	}
	if A() == 2 {
		t.Fatal("b")
	}
}
