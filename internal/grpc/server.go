package grpc

import (
	"bernard-user-service/internal/usecase"
	"log/slog"

	usersint "github.com/bernard-app/bernard-protos/pkg/users_internal_v1"
	usersv1 "github.com/bernard-app/bernard-protos/pkg/users_v1"
	"google.golang.org/grpc"
)

type UserHandler struct {
	usersv1.UnimplementedUserServiceServer
	uc  *usecase.UseCase
	log *slog.Logger
}

type UserInternalHandler struct {
	usersint.UnimplementedUsersInternalServiceServer
	uc *usecase.UseCase
	log *slog.Logger
}

func Register(gRPC *grpc.Server, uc *usecase.UseCase, log *slog.Logger) (*UserHandler, *UserInternalHandler) {
	uh := &UserHandler{
		uc:  uc,
		log: log,
	}

	uih := &UserInternalHandler{
		uc: uc,
		log: log,
	}
	
	usersv1.RegisterUserServiceServer(gRPC, uh)
	usersint.RegisterUsersInternalServiceServer(gRPC, uih)
	
	return uh, uih
}