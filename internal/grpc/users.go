package grpc

import (
	"bernard-user-service/internal/domain/entity"
	"context"

	usersint "github.com/bernard-app/bernard-protos/pkg/users_internal_v1"
	usersv1 "github.com/bernard-app/bernard-protos/pkg/users_v1"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (uih *UserInternalHandler) CreateUserProfile(ctx context.Context, req *usersint.CreateUserProfileRequest) (*usersint.CreateUserProfileResponse, error) {
	const op = "grpc.CreateUserProfile"

	log := uih.log.With("op", op)
	
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		log.Error("cannot parse user id", "error", err.Error())

		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	
	user := entity.User{
		ID: userID,
		Email: req.GetEmail(),
		Username: req.GetUsername(),
		Status: *req.Status,
	}

	settings := entity.Settings{
		TimeZone: req.Timezone,
	}

	createdUser, err := uih.uc.CreateUserProfile(ctx, &user, &settings)
	if err != nil {
		log.Error("cannot create user profile", "error", err)

		return nil, status.Error(codes.Internal, "Internal server error")
	}

	return &usersint.CreateUserProfileResponse{UserId: createdUser.ID.String()}, nil
}

func (uh *UserHandler) UpdateUserName(ctx context.Context, req *usersv1.UpdateUserNameRequest) (*usersv1.UpdateUserNameResponse, error) {
	const op = "grpc.UpdateUser"
	
	log := uh.log.With("op", op)
	
	userID, err := extractUserID(ctx)
	if err != nil {
		log.Error("cannot extract user id", "error", err)

		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	updatedUser, err := uh.uc.UpdateUser(ctx, req.GetUsername(), userID)
	if err != nil {
		log.Error("cannot update user", "error", err)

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
	const op = "grpc.UpdateUserStatus"

	log := uh.log.With("op", op)

	userID, err := extractUserID(ctx)
	if err != nil {
		log.Error("cannot extract user id", "error", err)

		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	user, err := uh.uc.UpdateUserStatus(ctx, req.GetStatus(), userID)
	if err != nil {
		log.Error("cannot update user's status", "status", req.GetStatus(), "error", err)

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
	const op = "grpc.DeleteUser"

	log := uih.log.With("op", op)
	
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		log.Error("cannot parse user id", "error", err)

		return &usersint.DeleteUserProfileResponse{Success: false}, status.Error(codes.InvalidArgument, err.Error())
	}

	err = uih.uc.SoftDeleteUser(ctx, userID)
	if err != nil {
		log.Error("cannot delete user", "error", err)

		return &usersint.DeleteUserProfileResponse{Success: false}, status.Error(codes.Internal, "internal server error")
	}

	return &usersint.DeleteUserProfileResponse{Success: true}, nil
}

func (uh *UserHandler) GetUser(ctx context.Context, req *usersv1.GetUserRequest) (*usersv1.GetUserResponse, error) {
	const op = "grpc.GetUser"

	log := uh.log.With("op", op)
	
	userID, err := extractUserID(ctx)
	if err != nil {
		log.Error("cannot extract user id", "error", err)

		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	user, err := uh.uc.GetUser(ctx, userID)
	if err != nil {
		log.Error("cannot get user", "error", err)

		return nil, status.Error(codes.Internal, "internal server error")
	}
	
	grpcUser := usersv1.User{
		Id: userID.String(),
		Email: user.Email,
		Username: user.Username,
		Status: user.Status,
	}

	return &usersv1.GetUserResponse{User: &grpcUser}, nil
}