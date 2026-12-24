package scaffold

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestCICapabilities_IF_020(t *testing.T) {
	for _, tc := range []struct {
		pin           string
		self, product bool
		want          string
	}{
		{"0.25.2", false, false, "check integration"},
		{"999.99.99", false, false, "未确认"},
		{"dev", false, false, "--ci-version"},
		{"900.1.0", false, false, "证据"},
		{"900.2.0", false, false, ""},
		{"0.25.2", false, true, ""},
		{"dev", true, false, ""},
	} {
		opt := InitOptions{CIVersion: tc.pin, SelfHosted: tc.self}
		cfg := &workspace.Config{Languages: []string{"go"}}
		if tc.product {
			cfg.Mode = "product"
		}
		err := validateCITarget(cfg, opt, "900.1.0:1,900.2.0:2")
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), tc.pin)) {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}
