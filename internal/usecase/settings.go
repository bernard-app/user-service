package usecase

import (
	"bernard-user-service/internal/domain/entity"
	"context"

	"github.com/google/uuid"
)

func (u *UseCase) UpdateSettings(ctx context.Context, update *entity.UpdateSettings, userID uuid.UUID) (*entity.Settings, error) {
 	const op = "usecase.UpdateSettings"
  
  	settings, err := u.db.UpdateSettings(ctx, update, userID)
    if err != nil {
    	u.log.Error("cannot update settings", "op", op, "error", err)

     	return nil, err
    }
   
    return settings, nil
}

func (u *UseCase) GetSettings(ctx context.Context, userID uuid.UUID) (*entity.Settings, error) {
	const op = "usecase.GetSettings"

	settings, err := u.db.GetSettings(ctx, userID)
	if err != nil {
		u.log.Error("cannot get settings", "op", op, "error", err)
	
		return nil, err
	}

	return settings, nil
}