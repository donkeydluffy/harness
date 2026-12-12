package preview

// Options 是 preview.Build 的输入选项（IF-068）。
type Options struct {
	Target  string // 为空表示全部；否则为 prd、产物路径或单位编号
	Cascade bool   // 为真时包含目标及其全部待批准/失效下游单位（配合 approve --cascade --view）
	Open    bool   // 为真时生成后尝试用系统默认浏览器打开
}

// Result 是 preview.Build 的返回结果（IF-068）。
type Result struct {
	Path    string   // 写入的 HTML 文件路径（.harness/preview/<目标归一化名>.html）
	OpenErr error    // Open 为真且系统打开浏览器失败时的非致命错误
	Pending []string // 本次预览范围内待批准或失效的单位编号
}
