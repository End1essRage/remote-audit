package events

import (
	"time"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
	"github.com/google/uuid"
)

type AgentEventModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	NodeID    uuid.UUID
	ExecUser  string
	Script    string
	Action    string
	OccuredAt time.Time
}

func (AgentEventModel) TableName() string {
	return "agent_events"
}

func (m *AgentEventModel) ToDomain() *domain.AgentEvent {
	return &domain.AgentEvent{
		ID:        domain.EventId(m.ID),
		NodeID:    domain.NodeID(m.NodeID),
		ExecUser:  m.ExecUser,
		Script:    m.Script,
		Action:    domain.Action(m.Action),
		OccuredAt: m.OccuredAt,
	}
}

func FromDomain(event *domain.AgentEvent) *AgentEventModel {
	return &AgentEventModel{
		ID:        uuid.UUID(event.ID),
		NodeID:    uuid.UUID(event.NodeID),
		ExecUser:  event.ExecUser,
		Script:    event.Script,
		Action:    string(event.Action),
		OccuredAt: event.OccuredAt,
	}
}
