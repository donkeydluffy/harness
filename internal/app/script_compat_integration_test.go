package app_test

import (
	"strings"
	"testing"
)

func TestRunnerCompatibility_AC_111_1_N1_AC_111_1_E1_AC_111_1_B1(t *testing.T) {
	for _, cmd := range []string{"GOFLAGS= " + goJSONCommand, `env FOO="$CI" true && ` + goJSONCommand, "export X=1; command true && exec " + goJSONCommand} {
		t.Run(cmd, func(t *testing.T) {
			for _, v := range []string{"", "active"} {
				t.Setenv("CI", v)
				reportProject(t, cmd)
			}
		})
	}
	for _, cmd := range []string{`sh -c 'sh run\ test.sh'`, `sh -c 'sh "run test.sh"'`} {
		t.Run(cmd, func(t *testing.T) {
			d := evidenceProject(t)
			writeFile(t, d, "run test.sh", "exit 0")
			scriptConfig(t, d, cmd)
			runReport(t, d)
			writeFile(t, d, "run test.sh", "exit 7")
			checkEvidenceBlocked(t, d, "输入或命令已变化")
		})
	}
	d := evidenceProject(t)
	for _, v := range []string{"", "private-choice.sh"} {
		t.Setenv("CI", v)
		scriptConfig(t, d, `env SCRIPT="$CI" sh -c 'sh "$SCRIPT"'`)
		r := runHarness(t, d, "check", "integration")
		if r.Code == 0 || strings.Contains(r.Stdout+r.Stderr, "private-choice") {
			t.Fatal(r)
		}
	}
}
