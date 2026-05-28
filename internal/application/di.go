package application

import (
	"bernard-user-service/internal/config"
	cronmodule "bernard-user-service/internal/cron"
	"bernard-user-service/internal/storage"
	"bernard-user-service/internal/usecase"
	"context"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron"
)

type Container struct {
	cfg     *config.Config
	log     *slog.Logger
	db      *storage.Storage
	tx      *storage.PgxTxManager
	cron    *cronmodule.Cron
	usecase *usecase.UseCase
}

func NewContainer(log *slog.Logger, cfg *config.Config) *Container {
	return &Container{
		cfg: cfg,
		log: log,
	}
}

func (di *Container) DB(ctx context.Context) *storage.Storage {
	if di.db == nil {
		db, err := storage.NewStorage(ctx, di.cfg.Postgres.Addr)
		if err != nil {
			di.log.Error("failed to init DB", "error", err)
			panic("failed to init DB")
		}

		di.db = db
	}

	return di.db
}

func (di *Container) Tx(ctx context.Context) *storage.PgxTxManager {
	if di.tx == nil {
		di.tx = storage.NewTxManager(di.DB(ctx).DB)
	}

	return di.tx
}

func (di *Container) Cron() *cronmodule.Cron {
	if di.cron == nil {
		startCron := gocron.NewScheduler(time.UTC)
		di.cron = cronmodule.New(di.log, startCron, di.db, 1000)

		_, err := di.cron.Cron.Every(1).Day().At("03:00").Do(di.cron.StartCron)
		if err != nil {
			panic("failed to start cron")
		}
	}

	return di.cron
}

func (di *Container) UseCase(ctx context.Context) *usecase.UseCase {
	if di.usecase == nil {
		di.usecase = usecase.New(di.DB(ctx), di.Tx(ctx), di.log)
	}

	return di.usecase
}
