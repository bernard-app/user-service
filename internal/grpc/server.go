package grpc

import (
	"bernard-user-service/internal/usecase"

	usersint "github.com/bernard-app/bernard-protos/pkg/users_internal_v1"
	usersv1 "github.com/bernard-app/bernard-protos/pkg/users_v1"
	"google.golang.org/grpc"
)

type UserHandler struct {
	usersv1.UnimplementedUserServiceServer
	uc  *usecase.UseCase
}

type UserInternalHandler struct {
	usersint.UnimplementedUsersInternalServiceServer
	uc *usecase.UseCase
}

func Register(gRPC *grpc.Server, uc *usecase.UseCase) {
	uh := &UserHandler{
		uc:  uc,
	}

	uih := &UserInternalHandler{
		uc: uc,
	}
	
	usersv1.RegisterUserServiceServer(gRPC, uh)
	usersint.RegisterUsersInternalServiceServer(gRPC, uih)
}