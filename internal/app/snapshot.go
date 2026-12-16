package app

import (
	"os"
	"path/filepath"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// InterfacesFile 是接口快照文件的路径。
const InterfacesFile = workspace.InterfacesFile

// Snapshot 从源码锚点提取接口签名（IF-035），写入接口快照文件 docs/architecture/interfaces.txt（AC-018-1）；
// 当项目存在 docs/architecture/events.md 或源码含 harness:EVT-n 锚点时，按需写出独立事件快照 docs/architecture/events.txt（AC-072-4，ADR-044）。
//
// harness:IF-039
func Snapshot(root string) error {
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return err
	}
	p := filepath.Join(root, filepath.FromSlash(workspace.InterfacesFile))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, workspace.FormatInterfaces(s.ExtractInterfaces()), 0o644); err != nil {
		return err
	}
	if s.EventsDoc() != nil || len(s.EventAnchors()) > 0 {
		ep := filepath.Join(root, filepath.FromSlash(workspace.EventsFile))
		if err := os.MkdirAll(filepath.Dir(ep), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(ep, workspace.FormatEvents(s.ExtractEvents()), 0o644); err != nil {
			return err
		}
	}
	return nil
}
