package gate

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// 快照目录只记录用于匹配的摘要，避免保存可能包含凭据的原始命令。
type commandOwner struct {
	Session, Call, Context, Command string
}

func ownerOf(r Request) commandOwner {
	key := func(parts ...string) string { b, _ := json.Marshal(parts); return fmt.Sprintf("%x", sha256.Sum256(b)) }
	o := commandOwner{Session: key(r.SessionID), Command: key(r.Command), Context: key(r.Command, r.Cwd)}
	if r.CallID != "" {
		o.Call = key(r.CallID)
	}
	return o
}

func commandSnapshot(root string, r Request) (string, error) {
	dir := filepath.Join(root, ".harness", "snap")
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	want := ownerOf(r)
	var match string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name(), "owner.json"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		var got commandOwner
		if err := json.Unmarshal(b, &got); err != nil {
			return "", err
		}
		if want.Session != got.Session {
			continue
		}
		if want.Call != "" {
			if want.Call != got.Call {
				continue
			}
			if want.Command != got.Command {
				return "", fmt.Errorf("调用编号对应的原命令不一致，保留快照")
			}
		} else if want.Context != got.Context {
			continue
		}
		if match != "" {
			return "", fmt.Errorf("同一会话有多个匹配的命令，保留快照，请核对调用编号")
		}
		match = e.Name()
	}
	return match, nil
}

// BeforeCommand 由应用在快照互斥内调用。重复前置事件不能覆盖较早的基线。
func BeforeCommand(root string, r Request) error {
	if r.CallID != "" {
		if name, err := commandSnapshot(root, r); err != nil || name != "" {
			return err
		}
	}
	base := filepath.Join(root, ".harness", "snap")
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	name := r.SessionID
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		name = "command"
	}
	dir := filepath.Join(base, name)
	if err := os.Mkdir(dir, 0700); os.IsExist(err) {
		dir, err = os.MkdirTemp(base, "command-")
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if err := capture(root, dir); err != nil {
		os.RemoveAll(dir)
		return err
	}
	b, _ := json.Marshal(ownerOf(r))
	if err := os.WriteFile(filepath.Join(dir, "owner.json"), b, 0600); err != nil {
		os.RemoveAll(dir)
		return err
	}
	return nil
}

// AfterCommand 消费一次原登记，重复、迟到和没有登记的后置事件不恢复文件。
func AfterCommand(root string, r Request, allowed func(string) bool) ([]Change, error) {
	name, err := commandSnapshot(root, r)
	if err != nil || name == "" {
		return nil, err
	}
	return After(root, name, allowed)
}
