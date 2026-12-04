package scaffold

// TokenSkeleton 返回 harness init --ui 写入 design/tokens.json 的骨架：示例颜色、字号、间距、圆角、阴影
// 与一组正文对比度组合，骨架本身通过 harness check ui（AC-015-4）。
// harness:IF-058
func TokenSkeleton() []byte {
	b, err := templates.ReadFile("templates/ui/tokens.json")
	if err != nil {
		panic("scaffold: 缺少 token 骨架模板：" + err.Error()) // go:embed 保证存在
	}
	return b
}
