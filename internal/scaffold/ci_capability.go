package scaffold

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/version"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// VerifiedCIBuilds 仅在构建时登记已核实提供集成命令的固定版本与证据版本。
// 格式为逗号分隔的 版本:证据版本，未登记任何发行版时保持空值。
// 运行时不从工作区、命令参数或环境变量读取。
var VerifiedCIBuilds string

func validateCITarget(cfg *workspace.Config, opt InitOptions, builds string) error {
	if opt.SelfHosted {
		return nil
	}
	pin := opt.pin()
	if !version.Release(pin) {
		return &VersionError{Version: pin}
	}
	if opt.Mode == "product" || cfg == nil || cfg.IsProductMode() || len(cfg.Languages) == 0 {
		return nil
	}
	reason := "未确认支持 check integration"
	if pin == "0.25.2" {
		reason = "缺少 check integration"
	}
	var compatible []string
	for _, item := range strings.Split(builds, ",") {
		v, format, ok := strings.Cut(item, ":")
		if !ok || !version.Release(v) || v == "0.25.2" {
			continue
		}
		if format != strconv.Itoa(workspace.IntegrationVersion) {
			if v == pin {
				reason = "check integration 证据格式不兼容"
			}
			continue
		}
		if v == pin {
			return nil
		}
		compatible = append(compatible, v)
	}
	hint := "尚无已验证的兼容发行版，请等待发布后用 --ci-version 指定"
	if len(compatible) > 0 {
		hint = "请用 --ci-version 指定已验证的版本 " + strings.Join(compatible, "、")
	}
	return &VersionError{Version: pin, detail: fmt.Sprintf("CI 目标 %s %s（需要证据 v%d），%s", pin, reason, workspace.IntegrationVersion, hint)}
}
