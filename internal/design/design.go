// Package design 是 UI 设计规范的领域模型：解析 W3C DTCG 格式的设计 token 文件，
// 计算对比度组合的对比度，扫描规范外样式值（FR-015，ADR-029）。只处理传入的字节，不读文件系统。
package design

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// TokenFile 是设计 token 文件的仓库相对路径；文件不存在时 ui 检查不运行（AC-015-1/B1）。
// harness:IF-053
const TokenFile = "design/tokens.json"

// DesignToken 是解析别名后的一个设计 token。
type DesignToken struct {
	Path  string // 组名与 token 名以 . 连接，如 color.primary
	Type  string // color、dimension、fontFamily、fontWeight、number、shadow（含从组继承的 $type）
	Value string // 解析别名后的浅色值，如 #0a84ff、16px、0 1px 2px #00000033
	Dark  string // 颜色 token 在 $extensions.harness.dark 声明或经别名继承的深色值；未声明时为空
}

// DarkValue 返回深色主题下的值；未声明深色值时回落为浅色 Value（AC-064-1/B1）。
func (d DesignToken) DarkValue() string {
	if d.Dark != "" {
		return d.Dark
	}
	return d.Value
}

// ContrastPair 是 $extensions.harness.contrast 中声明的一组前景与背景（TERM-031）。
type ContrastPair struct {
	Foreground, Background string // token 路径
	Large                  bool   // 大字号按 3:1 判定，否则按 4.5:1
}

// Tokens 是解析后的 token 文件。
type Tokens struct {
	List  []DesignToken // 按 Path 排序
	Pairs []ContrastPair
}

// Get 按路径查找 token。
func (t *Tokens) Get(path string) (DesignToken, bool) {
	i := sort.Search(len(t.List), func(i int) bool { return t.List[i].Path >= path })
	if i < len(t.List) && t.List[i].Path == path {
		return t.List[i], true
	}
	return DesignToken{}, false
}

// TokenError 指出 token 文件中的一处错误：缺少 $value、$type 不受支持、别名引用不存在的 token、
// 别名成环、颜色或尺寸值无法解析、对比度组合引用不存在的 token 或非颜色 token。
type TokenError struct{ Path, Msg string }

func (e TokenError) Error() string { return e.Path + "：" + e.Msg }

type object = map[string]any
type leaf struct {
	DesignToken
	day, night            any
	override, ready, busy bool
}
type catalog struct {
	byName map[string]*leaf
	issues []TokenError
}

func (c *catalog) bad(key, msg string, args ...any) (string, bool) {
	c.issues = append(c.issues, TokenError{key, fmt.Sprintf(msg, args...)})
	return "", false
}
func extension(node object) object {
	ext, _ := node["$extensions"].(object)
	h, _ := ext["harness"].(object)
	return h
}
func Parse(data []byte) (*Tokens, []TokenError) {
	var root object
	input := json.NewDecoder(bytes.NewReader(data))
	input.UseNumber()
	if e := input.Decode(&root); e != nil {
		return nil, []TokenError{{TokenFile, "不是合法的 JSON 对象：" + e.Error()}}
	}
	c := catalog{byName: map[string]*leaf{}}
	c.collect(root, "", "", true)
	result := new(Tokens)
	for _, name := range slices.Sorted(maps.Keys(c.byName)) {
		item := c.byName[name]
		_, ok := c.eval(item, false)
		_, valid := c.eval(item, true)
		if ok && valid {
			result.List = append(result.List, item.DesignToken)
		}
	}
	if pairs, ok := extension(root)["contrast"]; ok {
		result.Pairs = c.contrasts(pairs)
	}
	if len(c.issues) == 0 {
		return result, nil
	}
	slices.SortStableFunc(c.issues, func(x, y TokenError) int { return strings.Compare(x.Path, y.Path) })
	return nil, c.issues
}
func (c *catalog) collect(node object, name, kind string, root bool) {
	if declared, ok := node["$type"].(string); ok {
		kind = declared
	}
	if value, ok := node["$value"]; ok {
		night, explicit := extension(node)["dark"]
		switch kind {
		case "":
			c.bad(name, "缺少 $type，所在组也没有 $type")
		case "color", "dimension", "shadow", "fontFamily", "fontWeight", "number":
			if explicit && kind != "color" {
				c.bad(name, "只有颜色 token 可在 $extensions.harness.dark 中声明深色值")
				return
			}
			c.byName[name] = &leaf{DesignToken: DesignToken{Path: name, Type: kind}, day: value, night: night, override: explicit}
		default:
			c.bad(name, "$type %q 不受支持（支持 color、dimension、fontFamily、fontWeight、number、shadow）", kind)
		}
		return
	}
	found := false
	if name != "" {
		name += "."
	}
	for _, k := range slices.Sorted(maps.Keys(node)) {
		if strings.HasPrefix(k, "$") {
			continue
		}
		found = true
		if child, ok := node[k].(object); ok {
			c.collect(child, name+k, kind, false)
		} else {
			c.bad(name+k, "缺少 $value：既不是组也不是 token")
		}
	}
	if !found && !root {
		c.bad(strings.TrimSuffix(name, "."), "缺少 $value")
	}
}
func alias(value any) string {
	s, _ := value.(string)
	if len(s) > 2 && s[0] == '{' && s[len(s)-1] == '}' && !strings.ContainsAny(s[1:len(s)-1], "{}") {
		return s[1 : len(s)-1]
	}
	return ""
}
func (c *catalog) eval(d *leaf, dark bool) (string, bool) {
	if dark {
		if d.Dark != "" || d.Type != "color" {
			return d.Dark, true
		}
		var ok bool
		if d.override {
			d.Dark, ok = c.render(d.Path, "color", d.night)
		} else {
			target := c.byName[alias(d.day)]
			if d.busy || target == nil || target.Type != "color" || alias(d.day) == "" {
				return "", true
			}
			d.busy = true
			d.Dark, ok = c.eval(target, true)
			d.busy = false
		}
		return d.Dark, ok
	}
	if d.ready {
		return d.Value, true
	}
	if d.busy {
		return c.bad(d.Path, "别名成环")
	}
	d.busy = true
	d.Value, d.ready = c.render(d.Path, d.Type, d.day)
	d.busy = false
	return d.Value, d.ready
}

const hexPattern = `#(?:[[:xdigit:]]{8}|[[:xdigit:]]{6}|[[:xdigit:]]{3,4})`

var (
	hexValue = regexp.MustCompile("^" + hexPattern + "$")
	measure  = regexp.MustCompile(`^(0|-?[0-9]+(\.[0-9]+)?(r?em|px))$`)
)

func decimal(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, e := n.Float64()
	return f, e == nil
}
func (c *catalog) render(path, kind string, v any) (string, bool) {
	if ref := alias(v); ref != "" {
		target := c.byName[ref]
		if target == nil {
			return c.bad(path, "别名 {%s} 引用的 token 不存在", ref)
		}
		if target.Type != kind {
			return c.bad(path, "别名 {%s} 的类型为 %s，与 %s 不一致", ref, target.Type, kind)
		}
		return c.eval(target, false)
	}
	str, isString := v.(string)
	obj, _ := v.(object)
	switch kind {
	case "color":
		if isString {
			if !hexValue.MatchString(str) {
				return c.bad(path, "颜色 %q 不是十六进制颜色", str)
			}
			str = strings.ToLower(str)
			if len(str) < 6 {
				expanded := "#"
				for _, r := range str[1:] {
					expanded += strings.Repeat(string(r), 2)
				}
				str = expanded
			}
			if len(str) == 9 {
				str = strings.TrimSuffix(str, "ff")
			}
			return str, true
		}
		if obj == nil {
			return c.bad(path, "颜色须为十六进制字符串或颜色对象")
		}
		if obj["colorSpace"] != "srgb" {
			return c.bad(path, "颜色对象的 colorSpace 须为 srgb")
		}
		channels, _ := obj["components"].([]any)
		const invalid = "颜色对象的 components 须为 3 个 0~1 的数"
		if len(channels) != 3 {
			return c.bad(path, invalid)
		}
		if a, ok := obj["alpha"]; ok {
			channels = append(channels, a)
		}
		rgb := "#"
		for i, x := range channels {
			f, ok := decimal(x)
			if !ok || f < 0 || f > 1 {
				if i == 3 {
					return c.bad(path, "颜色对象的 alpha 须为 0~1 的数")
				}
				return c.bad(path, invalid)
			}
			if i < 3 || f < 1 {
				rgb += fmt.Sprintf("%02x", int(math.Round(255*f)))
			}
		}
		return rgb, true
	case "dimension":
		if measure.MatchString(str) {
			return str, true
		}
		unit, _ := obj["unit"].(string)
		if n, ok := decimal(obj["value"]); ok && (unit == "px" || unit == "rem" || unit == "em") {
			return strconv.FormatFloat(n, 'f', -1, 64) + unit, true
		}
		return c.bad(path, "尺寸须为带 px、rem、em 单位的数值")
	case "fontFamily":
		list, _ := v.([]any)
		if isString {
			list = []any{str}
		}
		const invalid = "字体族须为字符串或字符串数组"
		if len(list) == 0 {
			return c.bad(path, invalid)
		}
		names := make([]string, len(list))
		for i, item := range list {
			s, ok := item.(string)
			if !ok {
				return c.bad(path, invalid)
			}
			if strings.Contains(s, " ") {
				s = "\"" + s + "\""
			}
			names[i] = s
		}
		return strings.Join(names, ", "), true
	case "shadow":
		layers, ok := v.([]any)
		if !ok {
			layers = []any{v}
		}
		var shadows []string
		for _, layer := range layers {
			fields, ok := layer.(object)
			if !ok {
				return c.bad(path, "阴影须为对象或对象数组")
			}
			var parts []string
			if fields["inset"] == true {
				parts = append(parts, "inset")
			}
			for _, key := range []string{"offsetX", "offsetY", "blur", "spread", "color"} {
				member, exists := fields[key]
				typ := "dimension"
				if key == "color" {
					typ = "color"
				} else if !exists {
					if key == "spread" {
						continue
					}
					return c.bad(path, "阴影缺少 %s", key)
				}
				val, ok := c.render(path, typ, member)
				if !ok {
					return "", false
				}
				parts = append(parts, val)
			}
			shadows = append(shadows, strings.Join(parts, " "))
		}
		return strings.Join(shadows, ", "), true
	default:
		if n, ok := v.(json.Number); ok {
			return string(n), true
		}
		if kind == "fontWeight" && str != "" {
			return str, true
		}
		return c.bad(path, "值须为数字")
	}
}
func (c *catalog) contrasts(raw any) (out []ContrastPair) {
	const base = "$extensions.harness.contrast"
	pairs, ok := raw.([]any)
	if !ok {
		c.bad(base, "须为数组")
		return
	}
	for i, pair := range pairs {
		data, _ := pair.(object)
		pos := fmt.Sprintf("%s[%d]", base, i)
		before := len(c.issues)
		for _, key := range []string{"foreground", "background"} {
			name := alias(data[key])
			d := c.byName[name]
			switch {
			case name == "":
				c.bad(pos, "%s 须写作 {token 路径}", key)
			case d == nil:
				c.bad(pos, "%s 引用的 token {%s} 不存在", key, name)
			case d.Type != "color":
				c.bad(pos, "%s 引用的 token {%s} 不是颜色", key, name)
			case len(d.Value) == 9:
				c.bad(pos, "%s 引用的颜色 {%s} 带透明度，无法计算对比度", key, name)
			case len(d.Dark) == 9:
				c.bad(pos, "%s 引用的深色值 {%s} 带透明度，无法计算对比度", key, name)
			}
		}
		if before == len(c.issues) {
			out = append(out, ContrastPair{alias(data["foreground"]), alias(data["background"]), data["large"] == true})
		}
	}
	return
}
