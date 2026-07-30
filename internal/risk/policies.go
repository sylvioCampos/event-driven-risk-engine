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

type MaxQuantityPolicy struct {
	Limit float64
}

func (p MaxQuantityPolicy) ID() string {
	return "max-quantity"
}

func (p MaxQuantityPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.Limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}

	if event.Quantity <= p.Limit {
		return nil, nil
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityMedium,
		Message:  fmt.Sprintf("event quantity %.2f exceeds limit %.2f", event.Quantity, p.Limit),
	}}, nil
}

type AccountExposurePolicy struct {
	Limit float64
}

func (p AccountExposurePolicy) ID() string {
	return "account-exposure"
}

func (p AccountExposurePolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.Limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}

	projected := event.ProjectedAccountExposure()
	if projected <= p.Limit {
		return nil, nil
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityHigh,
		Message:  fmt.Sprintf("projected account exposure %.2f exceeds limit %.2f", projected, p.Limit),
	}}, nil
}

type AssetExposurePolicy struct {
	DefaultLimit float64
	Limits       map[string]float64
}

func (p AssetExposurePolicy) ID() string {
	return "asset-exposure"
}

func (p AssetExposurePolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	limit := p.DefaultLimit
	if event.AssetGroup != "" {
		if configured, ok := p.Limits[event.AssetGroup]; ok {
			limit = configured
		}
	}

	if limit <= 0 {
		return nil, fmt.Errorf("limit must be positive")
	}

	projected := event.ProjectedAssetExposure()
	if projected <= limit {
		return nil, nil
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityHigh,
		Message:  fmt.Sprintf("projected asset exposure %.2f exceeds limit %.2f", projected, limit),
	}}, nil
}

type ConcentrationPolicy struct {
	MaxPercent float64
}

func (p ConcentrationPolicy) ID() string {
	return "concentration"
}

func (p ConcentrationPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.MaxPercent <= 0 || p.MaxPercent > 100 {
		return nil, fmt.Errorf("max percent must be between 0 and 100")
	}

	if event.PortfolioValue <= 0 {
		return nil, nil
	}

	concentration := event.ProjectedAssetExposure() / event.PortfolioValue * 100
	if concentration <= p.MaxPercent {
		return nil, nil
	}

	return []Finding{{
		PolicyID: p.ID(),
		Severity: SeverityHigh,
		Message:  fmt.Sprintf("projected concentration %.2f%% exceeds threshold %.2f%%", concentration, p.MaxPercent),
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

type PriceCollarPolicy struct {
	MaxDriftPercent float64
}

type PriceDriftPolicy = PriceCollarPolicy

func (p PriceCollarPolicy) ID() string {
	return "price-collar"
}

func (p PriceCollarPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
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
		Message:  fmt.Sprintf("price drift %.2f%% exceeds collar %.2f%%", drift, p.MaxDriftPercent),
	}}, nil
}

type PositionLimitPolicy struct {
	MaxLong  float64
	MaxShort float64
}

func (p PositionLimitPolicy) ID() string {
	return "position-limit"
}

func (p PositionLimitPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.MaxLong <= 0 {
		return nil, fmt.Errorf("max long must be positive")
	}

	if p.MaxShort <= 0 {
		return nil, fmt.Errorf("max short must be positive")
	}

	projected := event.ProjectedPosition()
	if projected > p.MaxLong {
		return []Finding{{
			PolicyID: p.ID(),
			Severity: SeverityHigh,
			Message:  fmt.Sprintf("projected long position %.2f exceeds limit %.2f", projected, p.MaxLong),
		}}, nil
	}

	if projected < -p.MaxShort {
		return []Finding{{
			PolicyID: p.ID(),
			Severity: SeverityHigh,
			Message:  fmt.Sprintf("projected short position %.2f exceeds limit %.2f", projected, p.MaxShort),
		}}, nil
	}

	return nil, nil
}

type KillSwitchPolicy struct {
	Enabled     bool
	AccountIDs  map[string]string
	Instruments map[string]string
}

func (p KillSwitchPolicy) ID() string {
	return "kill-switch"
}

func (p KillSwitchPolicy) Evaluate(_ context.Context, event Event) ([]Finding, error) {
	if p.Enabled {
		return []Finding{{
			PolicyID: p.ID(),
			Severity: SeverityCritical,
			Message:  "global kill switch is active",
		}}, nil
	}

	if reason, blocked := p.AccountIDs[event.AccountID]; blocked {
		if reason == "" {
			reason = "account kill switch is active"
		}

		return []Finding{{
			PolicyID: p.ID(),
			Severity: SeverityCritical,
			Message:  reason,
		}}, nil
	}

	if reason, blocked := p.Instruments[event.Instrument]; blocked {
		if reason == "" {
			reason = "instrument kill switch is active"
		}

		return []Finding{{
			PolicyID: p.ID(),
			Severity: SeverityCritical,
			Message:  reason,
		}}, nil
	}

	return nil, nil
}
