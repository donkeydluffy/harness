package testreport

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// ParseReport 从已经核对摘要的同一份内容解析测试结果。
func ParseReport(path string, f io.Reader) ([]TestCase, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xml":
		return ParseJUnit(f)
	case ".jsonl", ".json":
		return ParseGoJSON(f)
	default:
		return nil, fmt.Errorf("不支持的测试报告格式：%s（支持 .xml、.jsonl、.json）", path)
	}
}
