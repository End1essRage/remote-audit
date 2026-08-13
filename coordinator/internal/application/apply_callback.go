package application

import (
	"context"
	"time"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
	"github.com/google/uuid"
)

type ApplyAgentCallbackCommand struct {
	User   string
	Script string
	Action string
	Time   time.Time
}

type ApplyAgentCallbackHandler struct {
	agentEventsRepo domain.AgentEventsRepository
}

func NewApplyAgentCallbackHandler(agentEventsRepo domain.AgentEventsRepository) *ApplyAgentCallbackHandler {
	return &ApplyAgentCallbackHandler{agentEventsRepo: agentEventsRepo}
}

func (h *ApplyAgentCallbackHandler) Handle(ctx context.Context, cmd ApplyAgentCallbackCommand) error {
	action, err := domain.NewAction(cmd.Action)
	if err != nil {
		return err
	}

	event := domain.NewAgentEvent(
		domain.NodeID(uuid.Nil),
		cmd.User,
		cmd.Script,
		action,
		cmd.Time,
	)

	if _, err := h.agentEventsRepo.Create(ctx, event); err != nil {
		return err
	}

	return nil
}
