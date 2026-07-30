package risk

import (
	"context"
	"errors"
	"fmt"
)

type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type Action string

const (
	ActionAllow  Action = "allow"
	ActionReview Action = "review"
	ActionReject Action = "reject"
)

type Finding struct {
	PolicyID string   `json:"policy_id"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
}

type Decision struct {
	EventID  string    `json:"event_id"`
	Action   Action    `json:"action"`
	Findings []Finding `json:"findings"`
}

type Policy interface {
	ID() string
	Evaluate(context.Context, Event) ([]Finding, error)
}

type Engine struct {
	policies []Policy
}

func NewEngine(policies ...Policy) Engine {
	return Engine{policies: append([]Policy(nil), policies...)}
}

func (e Engine) Evaluate(ctx context.Context, event Event) (Decision, error) {
	if event.ID == "" {
		return Decision{}, errors.New("event id is required")
	}

	decision := Decision{
		EventID: event.ID,
		Action:  ActionAllow,
	}

	for _, policy := range e.policies {
		findings, err := policy.Evaluate(ctx, event)
		if err != nil {
			return Decision{}, fmt.Errorf("evaluate policy %q: %w", policy.ID(), err)
		}

		decision.Findings = append(decision.Findings, findings...)
		for _, finding := range findings {
			decision.Action = stricterAction(decision.Action, actionForSeverity(finding.Severity))
		}
	}

	return decision, nil
}

func actionForSeverity(severity Severity) Action {
	switch severity {
	case SeverityCritical:
		return ActionReject
	case SeverityHigh, SeverityMedium, SeverityLow:
		return ActionReview
	default:
		return ActionReview
	}
}

func stricterAction(current, next Action) Action {
	if actionRank(next) > actionRank(current) {
		return next
	}

	return current
}

func actionRank(action Action) int {
	switch action {
	case ActionReject:
		return 3
	case ActionReview:
		return 2
	case ActionAllow:
		return 1
	default:
		return 0
	}
}
