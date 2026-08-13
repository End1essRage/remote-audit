package di

import (
	"context"
	"log"

	"github.com/end1essrage/remote-bash-svc/coordinator/internal/application"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/config"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/domain"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/persistence/postgre"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/persistence/postgre/events"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/persistence/postgre/nodes"
	sshclient "github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/ssh"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/infrastructure/storage"
	httpsrv "github.com/end1essrage/remote-bash-svc/coordinator/internal/interfaces/http"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/interfaces/http/agent"
	"github.com/end1essrage/remote-bash-svc/coordinator/internal/interfaces/http/node"
	"github.com/end1essrage/remote-bash-svc/helpers/closer"
	"gorm.io/gorm"

	embed_binary "github.com/end1essrage/remote-bash-svc/agent-binary"
	embed_templates "github.com/end1essrage/remote-bash-svc/templates"
)

type diContainer struct {
	cfg     *config.Config
	rootCtx context.Context

	// контейнер с хендлерами бизнес логики
	container *application.Container

	// http сервера
	nodeHttpSrv     *httpsrv.Server
	callbackHttpSrv *httpsrv.Server

	// инфровые зависимости
	db              *gorm.DB
	txManager       postgre.TxManager
	nodesRepo       domain.NodesRepository
	agentEventsRepo domain.AgentEventsRepository
}

func newDiContainer(rootCtx context.Context) *diContainer {
	return &diContainer{rootCtx: rootCtx}
}

func (di *diContainer) Config() *config.Config {
	if di.cfg == nil {
		di.cfg = config.MustLoad()
	}
	return di.cfg
}

func (di *diContainer) Container() *application.Container {
	if di.container == nil {
		di.container = application.NewContainer(
			storage.NewFsStorage(embed_templates.FS),
			sshclient.Dialer{},
			storage.NewBinaryProvider(embed_binary.FS, di.Config().AGENT_BINARY_NAME),
			di.NodesRepository(),
			di.AgentEventsRepository(),
		)
	}
	return di.container
}

func (di *diContainer) NodeHttpSrv() *httpsrv.Server {
	if di.nodeHttpSrv == nil {
		srv, err := node.NewNodeServer("node-http", ":8080", node.NewNodeHandler(di.Container().CreateScriptHandler))
		if err != nil {
			panic(err)
		}

		closer.Add("node-http", func(ctx context.Context) error {
			return srv.Stop(ctx)
		})

		di.nodeHttpSrv = srv
	}
	return di.nodeHttpSrv
}

func (di *diContainer) CallbackHttpSrv() *httpsrv.Server {
	if di.callbackHttpSrv == nil {
		srv, err := agent.NewAgentCallbackServer("agent-cb-http", ":8081", agent.NewAgentCallbackHandler(di.Container().ApplyAgentCallbackHandler))
		if err != nil {
			panic(err)
		}

		closer.Add("agent-cb-http", func(ctx context.Context) error {
			return srv.Stop(ctx)
		})

		di.callbackHttpSrv = srv
	}
	return di.callbackHttpSrv
}

func (di *diContainer) DB() *gorm.DB {
	if di.db == nil {
		di.db = postgre.GetPoolClient(di.Config().POSTGRES_DSN)
	}

	closer.Add("postgres", func(ctx context.Context) error {
		sqlDB, err := di.db.DB()
		if err != nil {
			log.Fatalf("failed to get sql.DB: %v", err)
		}

		return sqlDB.Close()
	})

	return di.db
}

func (di *diContainer) TxManager() postgre.TxManager {
	if di.txManager == nil {
		di.txManager = postgre.NewGormTransactionManager(di.DB())
	}

	return di.txManager
}

func (di *diContainer) NodesRepository() domain.NodesRepository {
	if di.nodesRepo == nil {
		di.nodesRepo = nodes.NewGormNodesRepo(di.TxManager())
	}
	return di.nodesRepo
}

func (di *diContainer) AgentEventsRepository() domain.AgentEventsRepository {
	if di.agentEventsRepo == nil {
		di.agentEventsRepo = events.NewAgentEventsRepo(di.TxManager())
	}
	return di.agentEventsRepo
}
