package version

import "testing"

func TestCompare_IF_089(t *testing.T) {
	cases := []struct {
		a, b   string
		want   int
		wantOK bool
	}{
		{"0.9.0", "0.10.0", -1, true},
		{"0.10.0", "0.9.0", 1, true},
		{"1.0.0", "0.99.99", 1, true},
		{"0.23.0", "0.23.0", 0, true},
		{"v0.23.1", "0.23.0", 1, true},
		{"0.23.0", "v0.23.1", -1, true},
		{"v1.2.3", "v1.2.3", 0, true},
		{"dev", "0.23.0", 0, false},
		{"0.23.0", "dev", 0, false},
		{"0.23.0-dirty", "0.23.0", 0, false},
		{"d368ca657241", "0.23.0", 0, false},
		{"1.2", "1.2.0", 0, false},
		{"", "0.1.0", 0, false},
	}
	for _, tc := range cases {
		got, ok := Compare(tc.a, tc.b)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("Compare(%q, %q) = (%d, %v), want (%d, %v)", tc.a, tc.b, got, ok, tc.want, tc.wantOK)
		}
	}
}
