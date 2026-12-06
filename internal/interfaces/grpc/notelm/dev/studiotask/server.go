package studiotask

import (
	"context"

	artifactapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/artifact"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/grpc/notelm/schema"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

// Deps Studio 任务接口所需依赖，由外层 notelm.Deps 裁剪后传入。
type Deps struct {
	FlowClient flow.TaskClient
}

type Server struct {
	studiotaskv1.UnimplementedStudioTaskServiceServer

	getStudioTask    *artifactapp.GetStudioTaskHandler
	cancelStudioTask *artifactapp.CancelStudioTaskHandler
}

func NewServer(deps Deps) *Server {
	return &Server{
		getStudioTask:    artifactapp.NewGetStudioTaskHandler(deps.FlowClient),
		cancelStudioTask: artifactapp.NewCancelStudioTaskHandler(deps.FlowClient),
	}
}

func (s *Server) GetStudioTask(
	ctx context.Context,
	req *studiotaskv1.GetStudioTaskRequest,
) (*studiotaskv1.GetStudioTaskResponse, error) {
	info, err := s.getStudioTask.Handle(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &studiotaskv1.GetStudioTaskResponse{Task: schema.ToProtoStudioTask(info)}, nil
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
