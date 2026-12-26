package lock

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	File          = "harness.lock"
	RemovedPrefix = "removed:"
	UnitVersion   = 2
)

type Lock struct {
	Version   int                        `json:"version"`
	Items     map[string]string          `json:"items"`
	Units     map[string]UnitApproval    `json:"units,omitempty"`
	Legacy    []Approval                 `json:"approvals,omitempty"`
	Audit     map[string]json.RawMessage `json:"audit"`
	Deps      map[string]DepAudit        `json:"deps,omitempty"`
	Contracts map[string]ContractLock    `json:"contracts,omitempty"`
}
type Approval struct {
	Artifact string    `json:"artifact"`
	Hash     string    `json:"hash"`
	By       string    `json:"by"`
	At       time.Time `json:"at"`
}
type UnitApproval struct {
	Hash     string            `json:"hash"`
	Text     string            `json:"text"`
	By       string            `json:"by"`
	At       time.Time         `json:"at"`
	Upstream map[string]string `json:"upstream"`
	Source   string            `json:"source,omitempty"`
}

type DepAudit struct {
	Exists         bool      `json:"exists"`
	FirstPublished time.Time `json:"firstPublished,omitzero"`
	OK             bool      `json:"ok"`
	Reason         string    `json:"reason,omitempty"`
	At             time.Time `json:"at"`
}

var endings = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// harness:IF-005
func Normalize(text string) string {
	var out strings.Builder
	gap := ""
	for line := range strings.SplitSeq(endings.Replace(text), "\n") {
		part := strings.TrimRight(line, " \t")
		if part != "" {
			out.WriteString(gap)
			out.WriteString(part)
			gap = "\n"
		} else if out.Len() > 0 {
			gap = "\n\n"
		}
	}
	return out.String()
}
func digest(s string) string  { return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(s))) }
func Hash(text string) string { return digest(Normalize(text)) }

func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
func (l *Lock) ByUnit() bool { return l.Version >= UnitVersion }
func present[T any](m map[string]T) map[string]T {
	if m == nil {
		return make(map[string]T)
	}
	return m
}
func (l *Lock) defaults() *Lock {
	l.Items = present(l.Items)
	l.Audit = present(l.Audit)
	if l.ByUnit() {
		l.Units = present(l.Units)
	}
	if l.Legacy == nil {
		l.Legacy = []Approval{}
	}
	return l
}
func New() *Lock { return (&Lock{Version: UnitVersion}).defaults() }
func parseMain(path string, b []byte) (*Lock, error) {
	value := New()
	value.Version = 1
	if b != nil {
		if e := json.Unmarshal(b, value); e != nil {
			return nil, fmt.Errorf("解析锁文件 %s：%w", path, e)
		}
	}
	return value.defaults(), nil
}

// harness:IF-006
func Read(path string) (*Lock, error) {
	data, e := readSingle(filepath.Dir(path), path)
	if e != nil {
		return nil, fmt.Errorf("读取锁文件 %s：%w", path, e)
	}
	return parseMain(path, data)
}
func canonical(value any) ([]byte, error) {
	raw, e := json.Marshal(value)
	if e != nil {
		return nil, e
	}
	var tree map[string]any
	input := json.NewDecoder(bytes.NewReader(raw))
	input.UseNumber()
	if e = input.Decode(&tree); e != nil {
		return nil, e
	}
	var buffer bytes.Buffer
	output := json.NewEncoder(&buffer)
	output.SetEscapeHTML(false)
	output.SetIndent("", "  ")
	e = output.Encode(tree)
	return buffer.Bytes(), e
}
func (l *Lock) Marshal() ([]byte, error) { return canonical(l) }
func (l *Lock) Write(path string) error {
	raw, e := l.Marshal()
	if e != nil {
		return e
	}
	return os.WriteFile(path, raw, 0644)
}

func save(path string, data []byte) error {
	if e := os.MkdirAll(filepath.Dir(path), 0755); e != nil {
		return e
	}
	return os.WriteFile(path, data, 0644)
}

func (l *Lock) Approved(artifact, currentHash string) bool {
	for i := len(l.Legacy) - 1; i >= 0; i-- {
		if l.Legacy[i].Artifact == artifact {
			return l.Legacy[i].Hash == currentHash
		}
	}
	return false
}

func (l *Lock) LastApproval(artifact string) *Approval {
	for i := len(l.Legacy) - 1; i >= 0; i-- {
		if l.Legacy[i].Artifact == artifact {
			return &l.Legacy[i]
		}
	}
	return nil
}
