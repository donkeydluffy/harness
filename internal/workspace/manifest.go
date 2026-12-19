package workspace

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/version"
)

// ManifestFile 复用导出受保护升级清单文件路径常量，供门禁与升级模块使用（IF-090，ADR-054）。
const ManifestFile = lock.ManifestFile

// VersionSkewError 表示当前运行二进制版本低于项目升级清单要求，或不支持清单 schemaVersion（IF-090，AC-089-4）。
type VersionSkewError struct {
	Current   string
	Required  string
	Schema    int
	MaxSchema int
}

func (e *VersionSkewError) Error() string {
	if e.Schema > e.MaxSchema && e.MaxSchema > 0 {
		return fmt.Sprintf("项目升级清单 schemaVersion=%d 高于当前 harness 二进制支持的最高版本 %d（当前二进制 %s），请先执行 brew upgrade harness 或从 GitHub Releases 升级后再操作",
			e.Schema, e.MaxSchema, e.Current)
	}
	return fmt.Sprintf("本项目要求 harness >= %s（当前二进制 %s），请先执行 brew upgrade harness 或从 GitHub Releases 升级后再操作",
		e.Required, e.Current)
}

// CheckManifestCompat 校验已加载升级清单与运行版本 currentVer 的兼容性（IF-090，AC-089-4）：
// 1) m 为 nil 时放行（兼容尚未生成升级清单的老项目）；
// 2) m.SchemaVersion > lock.ManifestSchemaVersion 时始终返回 *VersionSkewError（Fail-Closed）；
// 3) currentVer 与 m.MinHarnessVersion 均为合法发布版且 currentVer < m.MinHarnessVersion 时返回 *VersionSkewError。
//
// harness:IF-090
func CheckManifestCompat(m *lock.Manifest, currentVer string) error {
	if m == nil {
		return nil
	}
	cur := strings.TrimSpace(currentVer)
	if cur == "" {
		cur = version.Current()
	}
	if m.SchemaVersion > lock.ManifestSchemaVersion {
		return &VersionSkewError{
			Current:   cur,
			Required:  m.MinHarnessVersion,
			Schema:    m.SchemaVersion,
			MaxSchema: lock.ManifestSchemaVersion,
		}
	}
	req := strings.TrimSpace(m.MinHarnessVersion)
	if req == "" {
		return nil
	}
	if cmp, ok := version.Compare(cur, req); ok && cmp < 0 {
		return &VersionSkewError{
			Current:   cur,
			Required:  req,
			Schema:    m.SchemaVersion,
			MaxSchema: lock.ManifestSchemaVersion,
		}
	}
	return nil
}

// CheckVersionCompat 读取 root 下 .harness/manifest.json 并使用当前二进制版本（IF-037）执行 CheckManifestCompat（IF-090）。
func CheckVersionCompat(root string) error {
	return CheckVersionCompatFor(root, version.Current())
}

// CheckVersionCompatFor 读取 root 下 .harness/manifest.json 并使用指定运行版本执行 CheckManifestCompat（IF-090）。
func CheckVersionCompatFor(root, currentVer string) error {
	m, err := lock.ReadManifest(filepath.Join(root, filepath.FromSlash(ManifestFile)))
	if err != nil {
		return err
	}
	return CheckManifestCompat(m, currentVer)
}

// UpgradeHint 在本机发布版 currentVer 严格高于项目清单 m.HarnessVersion 且满足兼容约束时，
// 返回单行版本差异与 harness upgrade --dry-run 温和引导提示；
// 版本一致、无清单、存在兼容阻断或非发布开发版时返回空串（IF-090，AC-091-1，ADR-056）。
func UpgradeHint(m *lock.Manifest, currentVer string) string {
	if m == nil {
		return ""
	}
	cur := strings.TrimSpace(currentVer)
	if cur == "" {
		cur = version.Current()
	}
	if CheckManifestCompat(m, cur) != nil {
		return ""
	}
	proj := strings.TrimSpace(m.HarnessVersion)
	if proj == "" {
		return ""
	}
	if cmp, ok := version.Compare(cur, proj); ok && cmp > 0 {
		return fmt.Sprintf("提示：本机 harness %s 高于项目版本 %s，可运行 harness upgrade --dry-run 预览平滑升级", cur, proj)
	}
	return ""
}
