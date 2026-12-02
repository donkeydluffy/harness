package toolrun

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Mutation 取 HEAD 与项目配置 baseline 的合并基点，对其后改动的非测试源文件按语言运行变异测试工具（IF-034 的 Mutation），
// 结果写入 .harness/reports/mutation.json（AC-023-1）；语言没有工具或工具未安装时记入 Skipped，不返回错误（AC-023-2）。
//
// harness:IF-043
func Mutation(s *workspace.Snapshot) (*testreport.MutationReport, error) {
	if s.Repo == nil {
		return nil, errNotRepo
	}
	base, changed, err := changedSince(s.Repo, s.Config.Baseline)
	if err != nil {
		return nil, err
	}
	files := map[string][]string{} // 语言 -> 改动的非测试源文件
	for _, f := range s.Sources {
		if f.Lang != nil && f.Kind == lang.NotTest && changed[f.Path] {
			files[f.Lang.Name()] = append(files[f.Lang.Name()], f.Path)
		}
	}
	rep := &testreport.MutationReport{SourceHash: s.SourceHash(), Base: base}
	for _, name := range s.Config.Languages {
		fs := files[name]
		if len(fs) == 0 {
			continue
		}
		pack, _ := lang.PackFor(name)
		t := pack.Mutation
		if cmd := s.Config.Tools[name]["mutation"]; cmd != "" {
			t = lang.Tool{Cmd: cmd, Output: "text", Install: "安装 " + firstWord(cmd) + " 后重试"}
		}
		switch {
		case strings.TrimSpace(t.Cmd) == "":
			rep.Skipped = append(rep.Skipped, name+": 没有可用的变异测试工具")
			continue
		case !installed(firstWord(t.Cmd)):
			rep.Skipped = append(rep.Skipped, name+": 未安装 "+firstWord(t.Cmd)+"，安装："+t.Install)
			continue
		}
		quoted := make([]string, len(fs))
		for i, f := range fs {
			quoted[i] = shellQuote(f)
		}
		out, code := run(s.Root, strings.ReplaceAll(t.Cmd, "{files}", strings.Join(quoted, " ")))
		rep.Results = append(rep.Results, testreport.MutationResult{Language: name, Files: fs, Exit: code, Output: lastLines(out, 50)})
	}
	return rep, rep.Write(filepath.Join(s.Root, testreport.MutationFile))
}

// changedSince 经 IF-007 取 HEAD 与 baseline 的合并基点，返回基点及其后改动且未删除的文件。
func changedSince(repo vcs.Repo, baseline string) (string, map[string]bool, error) {
	base, err := repo.MergeBase(baseline)
	if err != nil {
		return "", nil, &BaselineError{Baseline: baseline, Err: err}
	}
	diff, err := repo.DiffFiles(base)
	if err != nil {
		return "", nil, err
	}
	changed := map[string]bool{}
	for _, fc := range diff {
		if fc.Status != "D" {
			changed[fc.Path] = true
		}
	}
	return base, changed, nil
}

var errNotRepo = errors.New("不是 git 仓库，无法取相对基线改动的文件")

func installed(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// shellQuote 用单引号转义路径。
func shellQuote(p string) string {
	return "'" + strings.ReplaceAll(p, "'", `'\''`) + "'"
}

// BaselineError 表示基线分支不存在或与 HEAD 没有合并基点。
type BaselineError struct {
	Baseline string
	Err      error
}

func (e *BaselineError) Error() string {
	return "基线分支 " + e.Baseline + " 不存在或与 HEAD 没有合并基点，在 harness.json 配置 baseline：" + e.Err.Error()
}
