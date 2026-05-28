package usecase

import (
	"bernard-user-service/internal/domain/entity"
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

func (u *UseCase) UpdateSettings(ctx context.Context, update *entity.UpdateSettings, userID uuid.UUID) (*entity.Settings, error) {
 	const op = "usecase.UpdateSettings"

  	log := u.log.With(slog.String("op", op))
  
  	settings, err := u.db.UpdateSettings(ctx, update, userID)
    if err != nil {
    	if errors.Is(err, ErrSettingsNotFound) {
     		log.Error("settings not found", "error", err)
     
     		return nil, fmt.Errorf("%s: %w", op, ErrSettingsNotFound)
     	}
      
    	log.Error("cannot update settings", "error", err)

     	return nil, err
    }
   
    return settings, nil
}

func (u *UseCase) GetSettings(ctx context.Context, userID uuid.UUID) (*entity.Settings, error) {
	const op = "usecase.GetSettings"

	settings, err := u.db.GetSettings(ctx, userID)
	if err != nil {
		u.log.Error("cannot get settings", "op", op, "error", err)

		if errors.Is(err, ErrSettingsNotFound) {
			return nil, fmt.Errorf("%s: %w", op, ErrSettingsNotFound)
		}
		
		return nil, err
	}

	return settings, nil
}