package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCollectHelp_IF_038(t *testing.T) {
	for _, flag := range []string{"help", "--help", "-h"} {
		var out, errs bytes.Buffer
		if code := Main([]string{flag}, &out, &errs); code != ExitOK {
			t.Fatal(code, errs.String())
		}
		for _, key := range []string{"check integration|lint|unit [--lang <语言>]", "check collect [--json]", "harness check collect --json", "HARNESS_SHARD_ID", "HARNESS_SHARD_ROOT", ".harness/session/shards/harness-reports-<语言>/", "干净检出", "不重跑测试", "harness check smoke", "重跑分片"} {
			if !strings.Contains(out.String(), key) {
				t.Errorf("%s 缺少 %q", flag, key)
			}
		}
	}
}

func TestCollectOptions_IF_038(t *testing.T) {
	t.Setenv("HARNESS_SHARD_ID", "")
	for _, args := range [][]string{{"collect"}, {"collect", "--json"}, {"collect", "--lang", "go"}, {"collect", "--lang=go", "--json"}} {
		var out, errs bytes.Buffer
		code := check(t.TempDir(), args, &out, &errs)
		if len(args) > 2 {
			if code != ExitInternal || !strings.Contains(errs.String(), "collect 不支持 --lang") {
				t.Fatal(args, code, errs.String())
			}
		} else if code != ExitViolated || !strings.Contains(out.String(), "HARNESS_SHARD_ID") || len(args) == 2 && !json.Valid(out.Bytes()) {
			t.Fatal(args, code, out.String(), errs.String())
		}
	}
}
