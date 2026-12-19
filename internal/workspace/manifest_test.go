package workspace

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
)

func TestVersionCompat_IF_090(t *testing.T) {
	// 无清单时放行
	if err := CheckManifestCompat(nil, "0.22.0"); err != nil {
		t.Fatalf("nil manifest should pass: %v", err)
	}
	dir := t.TempDir()
	if err := CheckVersionCompat(dir); err != nil {
		t.Fatalf("missing manifest on disk should pass: %v", err)
	}

	// schemaVersion 超前始终 Fail-Closed（含 dev 版本）
	futureSchema := &lock.Manifest{
		SchemaVersion:     lock.ManifestSchemaVersion + 1,
		HarnessVersion:    "1.0.0",
		MinHarnessVersion: "1.0.0",
	}
	err := CheckManifestCompat(futureSchema, "dev")
	var skew *VersionSkewError
	if !errors.As(err, &skew) || !strings.Contains(err.Error(), "schemaVersion") || !strings.Contains(err.Error(), "brew upgrade harness") {
		t.Fatalf("expected VersionSkewError for future schemaVersion, got: %v", err)
	}

	// 旧发布版拦截，同版本与新版本放行
	m := &lock.Manifest{
		SchemaVersion:     lock.ManifestSchemaVersion,
		HarnessVersion:    "0.23.0",
		MinHarnessVersion: "0.23.0",
		Agents:            []string{"claudecode"},
		Managed:           map[string]lock.ManagedFile{},
	}
	err = CheckManifestCompat(m, "0.22.9")
	if !errors.As(err, &skew) || skew.Required != "0.23.0" || skew.Current != "0.22.9" || !strings.Contains(err.Error(), "0.23.0") {
		t.Fatalf("expected VersionSkewError for older binary, got: %v", err)
	}
	if err := CheckManifestCompat(m, "0.23.0"); err != nil {
		t.Fatalf("equal version should pass: %v", err)
	}
	if err := CheckManifestCompat(m, "0.24.0"); err != nil {
		t.Fatalf("newer version should pass: %v", err)
	}
	if err := CheckManifestCompat(&lock.Manifest{SchemaVersion: 1}, ""); err != nil {
		t.Fatalf("empty minHarnessVersion should pass: %v", err)
	}

	// 写盘后经 CheckVersionCompatFor 与 Load 验证
	if err := m.WriteManifest(filepath.Join(dir, filepath.FromSlash(ManifestFile))); err != nil {
		t.Fatal(err)
	}
	if err := CheckVersionCompatFor(dir, "0.22.0"); !errors.As(err, &skew) {
		t.Fatalf("CheckVersionCompatFor older binary should fail: %v", err)
	}
	if err := CheckVersionCompatFor(dir, "0.23.0"); err != nil {
		t.Fatalf("CheckVersionCompatFor equal version should pass: %v", err)
	}
	snap, err := Load(dir, LoadOptions{})
	if err != nil {
		t.Fatalf("Load valid manifest failed: %v", err)
	}
	if snap.Manifest == nil || snap.Manifest.HarnessVersion != "0.23.0" {
		t.Fatalf("expected Snapshot.Manifest loaded, got %+v", snap.Manifest)
	}

	// 写入高 schemaVersion 后 Load 立即 Fail-Closed
	if err := futureSchema.WriteManifest(filepath.Join(dir, filepath.FromSlash(ManifestFile))); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir, LoadOptions{}); !errors.As(err, &skew) {
		t.Fatalf("Load should fail-closed on unsupported schemaVersion, got: %v", err)
	}

	// 损坏 JSON 报错
	write(t, dir, ManifestFile, "{broken")
	if err := CheckVersionCompatFor(dir, "0.23.0"); err == nil {
		t.Fatal("expected error on corrupt manifest JSON")
	}
	if _, err := Load(dir, LoadOptions{}); err == nil {
		t.Fatal("Load should fail on corrupt manifest JSON")
	}

	// Release 25: UpgradeHint 仅在兼容且 B > P 时返回单行温和提示（AC-091-1）
	if hint := UpgradeHint(m, "0.25.0"); !strings.Contains(hint, "0.25.0") || !strings.Contains(hint, "0.23.0") || !strings.Contains(hint, "harness upgrade --dry-run") {
		t.Fatalf("expected gentle upgrade hint for B > P, got %q", hint)
	}
	for _, tc := range []struct {
		m   *lock.Manifest
		ver string
	}{
		{nil, "0.25.0"},
		{m, "0.23.0"},
		{m, "0.22.0"},
		{m, "dev"},
		{futureSchema, "2.0.0"},
		{&lock.Manifest{SchemaVersion: 1}, "0.25.0"},
	} {
		if got := UpgradeHint(tc.m, tc.ver); got != "" {
			t.Errorf("UpgradeHint(%+v, %q) expected empty, got %q", tc.m, tc.ver, got)
		}
	}
}
