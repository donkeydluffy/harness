# MOD-20 audit 详细设计

- Status: Proposed

## 职责

harness 中唯一引入网络包的模块：用 HTTP GET 实现 IF-046 的 Fetch，供 `harness audit deps` 查询包仓库（FR-026，ADR-025）。全量检查、门禁与其他命令不经过本模块，保证 NFR-001 的"除依赖审计外不发起网络请求"可以按导入关系静态验证。

## 接口

### IF-051 Fetch
- Module: MOD-20
- Covers: FR-026

```go
// IF-051
// Fetch 以 HTTP GET 取 url（超时 30 秒），200 返回响应体，404 与 410 返回 found 为 false，
// 其他状态与网络错误返回错误。签名与 IF-046 的 Fetch 类型一致，由 cli 传给 app。
func Fetch(ctx context.Context, url string) (body []byte, found bool, err error)
```

## 内部设计

- 本模块不依赖 harness 的其他模块，只用标准库。
- 只有 cli 可以导入本模块；其他模块需要访问网络时接收 Fetch 参数。AC-N001-1/E1 的测试据此检查：只有本模块直接引入网络包，只有 cli 导入本模块。
