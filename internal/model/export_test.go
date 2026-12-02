package model

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestExport_IF_050(t *testing.T) {
	d, _ := ParseMarkdown("docs/PRD.md", []byte(sample))
	p, _ := Build([]*Doc{d})
	a, err := Export(p)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Export(p)
	if !bytes.Equal(a, b) {
		t.Fatal("两次输出不一致")
	}
	var got struct {
		Entities []struct {
			ID, Kind, Title, File string
			Line                  int
			Fields                map[string]string
		}
		Cases []struct {
			ID, Text, File string
			Line           int
		}
		Terms   []json.RawMessage
		Changes []struct {
			ID      string
			Targets []string
		}
		Dependencies []json.RawMessage
	}
	if err := json.Unmarshal(a, &got); err != nil {
		t.Fatalf("%v\n%s", err, a)
	}
	if len(got.Entities) != 2 || got.Entities[0].ID != "FR-001" || got.Entities[0].Kind != "FR" || got.Entities[0].Line != 14 ||
		got.Entities[0].Fields["Priority"] != "P0" || got.Entities[0].File != "docs/PRD.md" {
		t.Fatalf("entities: %+v", got.Entities)
	}
	if len(got.Cases) != 2 || got.Cases[0].ID != "AC-001-1/E1" || got.Cases[0].Text != "只读目录" {
		t.Fatalf("cases: %+v", got.Cases)
	}
	if len(got.Terms) == 0 || len(got.Changes) != 1 || len(got.Changes[0].Targets) != 2 {
		t.Fatalf("terms/changes: %+v %+v", got.Terms, got.Changes)
	}
	if got.Dependencies == nil || !bytes.Contains(a, []byte(`"dependencies":[]`)) {
		t.Fatalf("dependencies 应为空数组：%s", a)
	}
}

func TestExport_Empty_IF_050(t *testing.T) {
	p, _ := Build(nil)
	a, err := Export(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != `{"entities":[],"cases":[],"terms":[],"changes":[],"dependencies":[]}` {
		t.Fatalf("%s", a)
	}
}
