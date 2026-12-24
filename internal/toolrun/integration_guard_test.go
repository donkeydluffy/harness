package toolrun

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkerReplacement_IF_097(t *testing.T) {
	s := runFixture(t, "echo foreign > "+runMarker("go")+" && "+goResult)
	if e := Integration(s, "go"); e == nil || !strings.Contains(e.Error(), "标记") {
		t.Fatal(e)
	}
	p := filepath.Join(s.Root, runMarker("go"))
	for i := 0; i < 2; i++ {
		if e := Integration(s, "go"); e == nil || !strings.Contains(e.Error(), "忙") {
			t.Fatal(e)
		}
		if b, e := os.ReadFile(p); e != nil || strings.TrimSpace(string(b)) != "foreign" {
			t.Fatal(e, string(b))
		}
	}
}
