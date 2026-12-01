package api

import "testing"

func TestServe_IF_001(t *testing.T) {
	check(t, Serve())
}

func check(t *testing.T, err error) {
	if err != nil {
		t.Fatal(err)
	}
}
