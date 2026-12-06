package studiotask

import (
	"context"

	artifactapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/artifact"
	artifactrepo "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/grpc/notelm/schema"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

type Deps struct {
	ArtifactRepo artifactrepo.Repository
	FlowClient   flow.TaskClient
}

type Server struct {
	studiotaskv1.UnimplementedStudioTaskServiceServer

	getStudioTask    *artifactapp.GetStudioTaskHandler
	cancelStudioTask *artifactapp.CancelStudioTaskHandler
}

func NewServer(deps Deps) *Server {
	return &Server{
		getStudioTask:    artifactapp.NewGetStudioTaskHandler(deps.ArtifactRepo, deps.FlowClient),
		cancelStudioTask: artifactapp.NewCancelStudioTaskHandler(deps.ArtifactRepo, deps.FlowClient),
	}
}

func (s *Server) GetStudioTask(
	ctx context.Context,
	req *studiotaskv1.GetStudioTaskRequest,
) (*studiotaskv1.GetStudioTaskResponse, error) {
	view, err := s.getStudioTask.Handle(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &studiotaskv1.GetStudioTaskResponse{
		Task: schema.ToProtoStudioTask(view.ArtifactId, view.Task),
	}, nil
}

func (s *Server) CancelStudioTask(
	ctx context.Context,
	req *studiotaskv1.CancelStudioTaskRequest,
) (*studiotaskv1.CancelStudioTaskResponse, error) {
	if err := s.cancelStudioTask.Handle(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &studiotaskv1.CancelStudioTaskResponse{}, nil
}
