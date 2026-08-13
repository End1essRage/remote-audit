package events

import (
	"context"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
	postgre "github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/persistence/postgre"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormAgentEventsRepo struct {
	tm postgre.TxManager
}

func NewAgentEventsRepo(tm postgre.TxManager) *GormAgentEventsRepo {
	return &GormAgentEventsRepo{tm: tm}
}

func (r *GormAgentEventsRepo) getDB(ctx context.Context) *gorm.DB {
	return r.tm.GetDB(ctx)
}

// AutoMigrate создаёт таблицу
func (r *GormAgentEventsRepo) Migrate(ctx context.Context) error {
	if err := r.getDB(ctx).WithContext(ctx).AutoMigrate(&AgentEventModel{}); err != nil {
		return err
	}
	return nil
}

func (r *GormAgentEventsRepo) Create(ctx context.Context, event *domain.AgentEvent) (domain.EventId, error) {
	model := FromDomain(event)

	if err := r.getDB(ctx).WithContext(ctx).Create(model).Error; err != nil {
		return domain.EventId(uuid.Nil), err
	}

	return domain.EventId(model.ID), nil
}
