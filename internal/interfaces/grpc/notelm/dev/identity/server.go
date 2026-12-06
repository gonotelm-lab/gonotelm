package identity

import (
	"context"

	userapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/identity/user"
	"github.com/gonotelm-lab/gonotelm/internal/core/adapter"
	identrepo "github.com/gonotelm-lab/gonotelm/internal/domain/identity/repository"
	identityservice "github.com/gonotelm-lab/gonotelm/internal/domain/identity/service"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/grpc/notelm/schema"

	identityv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/identity/v1"
)

type Server struct {
	identityv1.UnimplementedIdentityServiceServer

	getUser       *userapp.GetUserHandler
	setUserStatus *userapp.SetUserStatusHandler
}

// Deps 账号接口所需依赖，由外层 notelm.Deps 裁剪后传入。
type Deps struct {
	UserService *identityservice.UserService
	UserRepo    identrepo.UserRepository
	ObjectStore adapter.ObjectPublicURLer
}

func NewServer(deps Deps) *Server {
	return &Server{
		getUser:       userapp.NewGetUserHandler(deps.UserService, deps.ObjectStore),
		setUserStatus: userapp.NewSetUserStatusHandler(deps.UserService, deps.UserRepo, deps.ObjectStore),
	}
}

func (s *Server) GetUser(ctx context.Context, req *identityv1.GetUserRequest) (*identityv1.GetUserResponse, error) {
	view, err := s.getUser.Handle(ctx, &userapp.GetUserQuery{UserId: req.GetId()})
	if err != nil {
		return nil, err
	}

	return &identityv1.GetUserResponse{User: schema.ToProtoUser(view)}, nil
}

func (s *Server) SetUserStatus(
	ctx context.Context,
	req *identityv1.SetUserStatusRequest,
) (*identityv1.SetUserStatusResponse, error) {
	status, err := schema.FromProtoStatus(req.GetStatus())
	if err != nil {
		return nil, err
	}

	view, err := s.setUserStatus.Handle(ctx, &userapp.SetUserStatusCommand{
		UserId: req.GetId(),
		Status: status,
	})
	if err != nil {
		return nil, err
	}

	return &identityv1.SetUserStatusResponse{User: schema.ToProtoUser(view)}, nil
}
