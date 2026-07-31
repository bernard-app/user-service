package usecase

import (
	"bernard-user-service/internal/domain/entity"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func (u *UseCase) CreateUserProfile(ctx context.Context, user *entity.User, settings *entity.Settings) (*entity.User, error) {
	const op = "usecase.CreateUser"

	var createdUser *entity.User
	
	err := u.TX.ReadWrite(ctx, func(ctxTx context.Context) error {
		var err error 

		createdUser, err = u.DB.CreateUser(ctxTx, user)
		if err != nil {
			if errors.Is(err, ErrUserExists) {
				return fmt.Errorf("%s: %w", op, ErrUserExists)
			}
			
			return fmt.Errorf("%s: %w", op, err)
		}

		createdUser.Settings, err = u.DB.CreateSettings(ctxTx, settings, createdUser.ID)
		if err != nil {
			if errors.Is(err, ErrSettingsExists) {
				return fmt.Errorf("%s: %w", op, ErrSettingsExists)
			}
			
			return fmt.Errorf("%s: %w", op, err)
		}
		
		return nil
	})
	if err != nil {
		u.Log.Error("cannot create user", "op", op, "error", err)

		return nil, err
	}

	return createdUser, nil
}

func (u *UseCase) UpdateUser(ctx context.Context, username string, userID uuid.UUID) (*entity.User, error) {
	const op = "usecase.UpdateUser"

	updatedUser, err := u.DB.UpdateUserName(ctx, username, userID)
	if err != nil {
		u.Log.Error("cannot update user", "op", op, "error", err)

		if errors.Is(err, ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		
		return nil, err
	}

	return updatedUser, nil
}

func (u *UseCase) UpdateUserStatus(ctx context.Context, status string, userID uuid.UUID) (*entity.User, error) {
	const op = "usecase.UpdateUserStatus"

	updatedUser, err := u.DB.UpdateUserStatus(ctx, status, userID)
	if err != nil {
		u.Log.Error("cannot udpate user's status", "op", op, "error", err)

		if errors.Is(err, ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		
		return nil, err
	}

	return updatedUser, nil
}

func (u *UseCase) SoftDeleteUser(ctx context.Context, userID uuid.UUID) error {
	const op = "usecase.SoftDeleteUser"

	err := u.DB.SoftDelete(ctx, userID)
	if err != nil {
		u.Log.Error("cannot soft delete user", "op", op, "error", err)

		if errors.Is(err, ErrUserNotFound) {
			return fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		
		return err
	}

	return nil
}

func (u *UseCase) GetUser(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	const op = "usecase.GetUser"

	user, err := u.DB.GetUser(ctx, userID)
	if err != nil {
		u.Log.Error("cannot get user", "op", op, "error", err)

		if errors.Is(err, ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrUserNotFound)
		}
		
		return nil, err
	}

	return user, nil
}

func (u *UseCase) GetUsersList(ctx context.Context, limit, offset uint64) ([]*entity.User, error) {
	const op = "usecase.GetUsersList"

	users, err := u.DB.GetUsersList(ctx, limit, offset)
	if err != nil {
		u.Log.Error("cannot get users", "op", op, "error", err)

		return nil, err
	}
	
	return users, nil
}