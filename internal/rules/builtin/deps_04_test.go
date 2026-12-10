package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// Resolve 返回文件时（如 Rust 跨 crate use 返回 crates/.../src/lib.rs），deps.04 按该文件自身匹配 Public；
// 同目录下未列在 Public 中的私有文件仍报告违规，目录目标保持原逻辑（T-198，AC-035-2、AC-059-5）。
func TestDeps04_FileAndDirTarget(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"harness.json": `{"languages": ["rust"], "sourcePaths": ["crates/**"]}`,
		"docs/architecture/overview.md": `# 架构总览

- Status: Draft

### MOD-01 protocol
- Status: Active
- Paths: crates/rainbowa-protocol/**
- Public: crates/rainbowa-protocol/src/lib.rs
- Depends:
- Interfaces:
- Covers: FR-001
- Core: false

### MOD-02 app
- Status: Active
- Paths: crates/app/**
- Public: crates/app/src/lib.rs
- Depends: MOD-01
- Interfaces:
- Covers: FR-001
- Core: false
`,
		"crates/rainbowa-protocol/Cargo.toml":    "[package]\nname = \"rainbowa-protocol\"\nversion = \"0.1.0\"\n",
		"crates/rainbowa-protocol/src/lib.rs":    "pub mod secret;\npub struct Msg;\n",
		"crates/rainbowa-protocol/src/secret.rs": "pub struct Key;\n",
		"crates/app/Cargo.toml":                  "[package]\nname = \"app\"\nversion = \"0.1.0\"\n\n[dependencies]\nrainbowa-protocol = { path = \"../rainbowa-protocol\" }\n",
		"crates/app/src/lib.rs":                  "use rainbowa_protocol::Msg;\nuse rainbowa_protocol::secret::Key;\n",
	}
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(c), 0o644)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}

	vs := deps04{}.Check(s)
	if len(vs) != 1 {
		t.Fatalf("期望仅私有子模块报 1 条 deps.04，实际 %d 条：%+v", len(vs), vs)
	}
	if vs[0].File != "crates/app/src/lib.rs" || vs[0].Line != 2 || !strings.Contains(vs[0].Msg, "rainbowa_protocol::secret::Key") {
		t.Fatalf("违规位置或内容不符：%+v", vs[0])
	}

	pub := []string{"crates/rainbowa-protocol/src/lib.rs"}
	if !publicDir(s, pub, "crates/rainbowa-protocol/src/lib.rs") {
		t.Error("Public 内的精确文件路径应通过")
	}
	if publicDir(s, pub, "crates/rainbowa-protocol/src/secret.rs") {
		t.Error("同目录下不在 Public 内的文件路径应拒绝")
	}
	if !publicDir(s, pub, "crates/rainbowa-protocol/src") {
		t.Error("包含 Public 文件的目录目标应通过")
	}
	if publicDir(s, pub, "crates/app/src") {
		t.Error("不包含 Public 文件的目录目标应拒绝")
	}
	if publicDir(s, pub, "crates/rainbowa-protocol/src/missing.rs") {
		t.Error("不存在的文件目标应拒绝")
	}
}
