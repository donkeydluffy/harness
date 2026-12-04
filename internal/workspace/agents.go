package workspace

import (
	"sort"
	"sync"
)

// AgentFiles 是一种编程代理写入项目的文件：hook 配置与 skill 目录（ADR-027）。
//
// harness:IF-052
type AgentFiles struct {
	Name       string // 适配器名称，如 claudecode
	HookConfig string // hook 配置文件的仓库相对路径，如 .codex/hooks.json
	SkillDir   string // skill 目录的仓库相对路径，如 .agents/skills；多个代理可共用
}

var (
	agentsMu sync.RWMutex
	agents   []AgentFiles
)

// RegisterAgent 登记代理文件；名称重复时 panic。适配器注册时调用（IF-019）。
func RegisterAgent(a AgentFiles) {
	agentsMu.Lock()
	defer agentsMu.Unlock()
	for _, x := range agents {
		if x.Name == a.Name {
			panic("workspace: 代理文件重复登记 " + a.Name)
		}
	}
	agents = append(agents, a)
}

// Agents 返回已登记的代理文件，按名称排序。门禁的保护文件、生成文件豁免、受检 Markdown、init 与 cfg.02 从这里取路径。
func Agents() []AgentFiles {
	agentsMu.RLock()
	defer agentsMu.RUnlock()
	out := append([]AgentFiles(nil), agents...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
