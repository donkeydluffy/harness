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
	BaselineFile    = ".harness/baseline.json"
	BaselineVersion = 1
)

type ContractLock struct {
	Repo       string            `json:"repo"`
	Commit     string            `json:"commit"`
	Interfaces map[string]string `json:"interfaces,omitempty"`
	Events     map[string]string `json:"events,omitempty"`
}

type Baseline struct {
	Version int             `json:"version"`
	Entries []BaselineEntry `json:"entries"`
}
type BaselineEntry struct {
	Rule        string `json:"rule"`
	File        string `json:"file"`
	Message     string `json:"message"`
	Fingerprint string `json:"fingerprint"`
}

func AllowlistedBaselineRules() map[string]bool {
	return map[string]bool{"lint.01": true, "deps.03": true, "deps.04": true, "deps.05": true, "deps.06": true, "supp.01": true, "ui.01": true, "ui.02": true, "ui.03": true, "unit.03": true}
}
func Fingerprint(rule, file, message string) string {
	return digest(strings.Join([]string{strings.TrimSpace(rule), clean(file), Normalize(message)}, "\n"))
}
func (e *BaselineEntry) fill() {
	e.File = clean(e.File)
	if e.Fingerprint == "" {
		e.Fingerprint = Fingerprint(e.Rule, e.File, e.Message)
	}
}

// harness:IF-081
func ReadBaseline(path string) (*Baseline, error) {
	raw, e := metadata(path, "违规基线")
	if raw == nil {
		return nil, e
	}
	return ParseBaseline(raw)
}
func ParseBaseline(raw []byte) (*Baseline, error) {
	v := new(Baseline)
	if e := json.Unmarshal(raw, v); e != nil {
		return nil, fmt.Errorf("解析违规基线：%w", e)
	}
	v.Version = cmp.Or(v.Version, BaselineVersion)
	if v.Entries == nil {
		v.Entries = []BaselineEntry{}
	}
	for i := range v.Entries {
		v.Entries[i].fill()
	}
	return v, nil
}
func (b *Baseline) WriteBaseline(path string) error {
	if b == nil {
		return errors.New("违规基线对象为空")
	}
	v := Baseline{cmp.Or(b.Version, BaselineVersion), []BaselineEntry{}}
	seen := map[string]bool{}
	for _, row := range b.Entries {
		row.Message = Normalize(row.Message)
		row.Rule = strings.TrimSpace(row.Rule)
		row.fill()
		key := row.Rule + "\x00" + row.Fingerprint
		if !seen[key] {
			v.Entries = append(v.Entries, row)
			seen[key] = true
		}
	}
	slices.SortFunc(v.Entries, func(a, b BaselineEntry) int {
		return cmp.Or(cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.File, b.File), cmp.Compare(a.Fingerprint, b.Fingerprint))
	})
	return storeMeta(path, v)
}
