// Релейка: принимает запросы вида /tg/<telegram-method-path>, проверяет
// токен клиента и проксирует запрос на api.telegram.org через локальный
// http-inbound xray. Транспорт — в internal/proxy, разбор пути и
// диспетчеризация с проверкой токена — в internal/gateway. main.go —
// только сборка зависимостей.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/end1essrage/remote-bash-svc/coordinator/cmd/di"
)

// main.go
// @title CoordinatorService
// @description This is the coordinator for agents and hosts
// @version 1.0.0
// @host localhost
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT Bearer token. Example: "Bearer {token}"

// @tag.name coordinator
// @tag.description Authentication operations
func main() {
	ctx, cancel := Context()
	app := di.NewApp(ctx)

	go func() {
		if err := app.Run(); err != nil {
			fmt.Printf("app runtime error %s", err.Error())
			cancel()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	if err := app.Stop(shutdownCtx); err != nil {
		fmt.Printf("app shutdown error %s", err.Error())
		os.Exit(1)
	}
}

func Context() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())

	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		select {
		case <-sigs:
			cancel()
		case <-ctx.Done():
		}
		signal.Stop(sigs)
		close(sigs)
	}()

	return ctx, cancel
}
