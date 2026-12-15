package order

// harness:EVT-01
type OrderCreated struct {
	OrderID string
	Amount  int64
}
