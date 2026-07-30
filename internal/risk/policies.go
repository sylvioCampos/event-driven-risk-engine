package risk

import (
	"context"
	"fmt"
	"math"
)

type MaxNotionalPolicy struct {
	Limit float64
}

func (p MaxNotionalPolicy) ID() string {
	return "max-notional"
}

func (p MaxNotionalPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.Limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}

	notional := event.Notional()
	if notional <= p.Limit {
		return nil, nil
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityMedium,
		Message:  fmt.Sprintf("event notional %.2f exceeds limit %.2f", notional, p.Limit),
	}}, nil
}

type RestrictedInstrumentPolicy struct {
	Instruments map[string]string
}

func (p RestrictedInstrumentPolicy) ID() string {
	return "restricted-instrument"
}

func (p RestrictedInstrumentPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	reason, restricted := p.Instruments[event.Instrument]
	if !restricted {
		return nil, nil
	}

	if reason == "" {
		reason = "instrument is restricted"
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityCritical,
		Message:  reason,
	}}, nil
}

type PriceDriftPolicy struct {
	MaxDriftPercent float64
}

func (p PriceDriftPolicy) ID() string {
	return "price-drift"
}

func (p PriceDriftPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.MaxDriftPercent <= 0 {
		return nil, fmt.Errorf("max drift percent must be positive")
	}

	if event.ReferencePrice <= 0 || event.Price <= 0 {
		return nil, nil
	}

	drift := math.Abs(event.Price-event.ReferencePrice) / event.ReferencePrice * 100
	if drift <= p.MaxDriftPercent {
		return nil, nil
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityHigh,
		Message:  fmt.Sprintf("price drift %.2f%% exceeds threshold %.2f%%", drift, p.MaxDriftPercent),
	}}, nil
}
