package nodes

import (
	"context"
	"errors"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
	postgre "github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/persistence/postgre"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GormNodesRepo struct {
	tm postgre.TxManager
}

func NewGormNodesRepo(tm postgre.TxManager) *GormNodesRepo {
	return &GormNodesRepo{tm: tm}
}

func (r *GormNodesRepo) getDB(ctx context.Context) *gorm.DB {
	return r.tm.GetDB(ctx)
}

// AutoMigrate создаёт таблицу
func (r *GormNodesRepo) Migrate(ctx context.Context) error {
	if err := r.getDB(ctx).WithContext(ctx).AutoMigrate(&NodeModel{}); err != nil {
		return err
	}
	return nil
}

func (r *GormNodesRepo) Create(ctx context.Context, node *domain.Node) (domain.NodeID, error) {
	model := FromDomain(node)

	if err := r.getDB(ctx).WithContext(ctx).Create(model).Error; err != nil {
		return domain.NodeID(uuid.Nil), err
	}

	return domain.NodeID(model.ID), nil
}
func (r *GormNodesRepo) Save(ctx context.Context, node *domain.Node) error {
	model := FromDomain(node)

	err := postgre.WithRetry(ctx, func() error {
		res := r.getDB(ctx).WithContext(ctx).
			Model(&NodeModel{}).
			Where("id = ?", model.ID).
			Updates(map[string]interface{}{
				"host":     model.Host,
				"user":     model.User,
				"scripts":  model.Scripts,
				"lastseen": model.Lastseen,
			})

		if res.Error != nil {
			return res.Error
		}

		if res.RowsAffected == 0 {
			return r.checkNodeExists(ctx, model.ID)
		}

		return nil
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNodeNotFound
		}
		return err
	}

	return nil
}

func (r *GormNodesRepo) checkNodeExists(ctx context.Context, nodeID uuid.UUID) error {
	var count int64
	err := r.getDB(ctx).WithContext(ctx).
		Model(&NodeModel{}).
		Where("id = ?", nodeID).
		Count(&count).Error

	if err != nil {
		return err
	}

	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *GormNodesRepo) FindByID(ctx context.Context, id domain.NodeID) (*domain.Node, error) {
	var m NodeModel

	err := postgre.WithRetry(ctx, func() error {
		return r.getDB(ctx).WithContext(ctx).Model(&NodeModel{}).
			First(&m, "id = ?", id).Error
	})

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNodeNotFound
		}
		return nil, err
	}

	return m.ToDomain(), nil
}

func (r *GormNodesRepo) FindOrCreate(ctx context.Context, host string) (*domain.Node, bool, error) {
	var m NodeModel

	if err := postgre.WithRetry(ctx, func() error {
		return r.getDB(ctx).WithContext(ctx).Model(&NodeModel{}).
			First(&m, "host = ?", host).Error
	}); err != nil {
		// любая ошибка кроме notFound
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, err
		}

		node := domain.NewNode(host)
		_, err := r.Create(ctx, node)
		if err != nil {
			return nil, false, err
		}

		return node, true, nil

	}

	return m.ToDomain(), false, nil
}
