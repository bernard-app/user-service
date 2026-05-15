package dicontainer

import (
	"bernard-user-service/internal/config"
	cronmodule "bernard-user-service/internal/cron"
	"bernard-user-service/internal/storage"
	"bernard-user-service/internal/usecase"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron"
)

type Container struct {
	Cfg     *config.Config
	Log     *slog.Logger
	DB      *storage.Storage
	Tx *storage.PgxTxManager
	Cron         *cronmodule.Cron
	UseCase *usecase.UseCase
}

func NewContainer(log *slog.Logger, cfg *config.Config) *Container {
	return &Container{
		Cfg: cfg,
		Log: log,
	}
}

func (c *Container) Init(ctx context.Context) error {
	var err error

	c.DB, err = storage.NewStorage(ctx, c.Cfg.Postgres.Addr)
	if err != nil {
		return fmt.Errorf("failed to init DB: %w", err)
	}

	c.Tx = storage.NewTxManager(c.DB.DB)

	c.UseCase = usecase.New(c.DB, c.Tx, c.Log)
	
	startCron := gocron.NewScheduler(time.UTC)
	c.Cron = cronmodule.New(c.Log, startCron, c.DB, 1000)

	_, err = c.Cron.Cron.Every(1).Day().At("03:00").Do(c.Cron.StartCron)
	if err != nil {
		return err
	}
	
	return nil
}