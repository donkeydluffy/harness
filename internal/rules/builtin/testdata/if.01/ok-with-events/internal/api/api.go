package api

// harness:IF-001
func Serve() error {
	return nil
}

// harness:EVT-01
type OrderCreated struct {
	OrderID string
}
