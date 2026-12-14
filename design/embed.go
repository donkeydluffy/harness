// Package designassets 内嵌经 harness ui build 生成的 C4 官方设计 token，供离线评审页单二进制直接使用（MOD-24）。
package designassets

import _ "embed"

// TokensJSON 是 design/tokens.json 的原始 W3C DTCG 定义，用于生成深色主题变量。
//
//go:embed tokens.json
var TokensJSON []byte

// TokensCSS 是 harness ui build 生成的浅色 CSS 变量定义。
//
//go:embed tokens.css
var TokensCSS string
