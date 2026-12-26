package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

var injected string
var numeric = regexp.MustCompile(`^[0-9]+(\.[0-9]+){2}$`)

func Release(v string) bool { return numeric.MatchString(v) }

// harness:IF-037
func Current() string {
	b, _ := debug.ReadBuildInfo()
	return fromBuild(injected, b)
}

func fromBuild(injected string, info *debug.BuildInfo) string {
	if injected != "" {
		return strings.TrimPrefix(injected, "v")
	}
	if info != nil {
		if tag := info.Main.Version; tag != "" && tag != "(devel)" {
			tag = strings.TrimPrefix(tag, "v")
			if base, dirty := strings.CutSuffix(tag, "+dirty"); dirty {
				return base + "-dirty"
			}
			return tag
		}
		metadata := map[string]string{}
		for _, kv := range info.Settings {
			metadata[kv.Key] = kv.Value
		}
		if hash := metadata["vcs.revision"]; hash != "" {
			hash = hash[:min(len(hash), 12)]
			if metadata["vcs.modified"] == "true" {
				return hash + "-dirty"
			}
			return hash
		}
	}
	return "dev"
}
