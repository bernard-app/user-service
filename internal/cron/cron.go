package cronmodule

import (
	"bernard-user-service/internal/domain/entity"
	"context"
	"log/slog"
	"sync"

	"github.com/go-co-op/gocron"
	"github.com/google/uuid"
)

type Storage interface {
	GetDeletedUsers(ctx context.Context, limit, offset uint64) ([]*entity.User, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type Cron struct {
	log     *slog.Logger
	Cron    *gocron.Scheduler
	Storage Storage
	limit uint64
}

func New(log *slog.Logger, cron *gocron.Scheduler, storage Storage, limit uint64) *Cron {
	return &Cron{log: log, Cron: cron, Storage: storage, limit: limit}
}

func (c *Cron) StartCron() {
	var offset uint64
	
	ctx := context.Background()

	c.log.Info("starting cron job")

	for {
		users, err := c.Storage.GetDeletedUsers(ctx, c.limit, offset)
		if err != nil {
			c.log.Error("failed to fetch deleted users")
		
			break
		}

		if len(users) == 0 {
			break
		}

		c.StartWorkers(ctx, users)

		c.log.Info("cron job finished", "offset", offset)
	}
}

func (c *Cron) StartWorkers(ctx context.Context, users []*entity.User) {
	wg := &sync.WaitGroup{}
	workerCount := 10

	jobs := make(chan *entity.User, workerCount)

	for range workerCount {
		wg.Go(func(){
			for user := range jobs {
				err := c.Storage.DeleteUser(ctx, user.ID)
				if err != nil {
					c.log.Error("failed to delete user", "error", err)
				}
			}
		})
	}

	go func() {
		defer close(jobs)

		for _, user := range users {
			select{
			case jobs <- user:
			case <- ctx.Done():
				return
			}
		}
	}()

	wg.Wait()

	c.log.Info("cron job finished")
}