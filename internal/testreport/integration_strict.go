package testreport

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// ParseIntegration 只用于集成证据。完整的失败结果仍交给调用方作失败诊断。
func ParseIntegration(path string, r io.Reader) ([]TestCase, error) {
	var out []TestCase
	var err error
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xml":
		out, err = strictXML(r)
	case ".json", ".jsonl":
		out, err = strictGo(r)
	default:
		err = fmt.Errorf("不支持的测试报告格式")
	}
	if err != nil {
		return nil, fmt.Errorf("%s：%w", path, err)
	}
	return out, nil
}

type countedSuite struct {
	XMLName  xml.Name
	Name     string         `xml:"name,attr"`
	Tests    *int           `xml:"tests,attr"`
	Failures *int           `xml:"failures,attr"`
	Errors   *int           `xml:"errors,attr"`
	Skipped  *int           `xml:"skipped,attr"`
	Cases    []junitCase    `xml:"testcase"`
	Suites   []countedSuite `xml:"testsuite"`
	Groups   []countedSuite `xml:"testsuites"`
}

type counts [4]int

func (s *countedSuite) collect(out *[]TestCase) (counts, error) {
	var actual counts
	name := s.Name
	if name == "" {
		name = s.XMLName.Local
	}
	for _, c := range s.Cases {
		tc := TestCase{Name: c.Name, Suite: c.Classname, File: c.File, Status: Passed}
		if tc.Suite == "" {
			tc.Suite = s.Name
		}
		if strings.TrimSpace(c.Name) == "" {
			return actual, fmt.Errorf("JUnit 套件 %s 缺少测试名", name)
		}
		actual[0]++
		for i, present := range []bool{c.Failure != nil, c.Error != nil, c.Skipped != nil} {
			if !present {
				continue
			}
			if tc.Status != Passed {
				return actual, fmt.Errorf("JUnit 套件 %s 用例 %s 结果冲突", name, c.Name)
			}
			actual[i+1]++
			tc.Status = Failed
			if i == 2 {
				tc.Status = Skipped
			}
		}
		*out = append(*out, tc)
	}
	for _, child := range append(s.Suites, s.Groups...) {
		sub, err := child.collect(out)
		if err != nil {
			return actual, err
		}
		for i, n := range sub {
			actual[i] += n
		}
	}
	for i, want := range []*int{s.Tests, s.Failures, s.Errors, s.Skipped} {
		if want != nil && *want != actual[i] {
			field := []string{"tests", "failures", "errors", "skipped"}[i]
			return actual, fmt.Errorf("JUnit 套件 %s 的 %s 计数不匹配：声明 %d，实际 %d", name, field, *want, actual[i])
		}
	}
	return actual, nil
}

func strictXML(r io.Reader) ([]TestCase, error) {
	var out []TestCase
	dec := xml.NewDecoder(r)
	seen := false
	for {
		tok, err := dec.Token()
		if err == io.EOF && seen {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		switch v := tok.(type) {
		case xml.StartElement:
			if seen || v.Name.Local != "testsuite" && v.Name.Local != "testsuites" {
				return nil, fmt.Errorf("JUnit 非法根元素 %s", v.Name.Local)
			}
			var root countedSuite
			if err := dec.DecodeElement(&root, &v); err != nil {
				return nil, err
			}
			if _, err := root.collect(&out); err != nil {
				return nil, err
			}
			seen = true
		case xml.CharData:
			if len(bytes.TrimSpace(v)) > 0 {
				return nil, fmt.Errorf("JUnit 多余内容")
			}
		case xml.Comment:
		default:
			if seen {
				return nil, fmt.Errorf("JUnit 尾随内容")
			}
		}
	}
}

type goPackage struct {
	active       map[string]string
	failed, done bool
}

func strictGo(r io.Reader) ([]TestCase, error) {
	var out []TestCase
	pkgs := map[string]*goPackage{}
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 16<<20)
	for n := 1; sc.Scan(); n++ {
		var e struct{ Action, Package, Test string }
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("Go JSONL 第 %d 行：%w", n, err)
		}
		if e.Action == "build-output" {
			continue
		}
		p := pkgs[e.Package]
		invalid := func() error {
			return fmt.Errorf("Go JSONL 第 %d 行 包 %q 测试 %q 事件 %q 顺序或结果异常", n, e.Package, e.Test, e.Action)
		}
		if e.Package == "" {
			return nil, invalid()
		}
		if e.Action == "start" {
			if p != nil || e.Test != "" {
				return nil, invalid()
			}
			pkgs[e.Package] = &goPackage{active: map[string]string{}}
			continue
		}
		if p == nil || p.done {
			return nil, invalid()
		}
		state := p.active[e.Test]
		switch e.Action {
		case "output":
			continue
		case "run", "pause", "cont":
			if e.Test == "" || e.Action == "run" && state != "" || e.Action == "pause" && state != "run" || e.Action == "cont" && state != "pause" {
				return nil, invalid()
			}
			p.active[e.Test] = "run"
			if e.Action == "pause" {
				p.active[e.Test] = "pause"
			}
		case "pass", "fail", "skip":
			if e.Test == "" {
				if p.failed && e.Action != "fail" {
					return nil, invalid()
				}
				for test, status := range p.active {
					if status != "done" {
						return nil, fmt.Errorf("包 %s 的测试 %s 缺少终态", e.Package, test)
					}
				}
				if e.Action == "fail" && !p.failed {
					out = append(out, TestCase{Suite: e.Package, Name: PackageFailure, Status: Failed})
				}
				p.done = true
				continue
			}
			if state != "run" {
				return nil, invalid()
			}
			p.active[e.Test] = "done"
			status := map[string]Status{"pass": Passed, "fail": Failed, "skip": Skipped}[e.Action]
			p.failed = p.failed || status == Failed
			out = append(out, TestCase{Suite: e.Package, Name: e.Test, Status: status})
		default:
			return nil, invalid()
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("Go JSONL 没有包事件")
	}
	for pkg, p := range pkgs {
		if !p.done {
			return nil, fmt.Errorf("包 %s 缺少终态", pkg)
		}
	}
	return out, nil
}
