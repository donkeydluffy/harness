package api

import (
	"testing"

	"demo/internal/store/mock"
)

func TestServe_IF_001(t *testing.T) {
	_ = mock.X
	if Serve() != nil {
		t.Fatal("x")
	}
}
