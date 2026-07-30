package risk

import (
	"context"
	"testing"
	"time"
)

func TestEngineEvaluateAllowsCleanEvent(t *testing.T) {
	t.Parallel()

	engine := NewEngine(
		MaxNotionalPolicy{Limit: 100_000},
		RestrictedInstrumentPolicy{Instruments: map[string]string{"BLOCKED": "restricted"}},
		PriceDriftPolicy{MaxDriftPercent: 5},
	)

	decision, err := engine.Evaluate(context.Background(), testEvent("evt-allow", "OPEN", 10, 100, 100))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionAllow {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionAllow)
	}

	if len(decision.Findings) != 0 {
		t.Fatalf("len(decision.Findings) = %d, want 0", len(decision.Findings))
	}
}

func TestEngineEvaluateReviewsRiskyEvent(t *testing.T) {
	t.Parallel()

	engine := NewEngine(MaxNotionalPolicy{Limit: 1_000})

	decision, err := engine.Evaluate(context.Background(), testEvent("evt-review", "OPEN", 20, 100, 100))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReview {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReview)
	}

	if len(decision.Findings) != 1 {
		t.Fatalf("len(decision.Findings) = %d, want 1", len(decision.Findings))
	}
}

func TestEngineEvaluateRejectsRestrictedInstrument(t *testing.T) {
	t.Parallel()

	engine := NewEngine(
		MaxNotionalPolicy{Limit: 1_000},
		RestrictedInstrumentPolicy{Instruments: map[string]string{"BLOCKED": "restricted"}},
	)

	decision, err := engine.Evaluate(context.Background(), testEvent("evt-reject", "BLOCKED", 20, 100, 100))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReject {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReject)
	}

	if len(decision.Findings) != 2 {
		t.Fatalf("len(decision.Findings) = %d, want 2", len(decision.Findings))
	}
}

func TestEngineEvaluateRequiresEventID(t *testing.T) {
	t.Parallel()

	engine := NewEngine(MaxNotionalPolicy{Limit: 1_000})

	_, err := engine.Evaluate(context.Background(), testEvent("", "OPEN", 1, 100, 100))
	if err == nil {
		t.Fatal("Evaluate() error = nil, want non-nil")
	}
}

func TestPriceCollarPolicy(t *testing.T) {
	t.Parallel()

	engine := NewEngine(PriceCollarPolicy{MaxDriftPercent: 5})

	decision, err := engine.Evaluate(context.Background(), testEvent("evt-drift", "OPEN", 1, 110, 100))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReview {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReview)
	}

	if got := decision.Findings[0].PolicyID; got != "price-collar" {
		t.Fatalf("PolicyID = %q, want price-collar", got)
	}
}

func TestMaxQuantityPolicy(t *testing.T) {
	t.Parallel()

	engine := NewEngine(MaxQuantityPolicy{Limit: 10})

	decision, err := engine.Evaluate(context.Background(), testEvent("evt-quantity", "OPEN", 11, 100, 100))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReview {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReview)
	}

	if got := decision.Findings[0].PolicyID; got != "max-quantity" {
		t.Fatalf("PolicyID = %q, want max-quantity", got)
	}
}

func TestExposureAndConcentrationPolicies(t *testing.T) {
	t.Parallel()

	engine := NewEngine(
		AccountExposurePolicy{Limit: 1_000},
		AssetExposurePolicy{DefaultLimit: 1_000},
		ConcentrationPolicy{MaxPercent: 20},
	)

	event := testEvent("evt-exposure", "OPEN", 5, 100, 100)
	event.AccountExposure = 750
	event.AssetExposure = 750
	event.PortfolioValue = 2_500

	decision, err := engine.Evaluate(context.Background(), event)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReview {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReview)
	}

	if len(decision.Findings) != 3 {
		t.Fatalf("len(decision.Findings) = %d, want 3", len(decision.Findings))
	}
}

func TestPositionLimitPolicyRejectsShortBreach(t *testing.T) {
	t.Parallel()

	engine := NewEngine(PositionLimitPolicy{MaxLong: 100, MaxShort: 50})

	event := testEvent("evt-short", "OPEN", 75, 10, 10)
	event.Side = SideSell
	event.PositionBefore = 10

	decision, err := engine.Evaluate(context.Background(), event)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReview {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReview)
	}

	if got := decision.Findings[0].PolicyID; got != "position-limit" {
		t.Fatalf("PolicyID = %q, want position-limit", got)
	}
}

func TestKillSwitchPolicyRejectsEvent(t *testing.T) {
	t.Parallel()

	engine := NewEngine(KillSwitchPolicy{Enabled: true})

	decision, err := engine.Evaluate(context.Background(), testEvent("evt-kill", "OPEN", 1, 100, 100))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if decision.Action != ActionReject {
		t.Fatalf("decision.Action = %q, want %q", decision.Action, ActionReject)
	}

	if got := decision.Findings[0].PolicyID; got != "kill-switch" {
		t.Fatalf("PolicyID = %q, want kill-switch", got)
	}
}

func testEvent(id, instrument string, quantity, price, referencePrice float64) Event {
	return Event{
		ID:             id,
		Type:           EventTypeOrderProposed,
		AccountID:      "test-account",
		Instrument:     instrument,
		Side:           SideBuy,
		Quantity:       quantity,
		Price:          price,
		ReferencePrice: referencePrice,
		Currency:       "USD",
		OccurredAt:     time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC),
	}
}
