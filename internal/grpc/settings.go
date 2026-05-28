package grpc

import (
	"bernard-user-service/internal/domain/entity"
	"bernard-user-service/internal/usecase"
	"context"
	"errors"
	"math"

	usersv1 "github.com/bernard-app/bernard-protos/pkg/users_v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (uh *UserHandler) UpdateSettings(ctx context.Context, req *usersv1.UpdateSettingsRequest) (*usersv1.UpdateSettingsResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	var update entity.UpdateSettings
	if req.Theme != nil {
		theme := int(req.GetTheme())
		update.Theme = &theme
	}

	update.TimeZone = req.Timezone
	update.Language = req.Lang

	updatedSettings, err := uh.uc.UpdateSettings(ctx, &update, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrSettingsNotFound) {
			return nil, status.Error(codes.NotFound, "settings not found")
		}
		
		return nil, status.Error(codes.Internal, "internal server error")
	}

	if updatedSettings.Theme > math.MaxInt32 || updatedSettings.Theme < math.MinInt32 {
		return nil, status.Error(codes.InvalidArgument, "invalid theme value")
	}
	
	grpcSettings := usersv1.Settings {
		UserId: userID.String(),
		Theme: int32(updatedSettings.Theme),
		Timezone: updatedSettings.TimeZone,
		Lang: updatedSettings.Language,
	}

	return &usersv1.UpdateSettingsResponse{Settings: &grpcSettings}, nil
}

func (uh *UserHandler) GetSettings(ctx context.Context, req *usersv1.GetSettingsRequest) (*usersv1.GetSettingsResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unautheticated")
	}

	settings, err := uh.uc.GetSettings(ctx, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrSettingsNotFound) {
			return nil, status.Error(codes.NotFound, "settings not found")
		}
		
		return nil, status.Error(codes.Internal, "internal server error")
	}

	if settings.Theme > math.MaxInt32 || settings.Theme < math.MinInt32 {
			return nil, status.Error(codes.InvalidArgument, "invalid theme value")
		}
	
	grpcSettings := usersv1.Settings{
		Theme: int32(settings.Theme),
		Timezone: settings.TimeZone,
		Lang: settings.Language,
	}

	return &usersv1.GetSettingsResponse{Settings: &grpcSettings}, nil
}