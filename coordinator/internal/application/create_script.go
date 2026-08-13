package application

import (
	"context"
	"fmt"
	"os"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
)

const (
	scriptDir = "/opt/bt/scripts"
	agentPath = "/opt/bt/agent"
	cbUrl     = "http://coordinator:8081/callback"
	agentName = "bt-agent"
)

type CreateScriptCommand struct {
	Host     string
	User     string
	Password string
	Template string
}

type TemplatesStorage interface {
	Get(name string) ([]byte, error)
}

type SSHClient interface {
	EnsurePrivileged() error
	Run(cmd string) (string, error)
	RunPrivileged(cmd string) (string, error)
	UploadFile(remotePath string, content []byte, perm os.FileMode) error
	EnsureDir(path string) error
	Close() error
}

type SSHDialer interface {
	Dial(addr, user, password string) (SSHClient, error)
}

type AgentBinaryProvider interface {
	Get() ([]byte, error)
}

type CreateScriptHandler struct {
	dialer    SSHDialer
	templates TemplatesStorage
	agentBin  AgentBinaryProvider
	nodes     domain.NodesRepository
}

func NewCreateScriptHandler(dialer SSHDialer, templates TemplatesStorage, agentBin AgentBinaryProvider, nodes domain.NodesRepository) *CreateScriptHandler {
	return &CreateScriptHandler{dialer: dialer, templates: templates, agentBin: agentBin, nodes: nodes}
}

func (h *CreateScriptHandler) Handle(ctx context.Context, cmd CreateScriptCommand) error {
	client, err := h.dialer.Dial(cmd.Host, cmd.User, cmd.Password)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer client.Close()

	// привилегии проверяем один раз, до всех операций
	if err := client.EnsurePrivileged(); err != nil {
		return fmt.Errorf("insufficient privileges on %s: %w", cmd.Host, err)
	}

	tmpl, err := h.templates.Get(cmd.Template)
	if err != nil {
		return fmt.Errorf("template: %w", err)
	}

	if err := client.EnsureDir(scriptDir); err != nil {
		return fmt.Errorf("ensure script dir: %w", err)
	}

	scriptPath := fmt.Sprintf("%s/%s.sh", scriptDir, cmd.Template)
	if err := client.UploadFile(scriptPath, tmpl, 0755); err != nil { // +x сразу
		return fmt.Errorf("upload script: %w", err)
	}

	node, isNew, err := h.nodes.FindOrCreate(ctx, cmd.Host)
	if err != nil {
		return fmt.Errorf("load node: %w", err)
	}
	node.AddScript(cmd.Template, scriptPath)

	// агент ставим только на новом хосте — на уже обработанном достаточно
	// того, что новый файл лёг в директорию, которую auditd уже слушает
	if isNew {
		if err := h.installAgent(client); err != nil {
			return fmt.Errorf("install agent: %w", err)
		}
	}

	return h.nodes.Save(ctx, node)
}

func (h *CreateScriptHandler) installAgent(client SSHClient) error {
	bin, err := h.agentBin.Get() // []byte бинарника, собранного под linux/amd64
	if err != nil {
		return err
	}
	if err := client.UploadFile(agentPath, bin, 0755); err != nil {
		return err
	}
	// auditctl и запуск агента требуют привилегий RunPrivileged сам решит, нужен ли sudo, на основе того, что EnsurePrivileged уже подтвердил
	cmd := fmt.Sprintf(
		"nohup %s -dir=%s -callback=%s > /var/log/%s.log 2>&1 & disown",
		agentPath, scriptDir, cbUrl, agentName,
	)
	_, err = client.RunPrivileged(cmd)
	return err
}
