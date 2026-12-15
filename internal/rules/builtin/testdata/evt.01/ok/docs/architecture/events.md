# 领域事件

- Status: Draft

### EVT-01 OrderCreated
- Status: Active
- Publisher: MOD-01
- Subscribers: MOD-02
- Covers: FR-001

```go
// EVT-01
type OrderCreated struct {
	OrderID string
}
```

### EVT-02 LegacyOrder
- Status: Removed
