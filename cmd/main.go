package main

import (
	"bernard-user-service/internal/application"
	"bernard-user-service/internal/config"
	logger "bernard-user-service/utils"
	"context"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.MustLoadConfig()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	log := logger.SetupLogger(cfg.Env)

	app := application.NewApplication(cfg, log)

	app.MustRun(ctx)

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	<-shutdown

	cancel()
	app.Shutdown()
}