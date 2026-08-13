package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type EventId uuid.UUID

var ErrActionUnknown = fmt.Errorf("unknown action")

type Action string

const (
	ActionExecute Action = "execute"
	ActionOpen    Action = "open"
)

func NewAction(action string) (Action, error) {
	switch action {
	case string(ActionExecute):
		return ActionExecute, nil
	case string(ActionOpen):
		return ActionOpen, nil
	default:
		return "", ErrActionUnknown
	}
}

type AgentEvent struct {
	ID        EventId
	NodeID    NodeID
	ExecUser  string
	Script    string
	Action    Action
	OccuredAt time.Time
}

func NewAgentEvent(
	NodeID NodeID,
	ExecUser string,
	Script string,
	Action Action,
	OccuredAt time.Time,
) *AgentEvent {
	return &AgentEvent{
		ID:        EventId(uuid.New()),
		NodeID:    NodeID,
		ExecUser:  ExecUser,
		Script:    Script,
		Action:    Action,
		OccuredAt: OccuredAt,
	}
}

type AgentEventsRepository interface {
	Create(ctx context.Context, event *AgentEvent) (EventId, error)
}
