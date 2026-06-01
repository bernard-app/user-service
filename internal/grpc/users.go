package grpc

import (
	"bernard-user-service/internal/domain/entity"
	"bernard-user-service/internal/usecase"
	"context"
	"errors"
	"math"

	usersint "github.com/bernard-app/bernard-protos/pkg/users_internal_v1"
	usersv1 "github.com/bernard-app/bernard-protos/pkg/users_v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (uih *UserInternalHandler) CreateUserProfile(ctx context.Context, req *usersint.CreateUserProfileRequest) (*usersint.CreateUserProfileResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid argument")
	}
	
	user := entity.User{
		ID: userID,
		Email: req.GetEmail(),
		Username: req.GetUsername(),
		Status: req.GetStatus(),
	}

	settings := entity.Settings{
		TimeZone: req.Timezone,
	}

	createdUser, err := uih.uc.CreateUserProfile(ctx, &user, &settings)
	if err != nil {
		if errors.Is(err, usecase.ErrUserExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		
		return nil, status.Error(codes.Internal, "Internal server error")
	}

	return &usersint.CreateUserProfileResponse{UserId: createdUser.ID.String()}, nil
}

func (uh *UserHandler) UpdateUserName(ctx context.Context, req *usersv1.UpdateUserNameRequest) (*usersv1.UpdateUserNameResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	updatedUser, err := uh.uc.UpdateUser(ctx, req.GetUsername(), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		
		return nil, status.Error(codes.Internal, "internal server error")
	}
	
	grpcUser := &usersv1.User{
		Id: userID.String(),
		Email: updatedUser.Email,
		Username: updatedUser.Username,
		Status: updatedUser.Status,
	}

	return &usersv1.UpdateUserNameResponse{User: grpcUser}, nil
}

func (uh *UserHandler) UpdateUserStatus(ctx context.Context, req *usersv1.UpdateUserStatusRequest) (*usersv1.UpdateUserStatusResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	user, err := uh.uc.UpdateUserStatus(ctx, req.GetStatus(), userID)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		
		return nil, status.Error(codes.Internal, "internal server error")
	}
	
	grpcUser := usersv1.User{
		Id: userID.String(),
		Email: user.Email,
		Username: user.Username,
		Status: user.Status,
	}

	return &usersv1.UpdateUserStatusResponse{User: &grpcUser}, nil
}

func (uih *UserInternalHandler) DeleteUserProfile(ctx context.Context, req *usersint.DeleteUserProfileRequest) (*usersint.DeleteUserProfileResponse, error) {
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return &usersint.DeleteUserProfileResponse{Success: false}, status.Error(codes.InvalidArgument, "invalid argument")
	}

	err = uih.uc.SoftDeleteUser(ctx, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		
		return &usersint.DeleteUserProfileResponse{Success: false}, status.Error(codes.Internal, "internal server error")
	}

	return &usersint.DeleteUserProfileResponse{Success: true}, nil
}

func (uh *UserHandler) GetUser(ctx context.Context, req *usersv1.GetUserRequest) (*usersv1.GetUserResponse, error) {
	userID, err := extractUserID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}

	user, err := uh.uc.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		
		return nil, status.Error(codes.Internal, "internal server error")
	}

	theme := user.Settings.Theme

	if theme > math.MaxInt32 || theme < math.MinInt32 {
		return nil, status.Error(codes.InvalidArgument, "invalid theme number")
	}
	
	grpcUser := usersv1.User{
		Id: userID.String(),
		Email: user.Email,
		Username: user.Username,
		Status: user.Status,
		Settings: &usersv1.Settings{
			Theme: int32(theme),
			Timezone: user.Settings.TimeZone,
			Lang: user.Settings.Language,
		},
	}

	return &usersv1.GetUserResponse{User: &grpcUser}, nil
}