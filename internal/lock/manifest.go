package lock

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	ManifestFile          = ".harness/manifest.json"
	ManifestSchemaVersion = 1
)

type ManagedFile struct {
	Tier       string   `json:"tier"`
	SHA256     string   `json:"sha256"`
	OwnedHooks []string `json:"ownedHooks,omitempty"`
}
type Manifest struct {
	SchemaVersion     int                    `json:"schemaVersion"`
	HarnessVersion    string                 `json:"harnessVersion"`
	MinHarnessVersion string                 `json:"minHarnessVersion"`
	Mode              string                 `json:"mode,omitempty"`
	Agents            []string               `json:"agents"`
	CI                string                 `json:"ci,omitempty"`
	LockVersion       int                    `json:"lockVersion"`
	LastUpgradeCommit string                 `json:"lastUpgradeCommit,omitempty"`
	Managed           map[string]ManagedFile `json:"managed"`
}

func HashContent(b []byte) string { return digest(endings.Replace(string(b))) }

func unique(values []string) []string {
	out := make([]string, 0, len(values))
	for _, s := range values {
		if v := strings.TrimSpace(s); v != "" {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// harness:IF-088
func ReadManifest(path string) (*Manifest, error) {
	raw, e := metadata(path, "升级清单")
	if raw == nil {
		return nil, e
	}
	m := new(Manifest)
	if e = json.Unmarshal(raw, m); e != nil {
		return nil, fmt.Errorf("解析升级清单 %s：%w", path, e)
	}
	m.SchemaVersion = cmp.Or(m.SchemaVersion, ManifestSchemaVersion)
	m.Managed = present(m.Managed)
	if m.Agents == nil {
		m.Agents = []string{}
	}
	return m, nil
}
func (m *Manifest) WriteManifest(path string) error {
	if m == nil {
		return errors.New("升级清单对象为空")
	}
	v := *m
	v.SchemaVersion = cmp.Or(v.SchemaVersion, ManifestSchemaVersion)
	for _, p := range []*string{&v.HarnessVersion, &v.MinHarnessVersion, &v.Mode, &v.CI, &v.LastUpgradeCommit} {
		*p = strings.TrimSpace(*p)
	}
	v.Agents = unique(v.Agents)
	v.Managed = map[string]ManagedFile{}
	for name, f := range m.Managed {
		if key := clean(name); key != "" {
			v.Managed[key] = ManagedFile{cmp.Or(strings.TrimSpace(f.Tier), "managed"), strings.TrimSpace(f.SHA256), unique(f.OwnedHooks)}
		}
	}
	return storeMeta(path, v)
}
