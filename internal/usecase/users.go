package usecase

import (
	"bernard-user-service/internal/domain/entity"
	"context"

	"github.com/google/uuid"
)

func (u *UseCase) CreateUserProfile(ctx context.Context, user *entity.User, settings *entity.Settings) (*entity.User, error) {
	const op = "usecase.CreateUser"

	var createdUser *entity.User
	
	err := u.tx.ReadWrite(ctx, func(ctxTx context.Context) error {
		var err error 

		createdUser, err = u.db.CreateUser(ctxTx, user)
		if err != nil {
			return err
		}

		createdUser.Settings, err = u.db.CreateSettings(ctxTx, settings, user.ID)
		if err != nil {
			return err
		}
		
		return nil
	})
	if err != nil {
		u.log.Error("cannot create user", "op", op, "error", err)

		return nil, err
	}

	return createdUser, nil
}

func (u *UseCase) UpdateUser(ctx context.Context, username string, userID uuid.UUID) (*entity.User, error) {
	const op = "usecase.UpdateUser"

	updatedUser, err := u.db.UpdateUserName(ctx, username, userID)
	if err != nil {
		u.log.Error("cannot update user", "op", op, "error", err)

		return nil, err
	}

	return updatedUser, nil
}

func (u *UseCase) UpdateUserStatus(ctx context.Context, status string, userID uuid.UUID) (*entity.User, error) {
	const op = "usecase.UpdateUserStatus"

	updatedUser, err := u.db.UpdateUserStatus(ctx, status, userID)
	if err != nil {
		u.log.Error("cannot udpate user's status", "op", op, "error", err)

		return nil, err
	}

	return updatedUser, nil
}

func (u *UseCase) SoftDeleteUser(ctx context.Context, userID uuid.UUID) error {
	const op = "usecase.SoftDeleteUser"

	err := u.db.SoftDelete(ctx, userID)
	if err != nil {
		u.log.Error("cannot soft delete user", "op", op, "error", err)

		return err
	}

	return nil
}

func (u *UseCase) GetUser(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	const op = "usecase.GetUser"

	user, err := u.db.GetUser(ctx, userID)
	if err != nil {
		u.log.Error("cannot get user", "op", op, "error", err)

		return nil, err
	}

	return user, nil
}

func (u *UseCase) GetUsersList(ctx context.Context, limit, offset uint64) ([]*entity.User, error) {
	const op = "usecase.GetUsersList"

	users, err := u.db.GetUsersList(ctx, limit, offset)
	if err != nil {
		u.log.Error("cannot get users", "op", op, "error", err)

		return nil, err
	}
	
	return users, nil
}