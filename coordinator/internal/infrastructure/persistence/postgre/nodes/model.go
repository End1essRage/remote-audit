package nodes

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
	"github.com/google/uuid"
)

type NodeModel struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Host string `gorm:"type:varchar(100);uniqueIndex;not null"`

	User string `gorm:"type:varchar(100);not null"`

	Scripts ScriptList `gorm:"type:jsonb"`

	Lastseen *time.Time `gorm:"type:time"`
}

func (NodeModel) TableName() string {
	return "nodes"
}

func (m *NodeModel) ToDomain() *domain.Node {
	return domain.HydrateNode(
		domain.NodeID(m.ID),
		m.Host,
		m.User,
		m.Scripts.ToDomain(),
		m.Lastseen,
	)
}

// Конвертация из домена
func FromDomain(node *domain.Node) *NodeModel {
	sl := make(ScriptList, 0)
	for _, s := range node.Scripts() {
		sl = append(sl, Script{Tempalte: s.Tempalte, Path: s.Path, CreatedAt: s.CreatedAt})
	}

	return &NodeModel{
		ID:       uuid.UUID(node.ID()),
		Host:     node.Host(),
		User:     node.User(),
		Scripts:  sl,
		Lastseen: node.Lastseen(),
	}
}

type Script struct {
	Tempalte  string    `json:"tempalte"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
}

type ScriptList []Script

func (sl ScriptList) ToDomain() []domain.Script {
	res := make([]domain.Script, 0, len(sl))
	for _, s := range sl {
		res = append(res, domain.Script{Tempalte: s.Tempalte, Path: s.Path, CreatedAt: s.CreatedAt})
	}

	return res
}

func (i ScriptList) Value() (driver.Value, error) {
	return json.Marshal(i)
}

func (i *ScriptList) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, i)
}
