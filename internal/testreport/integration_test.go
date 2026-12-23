package testreport

import (
	"encoding/json"
	"strings"
	"testing"
)

func events(seq string) string {
	var b strings.Builder
	for _, v := range strings.Fields(seq) {
		p := strings.Split(v, ":")
		if len(p) == 2 {
			p = append(p, "")
		}
		_ = json.NewEncoder(&b).Encode(map[string]string{"Action": p[0], "Package": p[1], "Test": p[2]})
	}
	return b.String()
}

func TestStrictReport_IF_008(t *testing.T) {
	for _, raw := range []string{
		`<testsuites tests="1"><testsuite name="inner" failures="1"><testcase name="t"/></testsuite></testsuites>`,
		`<testsuite tests="0"><testcase name="T"/></testsuite>`,
		`<testsuite tests="-1"/>`, `<testsuite tests="x"/>`, `<testsuite/>` + "tail", `<testsuite><testcase name="x">`, `<bad/>`, `<testsuite><testcase/></testsuite>`,
		`<testsuite><testcase name="t"><error/><skipped/></testcase></testsuite>`,
		`<testsuite errors="0"><testcase name="t"><error/></testcase></testsuite>`,
		`<testsuite skipped="2"><testcase name="t"><skipped/></testcase></testsuite>`,
	} {
		if _, err := ParseIntegration("a.xml", strings.NewReader(raw)); err == nil || !strings.Contains(err.Error(), "a.xml") {
			t.Errorf("accepted %s: %v", raw, err)
		}
	}
	for _, seq := range []string{"pass:p:x", "start:p run:p:x", "start:p run:p:x pass:p", "start:p run:p:x fail:p:x pass:p", "start:p run:p:x pass:p:x pass:p:x pass:p", "start:p pass:p pass:p", "start:p run:p:x cont:p:x", "start:p run:p:x pause:p:x pass:p:x", "start:p start:p", "start:p garbage:p", "run:p:x", "start:", "start:p run:p:x run:p:x", "start:p pass:p:x pass:p", "start:p fail:p pass:p"} {
		if _, err := ParseIntegration("a.jsonl", strings.NewReader(events(seq))); err == nil || !strings.Contains(err.Error(), "a.jsonl") {
			t.Errorf("accepted %s: %v", seq, err)
		}
	}
}

func TestCompleteReport_IF_008(t *testing.T) {
	raw := `<testsuites tests="4" failures="1" errors="1" skipped="1"><testsuite name="a"><testcase name="x"/><testsuite name="b" tests="3"><testcase name="y"><failure/></testcase><testcase name="e"><error/></testcase><testcase name="s"><skipped/></testcase></testsuite></testsuite></testsuites><!-- end -->`
	out, err := ParseIntegration("a.xml", strings.NewReader(raw))
	if err != nil || len(out) != 4 || out[0].Suite != "a" || out[1].Status != Failed || out[2].Status != Failed || out[3].Status != Skipped {
		t.Fatal(out, err)
	}
	seq := "start:a start:b start:c run:a:x run:a:x/y pause:a:x/y run:b:x skip:b:x pass:b skip:c cont:a:x/y pass:a:x/y pass:a:x pass:a"
	out, err = ParseIntegration("a.json", strings.NewReader(events(seq)))
	if err != nil || len(out) != 3 || out[0].Status != Skipped || out[1].Name != "x/y" {
		t.Fatal(out, err)
	}
}

func TestStrictFailures_IF_008(t *testing.T) {
	for _, seq := range []string{"start:a run:a:x fail:a:x fail:a", "start:a fail:a"} {
		out, err := ParseIntegration("a.jsonl", strings.NewReader(events(seq)))
		if err != nil || len(out) != 1 || out[0].Status != Failed {
			t.Fatal(out, err)
		}
	}
	for _, path := range []string{"a.jsonl", "a.xml", "a.txt"} {
		if _, err := ParseIntegration(path, strings.NewReader("broken")); err == nil {
			t.Fatal(path)
		}
	}
	if _, err := ParseGoJSON(strings.NewReader(events("pass:p:x"))); err != nil {
		t.Fatal("legacy", err)
	}
}

func TestRepeatedRun_IF_008(t *testing.T) {
	for _, tc := range []struct {
		first, final string
		want         Status
	}{{"pass", "pass", Passed}, {"fail", "fail", Failed}, {"skip", "pass", Skipped}} {
		raw := events("start:p run:p:x " + tc.first + ":p:x run:p:x pass:p:x " + tc.final + ":p")
		out, err := ParseIntegration("go.jsonl", strings.NewReader(raw))
		if err != nil || len(out) != 2 || out[0].Status != tc.want || out[1].Status != Passed {
			t.Fatal(out, err)
		}
	}
	if _, err := ParseIntegration("go.jsonl", strings.NewReader(events("start:p run:p:x fail:p:x run:p:x pass:p:x pass:p"))); err == nil {
		t.Fatal("masked earlier failure")
	}
}
