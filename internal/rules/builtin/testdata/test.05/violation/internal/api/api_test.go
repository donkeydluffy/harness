package api

import (
	"testing"

	"demo/internal/api/mock"
)

func TestServe_IF_001(t *testing.T) {
	_ = mock.X
	if Serve() != nil {
		t.Fatal("x")
	}
}
