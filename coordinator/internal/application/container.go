package application

import "github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"

type Container struct {
	CreateScriptHandler *CreateScriptHandler

	ApplyAgentCallbackHandler *ApplyAgentCallbackHandler
}

func NewContainer(
	templates TemplatesStorage,
	sshDialer SSHDialer,
	agentBinary AgentBinaryProvider,
	nodes domain.NodesRepository,
	agentEvents domain.AgentEventsRepository,
) *Container {
	return &Container{
		CreateScriptHandler:       NewCreateScriptHandler(sshDialer, templates, agentBinary, nodes),
		ApplyAgentCallbackHandler: NewApplyAgentCallbackHandler(agentEvents),
	}
}
