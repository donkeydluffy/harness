package app_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUpgradeGuidance_IF_092(t *testing.T) {
	for _, langs := range []string{"go", "go,python", "product"} {
		d := t.TempDir()
		r23Git(t, d, "init", "-q", "-b", "main")
		args := []string{"--ci", "github", "--ci-version", "0.2.900"}
		if langs == "product" {
			args = append(args, "--mode", "product")
		} else {
			args = append(args, "--lang", langs)
		}
		initOK(t, d, args...)
		r23CommitAll(t, d, "base")
		preview := func() string {
			return r23MustRun(t, d, "upgrade", "--ci-version", "0.23.0", "--dry-run", "--json").Stdout
		}
		if strings.Contains(preview(), `"guidance"`) {
			t.Fatal("current")
		}
		const p = "docs/lang/go.md"
		old := "custom text\n"
		writeFile(t, d, p, old)
		r23CommitAll(t, d, "custom")
		data := preview()
		if langs != "go,python" {
			if strings.Contains(data, `"guidance"`) {
				t.Fatal(langs)
			}
			continue
		}
		var res struct {
			Guidance []struct{ Path, Topic, Skill string }
		}
		if json.Unmarshal([]byte(data), &res) != nil || len(res.Guidance) == 0 || res.Guidance[0].Path != p || !strings.Contains(res.Guidance[0].Skill, "/SKILL.md") || res.Guidance[0].Topic == "" {
			t.Fatal("no guidance")
		}
		for _, flags := range [][]string{{"--dry-run"}, nil} {
			r := r23MustRun(t, d, append([]string{"upgrade", "--ci-version", "0.23.0"}, flags...)...)
			if !strings.Contains(r.Stdout, p) || !strings.Contains(r.Stdout, res.Guidance[0].Skill) || readFile(t, d, p) != old {
				t.Fatal(r)
			}
		}
	}
}
