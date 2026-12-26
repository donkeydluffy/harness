// Package design 是 UI 设计规范的领域模型：解析 W3C DTCG 格式的设计 token 文件，
// 计算对比度组合的对比度，扫描规范外样式值（FR-015，ADR-029）。只处理传入的字节，不读文件系统。
package design

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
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

var supported = map[string]bool{"color": true, "dimension": true, "fontFamily": true, "fontWeight": true, "number": true, "shadow": true}

type rawToken struct {
	typ     string
	val     any
	hasDark bool
	dark    any
}

type parser struct {
	raw      map[string]rawToken
	done     map[string]string
	doneDark map[string]string
	stack    map[string]bool
	errs     []TokenError
}

func (p *parser) fail(path, format string, a ...any) {
	p.errs = append(p.errs, TokenError{Path: path, Msg: fmt.Sprintf(format, a...)})
}

// Parse 解析 token 文件。有错误时返回全部错误，Tokens 为 nil。
func Parse(data []byte) (*Tokens, []TokenError) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return nil, []TokenError{{Path: TokenFile, Msg: "不是合法的 JSON 对象：" + err.Error()}}
	}
	p := &parser{raw: map[string]rawToken{}, done: map[string]string{}, doneDark: map[string]string{}, stack: map[string]bool{}}
	p.walk(root, "", "")
	t := &Tokens{}
	paths := make([]string, 0, len(p.raw))
	for path := range p.raw {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		v, ok := p.resolve(path)
		dark, darkOK := p.resolveDark(path)
		if ok && darkOK {
			t.List = append(t.List, DesignToken{Path: path, Type: p.raw[path].typ, Value: v, Dark: dark})
		}
	}
	t.Pairs = p.pairs(root)
	if len(p.errs) > 0 {
		sort.SliceStable(p.errs, func(i, j int) bool { return p.errs[i].Path < p.errs[j].Path })
		return nil, p.errs
	}
	return t, nil
}

// walk 遍历组：含 $value 的对象是 token，其余非 $ 键是下层组或 token，组的 $type 由下层继承。
func (p *parser) walk(node map[string]any, path, inherited string) {
	if typ, ok := node["$type"].(string); ok {
		inherited = typ
	}
	if v, ok := node["$value"]; ok {
		switch {
		case inherited == "":
			p.fail(path, "缺少 $type，所在组也没有 $type")
		case !supported[inherited]:
			p.fail(path, "$type %q 不受支持（支持 color、dimension、fontFamily、fontWeight、number、shadow）", inherited)
		default:
			rt := rawToken{typ: inherited, val: v}
			if ext, _ := node["$extensions"].(map[string]any); ext != nil {
				if h, _ := ext["harness"].(map[string]any); h != nil {
					if dv, has := h["dark"]; has {
						if inherited != "color" {
							p.fail(path, "只有颜色 token 可在 $extensions.harness.dark 中声明深色值")
							return
						}
						rt.hasDark, rt.dark = true, dv
					}
				}
			}
			p.raw[path] = rt
		}
		return
	}
	keys := make([]string, 0, len(node))
	for k := range node {
		if !strings.HasPrefix(k, "$") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		child := k
		if path != "" {
			child = path + "." + k
		}
		m, ok := node[k].(map[string]any)
		if !ok {
			p.fail(child, "缺少 $value：既不是组也不是 token")
			continue
		}
		if len(m) == 0 || !hasChild(m) {
			p.fail(child, "缺少 $value")
			continue
		}
		p.walk(m, child, inherited)
	}
}

func hasChild(m map[string]any) bool {
	for k := range m {
		if k == "$value" || !strings.HasPrefix(k, "$") {
			return true
		}
	}
	return false
}

var aliasRe = regexp.MustCompile(`^\{([^{}]+)\}$`)

// alias 返回别名引用的 token 路径。
func alias(v any) (string, bool) {
	s, ok := v.(string)
	if !ok {
		return "", false
	}
	m := aliasRe.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// resolve 返回 token 解析别名后的 CSS 值；出错时已记录错误。
func (p *parser) resolve(path string) (string, bool) {
	if v, ok := p.done[path]; ok {
		return v, true
	}
	if p.stack[path] {
		p.fail(path, "别名成环")
		return "", false
	}
	p.stack[path] = true
	defer delete(p.stack, path)
	r := p.raw[path]
	v, ok := p.value(path, r.typ, r.val)
	if ok {
		p.done[path] = v
	}
	return v, ok
}

// resolveDark 返回颜色 token 解析后的深色值；未声明且别名链也无深色值时返回 "", true。
func (p *parser) resolveDark(path string) (string, bool) {
	if v, ok := p.doneDark[path]; ok {
		return v, true
	}
	r := p.raw[path]
	if r.typ != "color" {
		return "", true
	}
	if r.hasDark {
		v, ok := p.value(path, "color", r.dark)
		if ok {
			p.doneDark[path] = v
		}
		return v, ok
	}
	if target, ok := alias(r.val); ok {
		if _, exists := p.raw[target]; !exists || p.raw[target].typ != "color" || p.stack[path] {
			return "", true // 缺失、类型不匹配或成环已由 resolve 报告
		}
		p.stack[path] = true
		defer delete(p.stack, path)
		v, ok := p.resolveDark(target)
		if ok && v != "" {
			p.doneDark[path] = v
		}
		return v, ok
	}
	return "", true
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

func (p *parser) bad(key, msg string, args ...any) (string, bool) {
	p.fail(key, msg, args...)
	return "", false
}

func (p *parser) value(path, kind string, v any) (string, bool) {
	if ref, ok := alias(v); ok {
		r, exists := p.raw[ref]
		if !exists {
			return p.bad(path, "别名 {%s} 引用的 token 不存在", ref)
		}
		if r.typ != kind {
			return p.bad(path, "别名 {%s} 的类型为 %s，与 %s 不一致", ref, r.typ, kind)
		}
		return p.resolve(ref)
	}
	str, isString := v.(string)
	obj, _ := v.(map[string]any)
	switch kind {
	case "color":
		if isString {
			if !hexValue.MatchString(str) {
				return p.bad(path, "颜色 %q 不是十六进制颜色", str)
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
			return p.bad(path, "颜色须为十六进制字符串或颜色对象")
		}
		if obj["colorSpace"] != "srgb" {
			return p.bad(path, "颜色对象的 colorSpace 须为 srgb")
		}
		channels, _ := obj["components"].([]any)
		const invalid = "颜色对象的 components 须为 3 个 0~1 的数"
		if len(channels) != 3 {
			return p.bad(path, invalid)
		}
		if a, ok := obj["alpha"]; ok {
			channels = append(channels, a)
		}
		rgb := "#"
		for i, x := range channels {
			f, ok := decimal(x)
			if !ok || f < 0 || f > 1 {
				if i == 3 {
					return p.bad(path, "颜色对象的 alpha 须为 0~1 的数")
				}
				return p.bad(path, invalid)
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
		return p.bad(path, "尺寸须为带 px、rem、em 单位的数值")
	case "fontFamily":
		list, _ := v.([]any)
		if isString {
			list = []any{str}
		}
		const invalid = "字体族须为字符串或字符串数组"
		if len(list) == 0 {
			return p.bad(path, invalid)
		}
		names := make([]string, len(list))
		for i, item := range list {
			s, ok := item.(string)
			if !ok {
				return p.bad(path, invalid)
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
			fields, ok := layer.(map[string]any)
			if !ok {
				return p.bad(path, "阴影须为对象或对象数组")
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
					return p.bad(path, "阴影缺少 %s", key)
				}
				val, ok := p.value(path, typ, member)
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
		return p.bad(path, "值须为数字")
	}
}

// pairs 读取根 $extensions.harness.contrast，引用须为已存在的颜色 token。
func (p *parser) pairs(root map[string]any) []ContrastPair {
	ext, _ := root["$extensions"].(map[string]any)
	h, _ := ext["harness"].(map[string]any)
	raw, exists := h["contrast"]
	if !exists {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		p.fail("$extensions.harness.contrast", "须为数组")
		return nil
	}
	var out []ContrastPair
	for i, x := range list {
		where := fmt.Sprintf("$extensions.harness.contrast[%d]", i)
		m, _ := x.(map[string]any)
		var cp ContrastPair
		ok := true
		for _, f := range []struct {
			key string
			dst *string
		}{{"foreground", &cp.Foreground}, {"background", &cp.Background}} {
			target, isAlias := alias(m[f.key])
			r, exists := p.raw[target]
			switch {
			case !isAlias:
				p.fail(where, "%s 须写作 {token 路径}", f.key)
				ok = false
			case !exists:
				p.fail(where, "%s 引用的 token {%s} 不存在", f.key, target)
				ok = false
			case r.typ != "color":
				p.fail(where, "%s 引用的 token {%s} 不是颜色", f.key, target)
				ok = false
			case len(p.done[target]) == 9:
				p.fail(where, "%s 引用的颜色 {%s} 带透明度，无法计算对比度", f.key, target)
				ok = false
			case len(p.doneDark[target]) == 9:
				p.fail(where, "%s 引用的深色值 {%s} 带透明度，无法计算对比度", f.key, target)
				ok = false
			}
			*f.dst = target
		}
		cp.Large, _ = m["large"].(bool)
		if ok {
			out = append(out, cp)
		}
	}
	return out
}
