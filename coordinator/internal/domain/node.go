package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrNodeNotFound = fmt.Errorf("node not found")

type NodeID uuid.UUID

// представляет собой одну машину на котороЙ мы развоарчиваем агент
type Node struct {
	id   NodeID
	host string
	user string

	scripts []Script

	lastseen *time.Time
}

// представляет собой один файл за которым мы следим на ноде и уведомления о котором получаем
type Script struct {
	Tempalte string
	Path     string

	CreatedAt time.Time
}

func NewNode(host string) *Node {
	return &Node{id: NodeID(uuid.New()), host: host, scripts: make([]Script, 0)}
}

func HydrateNode(id NodeID, host string, user string, scripts []Script, lastseen *time.Time) *Node {
	return &Node{id: id, host: host, user: user, scripts: scripts, lastseen: lastseen}
}

type NodesRepository interface {
	Create(ctx context.Context, node *Node) (NodeID, error)
	Save(ctx context.Context, node *Node) error
	FindByID(ctx context.Context, id NodeID) (*Node, error)

	FindOrCreate(ctx context.Context, host string) (*Node, bool, error) // флаг-новосозданная запись или нет
}

func (n *Node) AddScript(template, path string) {
	if n.scripts == nil {
		n.scripts = make([]Script, 0)
	}

	n.scripts = append(n.scripts, Script{Tempalte: template, Path: path, CreatedAt: time.Now()})
}

func (n *Node) ID() NodeID           { return n.id }
func (n *Node) Host() string         { return n.host }
func (n *Node) User() string         { return n.user }
func (n *Node) Scripts() []Script    { return n.scripts }
func (n *Node) Lastseen() *time.Time { return n.lastseen }
