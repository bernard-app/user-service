package application

import (
	"bernard-user-service/internal/application/dicontainer"
	"bernard-user-service/internal/config"
	srv "bernard-user-service/internal/grpc"
	"context"
	"log/slog"
	"net"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Application struct {
	cfg        *config.Config
	log        *slog.Logger
	container  *dicontainer.Container
	grpcServer *grpc.Server
	wg         *sync.WaitGroup
}

func NewApplication(cfg *config.Config, log *slog.Logger) *Application {
	return &Application{
		cfg:       cfg,
		log:       log,
		container: dicontainer.NewContainer(log, cfg),
		wg:        &sync.WaitGroup{},
	}
}

func (a *Application) MustRun(ctx context.Context) {
	err := a.Run(ctx)
	if err != nil {
		panic(err)
	}
}

func (a *Application) Run(ctx context.Context) error {
	err := a.container.Init(ctx)
	if err != nil {
		a.log.Error("failed to init dependencies dicontainer", "error", err)
		
		return err
	}

	listener, err := net.Listen("tcp", a.cfg.HTTPServer.Address)
	if err != nil {
		a.log.Error("failed to listen", "error", err)
	
		return err
	}

	a.grpcServer = grpc.NewServer()

	srv.Register(a.grpcServer, a.container.UseCase, a.log)

	reflection.Register(a.grpcServer)
	
	a.wg.Go(
		func() {
			a.log.Info("Run: server started", "address", a.cfg.HTTPServer.Address)

			err := a.grpcServer.Serve(listener)
			if err != nil {
				a.log.Error("failed to serve", "error", err)
			}
		},
	)

	a.wg.Go(
		func() {
			a.log.Info("cron running")
			a.container.Cron.Cron.StartBlocking()
		},
	)

	return nil
}

func (a *Application) Shutdown() {
	a.log.Info("Shutdown")

	a.grpcServer.GracefulStop()
	err := a.container.DB.Close()
	if err != nil {
		a.log.Error("error closing DB connection")
	}

	a.container.Cron.Cron.Stop()
	
	a.wg.Wait()

	a.log.Info("Shutdown completed gracefully")
}