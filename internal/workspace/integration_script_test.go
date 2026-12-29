package workspace

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func scriptProject(t *testing.T, cmd string, patterns ...string) (string, func() (IntegrationInputs, error)) {
	t.Helper()
	dir := t.TempDir()
	cfg := map[string]any{"tools": map[string]any{"go": map[string]string{"cwd": "sub", "test": cmd}}}
	if patterns != nil {
		cfg["integrationInputs"] = map[string][]string{"go": patterns}
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, "harness.json", string(b))
	write(t, dir, "sub/a.go", "package a")
	return dir, func() (IntegrationInputs, error) {
		s, err := Load(dir, LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		return s.IntegrationInputs("go")
	}
}

func TestWrappedScripts_IF_096(t *testing.T) {
	for _, cmd := range []string{"sh run.sh", "env A=1 sh run.sh", "env -- bash -ec 'sh run.sh'", `sh -c 'env bash -c "sh run.sh"'`, `env bash -c 'sh "test dir/run.sh"'`, `sh -c 'sh first.sh; sh run.sh && sh ./run.sh'`} {
		t.Run(cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			write(t, d, "sub/first.sh", "exit 0")
			p := "run.sh"
			if cmd == `env bash -c 'sh "test dir/run.sh"'` {
				p = "test dir/run.sh"
			}
			write(t, d, "sub/"+p, "exit 0")
			a, e := inputs()
			if e != nil {
				t.Fatal(e)
			}
			write(t, d, p, "exit 7")
			if b, e := inputs(); e != nil || b != a {
				t.Fatal("wrong cwd", e)
			}
			write(t, d, "sub/"+p, "exit 7")
			if b, e := inputs(); e != nil || b == a {
				t.Fatal("missed nested script", e)
			}
		})
	}
}

func TestWrappedScriptsFailClosed_IF_096(t *testing.T) {
	for _, cmd := range []string{`sh -c 'sh missing.sh'`, `env sh ../../escape`, `sh -c 'sh "$(touch marker)"'`, `sh -c 'sh "broken'`, `sh -c 'cd other && sh run.sh'`} {
		d, inputs := scriptProject(t, cmd)
		write(t, d, "sub/run.sh", "exit 0")
		if _, e := inputs(); e == nil {
			t.Error(cmd)
		}
		if _, e := os.Stat(filepath.Join(d, "sub/marker")); !os.IsNotExist(e) {
			t.Fatal("executed substitution")
		}
	}
}

func TestScriptChoice_IF_096(t *testing.T) {
	for _, cmd := range []string{`env sh "$SCRIPT"`, `env sh -c 'sh "${SCRIPT}"'`, `env SCRIPT=b.sh sh "$SCRIPT"`, `bash "$SCRIPT"`} {
		d, inputs := scriptProject(t, cmd, "sub/*.sh")
		for _, p := range []string{"a.sh", "b.sh"} {
			write(t, d, "sub/"+p, "exit 0")
		}
		t.Setenv("SCRIPT", "a.sh")
		a, e := inputs()
		if e != nil {
			t.Fatal(cmd, e)
		}
		t.Setenv("UNRELATED", "changed")
		if b, e := inputs(); e != nil || a != b {
			t.Fatal(cmd, e)
		}
		t.Setenv("SCRIPT", "b.sh")
		if b, e := inputs(); e != nil || a == b {
			t.Error("choice missed", cmd, e)
		}
	}
}

func TestScriptDeclaration_IF_096(t *testing.T) {
	t.Setenv("SCRIPT", "secret.sh")
	for _, cmd := range []string{`env sh "$SCRIPT"`, `env -i sh -c 'sh "$SCRIPT"'`, `env sh "${SCRIPT:-fallback}"`, `env sh "$(echo secret.sh)"`, `env sh -c 'sh "$SCRIPT"'`} {
		d, inputs := scriptProject(t, cmd, "sub/a.sh")
		write(t, d, "sub/a.sh", "exit 0")
		write(t, d, "sub/secret.sh", "exit 0")
		if _, e := inputs(); e == nil || strings.Contains(e.Error(), "secret") {
			t.Error(cmd, e)
		}
	}
	for _, cmd := range []string{`env SCRIPT=a.sh sh -c 'sh "$SCRIPT"'`, `SCRIPT=a.sh sh -c 'sh "$SCRIPT"'`} {
		d, inputs := scriptProject(t, cmd, "sub/a.sh")
		write(t, d, "sub/a.sh", "exit 0")
		if _, e := inputs(); e != nil {
			t.Fatal(cmd, e)
		}
	}
}

func TestInterpreterInputs_IF_096(t *testing.T) {
	for _, cmd := range []string{"env sh -s < run.sh", "env sh -c 'sh < run.sh'", "env python3 -s run.sh", "sh -o errexit run.sh", "env bash -O extglob run.sh", "sh -c 'bash -o errexit run.sh && sh < run.sh'"} {
		t.Run(cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			write(t, d, "sub/run.sh", "exit 0")
			a, e := inputs()
			if e != nil {
				t.Fatal(e)
			}
			for _, p := range []string{"sub/errexit", "sub/extglob", "run.sh"} {
				write(t, d, p, "exit 0")
			}
			if b, e := inputs(); e != nil || a != b {
				t.Fatal("decoy", e)
			}
			write(t, d, "sub/run.sh", "exit 7")
			if b, e := inputs(); e != nil || a == b {
				t.Fatal("missing input", e)
			}
		})
	}
	for _, cmd := range []string{"sh < one < two", "sh -s < $(touch sentinel)", "bash -O", "sh -s <&3", "sh -o $FLAGS run.sh"} {
		d, inputs := scriptProject(t, cmd)
		write(t, d, "sub/run.sh", "exit 0")
		if _, e := inputs(); e == nil {
			t.Error(cmd)
		}
		if _, e := os.Stat(filepath.Join(d, "sub/sentinel")); !os.IsNotExist(e) {
			t.Fatal("executed input")
		}
	}
}

func TestInterpreterLongAndAttachedOptions_IF_096(t *testing.T) {
	for _, cmd := range []string{
		"bash --noprofile --norc run.sh",
		"env bash --noprofile --norc run.sh",
		"sh -c 'bash --noprofile --norc run.sh'",
		"bash --posix --noediting run.sh",
		"python3 -Wignore::DeprecationWarning run.py",
		"env python3 -Wignore::DeprecationWarning run.py",
		"sh -c 'python3 -Wignore::DeprecationWarning run.py'",
		"python3 -uWignore::DeprecationWarning -Xutf8 run.py",
		"python3 --check-hash-based-pycs=default -Wdefault run.py",
	} {
		t.Run(cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			target := "run.sh"
			if strings.Contains(cmd, "python") {
				target = "run.py"
			}
			write(t, d, "sub/"+target, "exit 0")
			a, e := inputs()
			if e != nil {
				t.Fatal(cmd, e)
			}
			for _, decoy := range []string{"--noprofile", "--norc", "noprofile", "norc", "DeprecationWarning", "ignore", "utf8", "default"} {
				write(t, d, "sub/"+decoy, "decoy")
			}
			if b, e := inputs(); e != nil || b != a {
				t.Fatalf("%s bound decoy file: %v", cmd, e)
			}
			write(t, d, "sub/"+target, "exit 7")
			if b, e := inputs(); e != nil || b == a {
				t.Fatalf("%s missed target edit: %v", cmd, e)
			}
		})
	}
	for _, cmd := range []string{
		"sh --noprofile run.sh",
		"bash --login run.sh",
		"bash -l run.sh",
		"bash -i run.sh",
		"bash -n run.sh",
		"sh -n run.sh",
		"bash -D run.sh",
		"sh -o noexec run.sh",
		"bash +s < run.sh",
		"bash +c 'sh run.sh'",
		"sh -r run.sh",
		"bash --noprofile --rcfile other.sh run.sh",
		"bash --noprofile --unknown run.sh",
		"bash --noprofile --norc",
		`bash --noprofile -c "$CODE"`,
		"python3 -Wignore::DeprecationWarning --unknown run.py",
		`python3 -Wignore::DeprecationWarning -c "$CODE"`,
		`python3 -Wignore::DeprecationWarning -m "$MOD"`,
		"python3 -Wignore::DeprecationWarning",
		"python3 --check-hash-based-pycs=invalid run.py",
		"python3 -z run.py",
	} {
		t.Run("reject/"+cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			write(t, d, "sub/run.sh", "exit 0")
			write(t, d, "sub/run.py", "raise SystemExit(0)")
			write(t, d, "sub/other.sh", "exit 0")
			if _, e := inputs(); e == nil {
				t.Fatalf("expected reject for %q", cmd)
			}
		})
	}
}

func TestScriptRebindEdges_IF_096(t *testing.T) {
	// N1：可唯一确定的输入文件描述符重定向（3< run.sh <&3、/dev/fd/3）与无歧义环境展开正常绑定真实脚本。
	for _, cmd := range []string{
		"sh -s 3< run.sh <&3",
		"sh -s 3< run.sh 0<&3 2>&1",
		"bash -c 'exec 3< run.sh; sh -s <&3'",
		"bash /dev/fd/3 3< run.sh",
		"bash /dev/fd/03 3< run.sh",
		"bash -r run.sh",
		"bash -c 'readonly UNRELATED=1; sh run.sh 2>&1'",
		"bash -c 'readonly UNRELATED=1; builtin export OTHER=2; sh run.sh &>/dev/null'",
		"bash -c 'exec 3>&1; sh run.sh 2>&1'",
		"bash -eu run.sh",
		"sh -e -u run.sh",
	} {
		t.Run("ok/"+cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			write(t, d, "sub/run.sh", "exit 0")
			a, e := inputs()
			if e != nil {
				t.Fatal(cmd, e)
			}
			write(t, d, "sub/run.sh", "exit 7")
			if b, e := inputs(); e != nil || b == a {
				t.Fatalf("%s missed script edit: %v", cmd, e)
			}
		})
	}

	// E1a：未加引号的环境展开产生分词/IFS/通配歧义（含 env 赋值位），必须阻断且不回显环境值。
	t.Run("unquoted_env_ambiguity", func(t *testing.T) {
		for _, tc := range []struct {
			cmd, envKey, envVal string
			extraEnv            map[string]string
		}{
			{`env sh $SCRIPT`, "SCRIPT", "secret-a.sh secret-b.sh", nil},
			{`env sh $SCRIPT`, "SCRIPT", "secret-*.sh", nil},
			{`env IFS=/ sh -c 'sh $SCRIPT'`, "SCRIPT", "dir/secret.sh", nil},
			{`bash -c 'IFS=/; sh $SCRIPT'`, "SCRIPT", "dir/secret.sh", nil},
			{`env FOO=$SECRET sh run.sh`, "SECRET", "1 sh secret.sh", nil},
			{`env FOO=$SECRET sh run.sh`, "SECRET", "1 secret-*.sh", nil},
		} {
			d, inputs := scriptProject(t, tc.cmd, "sub/*.sh", "sub/dir/*.sh")
			write(t, d, "sub/run.sh", "exit 0")
			write(t, d, "sub/dir/secret.sh", "exit 0")
			t.Setenv(tc.envKey, tc.envVal)
			for k, v := range tc.extraEnv {
				t.Setenv(k, v)
			}
			_, e := inputs()
			if e == nil || strings.Contains(e.Error(), "secret") {
				t.Fatalf("cmd=%q expected fail-closed without value leak, got: %v", tc.cmd, e)
			}
		}
	})

	// E1b：readonly / declare -r / typeset -r 重赋值失败改变脚本选择或控制流，必须阻断。
	for _, cmd := range []string{
		`bash -c 'readonly SCRIPT=evil.sh; printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`,
		`bash -c 'declare -r SCRIPT=evil.sh; printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`,
		`bash -c 'typeset -r SCRIPT=evil.sh; printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`,
		`bash -c 'readonly FLAG=1; FLAG=2; sh run.sh'`,
		`bash -c 'readonly FLAG=1; printf -v FLAG %s 2 || sh evil.sh; sh run.sh'`,
		`bash -c 'readonly FLAG=1; unset FLAG; sh run.sh'`,
		`bash -c 'readonly FLAG=1; let FLAG=2; sh run.sh'`,
		`bash -c 'readonly FLAG=1; builtin export FLAG=2; sh run.sh'`,
		`bash -c 'readonly FLAG=1; builtin declare FLAG=2; sh run.sh'`,
		`bash -c 'readonly FLAG=1; builtin readonly FLAG=2; sh run.sh'`,
		`bash -c 'builtin readonly FLAG=1; FLAG=2; sh run.sh'`,
		`bash -c 'builtin declare -r FLAG=1; FLAG=2; sh run.sh'`,
		`bash -c 'readonly FLAG=1; builtin declare +r FLAG; sh run.sh'`,
		`bash -c 'readonly FLAG=1; mapfile -t FLAG; sh run.sh'`,
		`bash -c 'readonly FLAG=1; mapfile -n 1 FLAG; sh run.sh'`,
		`bash -c 'readonly FLAG=1; mapfile -- FLAG; sh run.sh'`,
		`bash -c 'readonly MAPFILE=1; mapfile; sh run.sh'`,
	} {
		t.Run("readonly/"+cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd, "sub/*.sh")
			write(t, d, "sub/run.sh", "exit 0")
			write(t, d, "sub/evil.sh", "exit 0")
			if _, e := inputs(); e == nil {
				t.Fatalf("expected readonly reject for %q", cmd)
			}
		})
	}

	// E1c：不确定文件描述符重定向（顺序颠倒、重复绑定、读写打开、未绑定 fd、条件 exec、复合语句重定向）必须阻断。
	for _, cmd := range []string{
		"sh -s <&3 3< run.sh",
		"sh -s 3< run.sh 3< evil.sh <&3",
		"sh -s 3<> run.sh <&3",
		"sh -s <&4 3< run.sh",
		"bash /dev/fd/3",
		"bash -c 'if true; then exec 3< evil.sh; fi; sh -s <&3'",
		"bash -c '{ sh -s; } < run.sh'",
		"sh -s 3< run.sh 4< evil.sh 3>&4 <&3",
		"bash -c 'exec 3< run.sh; exec 4< evil.sh; exec 3>&4; sh -s <&3'",
		"bash /dev/fd/3 3< run.sh 4< evil.sh 3>&4",
		"sh -s 3< run.sh 3>&- <&3",
		"sh -s 3< run.sh 4< evil.sh 03>&4 <&3",
		"bash -c 'exec 3< run.sh; exec 4< evil.sh; exec 03>&4; sh -s <&3'",
		"bash /dev/fd/3 3< run.sh 4< evil.sh 03>&4",
		"sh -s < run.sh 00< evil.sh",
		"sh -s 4< evil.sh < run.sh 00>&4",
		"bash -c 'sh -s < run.sh 4<&0-'",
		"bash -c 'sh -s 3< run.sh 4>&3- <&3'",
		"bash -c 'exec 3< run.sh; exec 4>&3-; sh -s <&3'",
		"bash /dev/fd/3 3< run.sh 4>&3-",
		"bash -c 'sh -s 2< run.sh &>/dev/null <&2'",
		"bash -c 'exec 2< run.sh; exec &>/dev/null; sh -s <&2'",
		"bash -c 'fd=3; exec 3< run.sh; exec {fd}>&-; sh -s <&3'",
		"bash -c 'fd=0; sh -s < run.sh {fd}>&-'",
		"sh -s 3< run.sh 4>&$FD <&3",
	} {
		t.Run("fd_reject/"+cmd, func(t *testing.T) {
			d, inputs := scriptProject(t, cmd)
			write(t, d, "sub/run.sh", "exit 0")
			write(t, d, "sub/evil.sh", "exit 0")
			if _, e := inputs(); e == nil {
				t.Fatalf("expected fd reject for %q", cmd)
			}
		})
	}
}

func TestScriptsV2DigestDomain_IF_096(t *testing.T) {
	// 普通命令无脚本选择项，不附带 scripts-v2 摘要域。
	dOrd, ordInputs := scriptProject(t, "go test -count=1 -json ./... > .harness/reports/go.jsonl")
	sOrd, err := Load(dOrd, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	gotOrd, err := ordInputs()
	if err != nil {
		t.Fatal(err)
	}
	if gotOrd.ConfigHash == "" || gotOrd.ConfigHash != scriptsDomainHashForTest(t, sOrd, "go", "") {
		t.Fatalf("普通命令不应混入脚本摘要域：%s", gotOrd.ConfigHash)
	}

	// 受脚本选择/重绑规则影响的命令必须使用 scripts-v2 摘要域，与旧版 scripts-v1 摘要严格不同。
	d, inputs := scriptProject(t, `bash -c 'printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`, "sub/*.sh")
	write(t, d, "sub/run.sh", "exit 0")
	gotV2, err := inputs()
	if err != nil {
		t.Fatal(err)
	}
	// 用同一输入集合按旧版 scripts-v1 域标签手工构造摘要，验证必须不等。
	s, err := Load(d, LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if gotV2.ConfigHash == scriptsDomainHashForTest(t, s, "go", "scripts-v1") {
		t.Fatalf("受脚本选择影响的命令仍命中 scripts-v1 摘要域：%s", gotV2.ConfigHash)
	}
	if gotV2.ConfigHash != scriptsDomainHashForTest(t, s, "go", "scripts-v2") {
		t.Fatalf("受脚本选择影响的命令未命中 scripts-v2 摘要域：got=%s", gotV2.ConfigHash)
	}
}

func scriptsDomainHashForTest(t *testing.T, s *Snapshot, language, tag string) string {
	t.Helper()
	set := s.Config.Lang(language)
	patterns := sortedPatterns(s.Config.IntegrationInputs[language])
	cfg, _ := json.Marshal([]any{language, set.Test, set.Cwd, patterns, s.Config.SourcePaths, s.Config.TestReports})
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	files := map[string]bool{}
	var selections []string
	if err := s.inputFiles(root, language, files, &selections); err != nil {
		t.Fatal(err)
	}
	if tag != "" && len(selections) == 0 {
		t.Fatal("expected script selections")
	}
	if tag == "" && len(selections) != 0 {
		t.Fatalf("unexpected script selections: %v", selections)
	}
	h := sha256.New()
	h.Write(cfg)
	if tag != "" {
		data, _ := json.Marshal(selections)
		fmt.Fprintf(h, "\x00%s\x00%d\x00", tag, len(data))
		h.Write(data)
	}
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		b, err := root.ReadFile(rel)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(h, "%s\x00%d\x00", rel, len(b))
		h.Write(b)
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}
