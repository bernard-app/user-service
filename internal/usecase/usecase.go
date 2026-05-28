package usecase

import (
	"bernard-user-service/internal/domain/entity"
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"
)

var (
	ErrUserExists       = errors.New("user already exists")
	ErrUserNotFound     = errors.New("user not found")
	ErrSettingsExists   = errors.New("settings already exists")
	ErrSettingsNotFound = errors.New("settings not found")
)

type TxManager interface {
	ReadWrite(ctx context.Context, fn func(ctxTx context.Context) error) error
}

type Storage interface {
	CreateUser(ctx context.Context, user *entity.User) (*entity.User, error)
	UpdateUserName(ctx context.Context, username string, userID uuid.UUID) (*entity.User, error)
	UpdateUserStatus(ctx context.Context, status string, userID uuid.UUID) (*entity.User, error)
	SoftDelete(ctx context.Context, userID uuid.UUID) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	GetUser(ctx context.Context, userID uuid.UUID) (*entity.User, error)
	GetUsersList(ctx context.Context, limit, offset uint64) ([]*entity.User, error)

	CreateSettings(ctx context.Context, settings *entity.Settings, userID uuid.UUID) (*entity.Settings, error)
	UpdateSettings(ctx context.Context, settings *entity.UpdateSettings, userID uuid.UUID) (*entity.Settings, error)
	GetSettings(ctx context.Context, userID uuid.UUID) (*entity.Settings, error)
}

type UseCase struct {
	db  Storage
	tx  TxManager
	log *slog.Logger
}

func New(db Storage, tx TxManager, log *slog.Logger) *UseCase {
	return &UseCase{db: db, tx: tx, log: log}
}
