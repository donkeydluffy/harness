# 领域事件
### EVT-01 OrderCreated
- Status: Active
- Publisher: MOD-01
- Subscribers: External
- Covers: FR-001

```go
// EVT-01
type OrderCreated struct {
	OrderID string
	Amount  int64
}
```
