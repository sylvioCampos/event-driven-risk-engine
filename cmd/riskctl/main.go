package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/sylvioCampos/event-driven-risk-engine/internal/risk"
)

func main() {
	engine := risk.NewEngine(
		risk.MaxNotionalPolicy{Limit: 100_000},
		risk.RestrictedInstrumentPolicy{
			Instruments: map[string]string{
				"ACME-PRIVATE": "instrument is restricted in the demo policy set",
			},
		},
		risk.PriceDriftPolicy{MaxDriftPercent: 5},
	)

	events := []risk.Event{
		{
			ID:             "evt-001",
			Type:           risk.EventTypeOrderProposed,
			AccountID:      "demo-account",
			Instrument:     "ACME-BOND",
			Side:           risk.SideBuy,
			Quantity:       250,
			Price:          500,
			ReferencePrice: 495,
			Currency:       "USD",
			OccurredAt:     time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC),
		},
		{
			ID:             "evt-002",
			Type:           risk.EventTypeOrderProposed,
			AccountID:      "demo-account",
			Instrument:     "ACME-PRIVATE",
			Side:           risk.SideSell,
			Quantity:       10,
			Price:          100,
			ReferencePrice: 100,
			Currency:       "USD",
			OccurredAt:     time.Date(2026, 7, 30, 12, 1, 0, 0, time.UTC),
		},
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	for _, event := range events {
		decision, err := engine.Evaluate(context.Background(), event)
		if err != nil {
			fmt.Fprintf(os.Stderr, "evaluate event %s: %v\n", event.ID, err)
			os.Exit(1)
		}

		if err := encoder.Encode(decision); err != nil {
			fmt.Fprintf(os.Stderr, "write decision: %v\n", err)
			os.Exit(1)
		}
	}
}
