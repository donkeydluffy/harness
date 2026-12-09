package swift

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var (
	pkgURLRe = regexp.MustCompile(`\burl\s*:\s*"([^"]+)"`)
	pkgVerRe = regexp.MustCompile(`\b(?:from|exact|branch|revision)\s*:\s*"([^"]+)"`)
)

// Manifests 返回 SwiftPM 清单文件名（IF-046，AC-062-6）。
func (Lang) Manifests() []string { return []string{"Package.swift"} }

// Ecosystems 返回 SwiftPM 生态名（IF-046）。
func (Lang) Ecosystems() []string { return []string{"swiftpm"} }

// Dependencies 提取 Package.swift 中的 .package(url: ...) 依赖，跳过 .package(path: ...)（AC-062-6）。
// 包名为去掉协议与 .git 后缀的仓库路径，如 github.com/apple/swift-argument-parser。
func (Lang) Dependencies(p string, src []byte) []spec.Dependency {
	if path.Base(p) != "Package.swift" {
		return nil
	}
	s := stripComments(src)
	var out []spec.Dependency
	for _, call := range findDotCalls(s, "package") {
		um := pkgURLRe.FindStringSubmatchIndex(call.body)
		if um == nil {
			continue // .package(path: ...) 等本地依赖不检查
		}
		rawURL := call.body[um[2]:um[3]]
		name := normalizeRepoURL(rawURL)
		if name == "" {
			continue
		}
		ver := ""
		if vm := pkgVerRe.FindStringSubmatch(call.body); vm != nil {
			ver = vm[1]
		}
		line := call.line + strings.Count(call.body[:um[0]], "\n")
		out = append(out, spec.Dependency{
			Ecosystem: "swiftpm",
			Name:      name,
			Version:   ver,
			Line:      line,
		})
	}
	return out
}

func normalizeRepoURL(raw string) string {
	s := strings.TrimSpace(raw)
	for _, pre := range []string{"https://", "http://", "ssh://", "git://"} {
		s = strings.TrimPrefix(s, pre)
	}
	if strings.HasPrefix(s, "git@") {
		s = strings.TrimPrefix(s, "git@")
		s = strings.Replace(s, ":", "/", 1)
	}
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, ".git")
	return s
}

// lsRemote 可在测试中替换；默认调用系统 git ls-remote 校验 SwiftPM 仓库是否存在。
var lsRemote = defaultLsRemote

func defaultLsRemote(ctx context.Context, url string) (exists bool, err error) {
	cmd := exec.CommandContext(ctx, "git", "-c", "credential.helper=", "ls-remote", "--heads", url)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err = cmd.Run()
	if err == nil {
		return true, nil
	}
	msg := strings.ToLower(stderr.String())
	for _, notFound := range []string{
		"repository not found",
		"not found",
		"could not read username",
		"authentication failed",
		"does not appear to be a git repository",
	} {
		if strings.Contains(msg, notFound) {
			return false, nil
		}
	}
	return false, fmt.Errorf("git ls-remote %s 失败（%v）：%s", url, err, strings.TrimSpace(stderr.String()))
}

// Lookup 用 git ls-remote 校验 SwiftPM 仓库是否存在；冷却期记为不适用（FirstPublished 为零值，AC-062-6）。
func (Lang) Lookup(ctx context.Context, _ spec.Fetch, ecosystem, name string) (spec.PackageInfo, error) {
	if ecosystem != "swiftpm" {
		return spec.PackageInfo{}, fmt.Errorf("swift 不支持生态 %s", ecosystem)
	}
	url := name
	if !strings.Contains(url, "://") {
		url = "https://" + url
	}
	ok, err := lsRemote(ctx, url)
	if err != nil {
		return spec.PackageInfo{}, err
	}
	return spec.PackageInfo{Exists: ok}, nil
}
