package risk

import "time"

type EventType string

const (
	EventTypeOrderProposed EventType = "order_proposed"
	EventTypeMarketData    EventType = "market_data_updated"
	EventTypePosition      EventType = "position_changed"
)

type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

type Event struct {
	ID             string            `json:"id"`
	Type           EventType         `json:"type"`
	AccountID      string            `json:"account_id"`
	Instrument     string            `json:"instrument"`
	Side           Side              `json:"side"`
	Quantity       float64           `json:"quantity"`
	Price          float64           `json:"price"`
	ReferencePrice float64           `json:"reference_price,omitempty"`
	Currency       string            `json:"currency"`
	OccurredAt     time.Time         `json:"occurred_at"`
	Metadata       map[string]string `json:"metadata,omitempty"`
}

func (e Event) Notional() float64 {
	return e.Quantity * e.Price
}
