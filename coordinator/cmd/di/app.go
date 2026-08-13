package di

import (
	"context"

	"github.com/end1essrage/remote-bash-svc/helpers/closer"
	"github.com/end1essrage/remote-bash-svc/helpers/logger"
)

type App struct {
	diContainer *diContainer
}

func NewApp(rootCtx context.Context) *App {
	a := &App{
		diContainer: newDiContainer(rootCtx),
	}

	a.initDeps()

	return a
}

func (a *App) initDeps() {
	inits := []func(){
		a.initLogger,
		a.migrateDBs,
	}

	for _, fn := range inits {
		fn()
	}
}

func (a *App) initLogger() {
	logger.New("coordinator", true, true)
}

type table interface {
	Migrate(ctx context.Context) error
}

func (a *App) migrateDBs() {
	if a.diContainer.Config().MIGRATE {
		if err := a.diContainer.NodesRepository().(table).Migrate(context.TODO()); err != nil {
			panic(err)
		}
		if err := a.diContainer.AgentEventsRepository().(table).Migrate(context.TODO()); err != nil {
			panic(err)
		}
	}
}

func (a *App) Run() error {
	// runs node server
	a.diContainer.NodeHttpSrv().Start()

	// runs server for callbacks
	a.diContainer.CallbackHttpSrv().Start()

	return nil
}

func (a *App) Stop(shutdownCtx context.Context) error {
	l := logger.Log("app", "Stop")
	l.Info("stopping app")

	// 3. Очищаем ресурсы
	if err := closer.CloseAll(shutdownCtx); err != nil {
		l.Errorf("application shutdown error: %v", err)
	}
	l.Info("resorces closed")

	return nil
}
