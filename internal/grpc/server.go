package grpc

import (
	"bernard-user-service/internal/usecase"
	"log/slog"

	usersv1 "github.com/bernard-app/bernard-protos/pkg/users_v1"
	"google.golang.org/grpc"
)

type TaskHandler struct {
	usersv1.UnimplementedTaskServiceServer
	uc  *usecase.UseCase
	log *slog.Logger
}

func Register(gRPC *grpc.Server, uc *usecase.UseCase, log *slog.Logger) *TaskHandler {
	th := &TaskHandler{
		uc:  uc,
		log: log,
	}
	usersv1.RegisterTaskServiceServer(gRPC, th)
	
	return th
}