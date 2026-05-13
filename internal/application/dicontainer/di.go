package dicontainer

import (
	"bernard-user-service/internal/config"
	"bernard-user-service/internal/storage"
	"bernard-user-service/internal/usecase"
	"context"
	"fmt"
	"log/slog"
)

type Container struct {
	Cfg     *config.Config
	Log     *slog.Logger
	DB      *storage.Storage
	Tx *storage.PgxTxManager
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

	return nil
}