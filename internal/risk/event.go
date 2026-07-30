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
	ID              string            `json:"id"`
	Type            EventType         `json:"type"`
	AccountID       string            `json:"account_id"`
	Instrument      string            `json:"instrument"`
	AssetGroup      string            `json:"asset_group,omitempty"`
	Side            Side              `json:"side"`
	Quantity        float64           `json:"quantity"`
	Price           float64           `json:"price"`
	ReferencePrice  float64           `json:"reference_price,omitempty"`
	AccountExposure float64           `json:"account_exposure,omitempty"`
	AssetExposure   float64           `json:"asset_exposure,omitempty"`
	PortfolioValue  float64           `json:"portfolio_value,omitempty"`
	PositionBefore  float64           `json:"position_before,omitempty"`
	Currency        string            `json:"currency"`
	OccurredAt      time.Time         `json:"occurred_at"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

func (e Event) Notional() float64 {
	return e.Quantity * e.Price
}

func (e Event) SignedQuantity() float64 {
	switch e.Side {
	case SideSell:
		return -e.Quantity
	default:
		return e.Quantity
	}
}

func (e Event) ProjectedPosition() float64 {
	return e.PositionBefore + e.SignedQuantity()
}

func (e Event) ProjectedAccountExposure() float64 {
	return e.AccountExposure + e.Notional()
}

func (e Event) ProjectedAssetExposure() float64 {
	return e.AssetExposure + e.Notional()
}
