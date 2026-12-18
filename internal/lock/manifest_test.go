package lock

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManifest_IF_088(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ManifestFile)

	// 缺失文件返回 nil, nil
	got, err := ReadManifest(path)
	if err != nil {
		t.Fatalf("missing manifest should not error: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil manifest when absent, got %+v", got)
	}

	// CRLF 与 LF 与 CR 规范化哈希一致，但保留空行与行尾空白差异
	lf := []byte("line1\n\nline2  \n")
	crlf := []byte("line1\r\n\r\nline2  \r\n")
	cr := []byte("line1\r\rline2  \r")
	hLF := HashContent(lf)
	if !strings.HasPrefix(hLF, "sha256:") || len(hLF) != len("sha256:")+64 {
		t.Fatalf("unexpected hash format: %q", hLF)
	}
	if hLF != HashContent(crlf) || hLF != HashContent(cr) {
		t.Fatalf("CRLF/CR/LF hash mismatch: lf=%s crlf=%s cr=%s", hLF, HashContent(crlf), HashContent(cr))
	}
	if hLF == HashContent([]byte("line1\nline2\n")) {
		t.Fatalf("HashContent must preserve blank-line and trailing-space differences")
	}

	// 确定性写出与读回
	m1 := &Manifest{
		HarnessVersion:    "0.23.0",
		MinHarnessVersion: "0.23.0",
		Agents:            []string{"claudecode", "agy", "claudecode"},
		CI:                "github",
		LockVersion:       SlimVersion,
		LastUpgradeCommit: "abc123",
		Managed: map[string]ManagedFile{
			".github/workflows/harness.yml":     {SHA256: hLF},
			".agents/skills/architect/SKILL.md": {Tier: "managed", SHA256: HashContent([]byte("skill\n"))},
		},
	}
	if err := m1.WriteManifest(path); err != nil {
		t.Fatalf("WriteManifest failed: %v", err)
	}
	raw1, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read written manifest: %v", err)
	}
	if !bytes.HasSuffix(raw1, []byte("\n")) {
		t.Fatalf("manifest must end with newline")
	}

	// 不同输入顺序二次写出逐字节一致
	m2 := &Manifest{
		SchemaVersion:     ManifestSchemaVersion,
		HarnessVersion:    "0.23.0",
		MinHarnessVersion: "0.23.0",
		Agents:            []string{"agy", "claudecode"},
		CI:                "github",
		LockVersion:       SlimVersion,
		LastUpgradeCommit: "abc123",
		Managed: map[string]ManagedFile{
			".agents/skills/architect/SKILL.md": {Tier: "managed", SHA256: HashContent([]byte("skill\n"))},
			".github/workflows/harness.yml":     {Tier: "managed", SHA256: hLF},
		},
	}
	path2 := filepath.Join(dir, "manifest2.json")
	if err := m2.WriteManifest(path2); err != nil {
		t.Fatalf("WriteManifest 2 failed: %v", err)
	}
	raw2, err := os.ReadFile(path2)
	if err != nil {
		t.Fatalf("read written manifest 2: %v", err)
	}
	if !bytes.Equal(raw1, raw2) {
		t.Fatalf("non-deterministic manifest output:\n%s\n---\n%s", raw1, raw2)
	}

	loaded, err := ReadManifest(path)
	if err != nil {
		t.Fatalf("ReadManifest failed: %v", err)
	}
	if loaded.SchemaVersion != ManifestSchemaVersion || loaded.HarnessVersion != "0.23.0" || loaded.MinHarnessVersion != "0.23.0" {
		t.Fatalf("unexpected loaded metadata: %+v", loaded)
	}
	if len(loaded.Agents) != 2 || loaded.Agents[0] != "agy" || loaded.Agents[1] != "claudecode" {
		t.Fatalf("expected sorted deduped agents, got %v", loaded.Agents)
	}
	if loaded.Managed[".github/workflows/harness.yml"].Tier != "managed" || loaded.Managed[".github/workflows/harness.yml"].SHA256 != hLF {
		t.Fatalf("unexpected managed entry: %+v", loaded.Managed[".github/workflows/harness.yml"])
	}

	// 损坏 JSON 报错
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadManifest(bad); err == nil {
		t.Fatalf("expected error on corrupt manifest JSON")
	}

	// 空对象填充默认 SchemaVersion / Agents / Managed
	emptyJSON := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(emptyJSON, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	emptyLoaded, err := ReadManifest(emptyJSON)
	if err != nil {
		t.Fatalf("ReadManifest empty json failed: %v", err)
	}
	if emptyLoaded.SchemaVersion != ManifestSchemaVersion || emptyLoaded.Agents == nil || emptyLoaded.Managed == nil {
		t.Fatalf("expected defaults populated: %+v", emptyLoaded)
	}

	// 读取目录报错、父路径是普通文件返回 nil
	if _, err := ReadManifest(dir); err == nil {
		t.Fatalf("expected error when reading directory as manifest")
	}
	if got, err := ReadManifest(filepath.Join(emptyJSON, "manifest.json")); err != nil || got != nil {
		t.Fatalf("expected nil, nil when parent is regular file, got %v %v", got, err)
	}

	// 空路径键忽略、nil receiver 与非法路径写失败
	mSkip := &Manifest{
		HarnessVersion: "0.23.0",
		Managed:        map[string]ManagedFile{"  ": {SHA256: hLF}},
	}
	skipPath := filepath.Join(dir, "skip.json")
	if err := mSkip.WriteManifest(skipPath); err != nil {
		t.Fatalf("WriteManifest skip empty key failed: %v", err)
	}
	skipLoaded, err := ReadManifest(skipPath)
	if err != nil || len(skipLoaded.Managed) != 0 {
		t.Fatalf("expected empty managed map, got %+v err=%v", skipLoaded, err)
	}
	if err := mSkip.WriteManifest(filepath.Join(emptyJSON, "sub", "manifest.json")); err == nil {
		t.Fatalf("expected mkdir error when parent is file")
	}
	var nilM *Manifest
	if err := nilM.WriteManifest(path); err == nil {
		t.Fatalf("expected error on nil receiver WriteManifest")
	}
}
