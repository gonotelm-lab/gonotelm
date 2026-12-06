package studiotask

import (
	"context"

	artifactapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/artifact"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/grpc/notelm/schema"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

type Deps struct {
	GetFlowTask *artifactapp.GetFlowTaskHandler
}

type Server struct {
	studiotaskv1.UnimplementedStudioTaskServiceServer

	getFlowTask *artifactapp.GetFlowTaskHandler
}

func NewServer(deps Deps) *Server {
	return &Server{getFlowTask: deps.GetFlowTask}
}

func (s *Server) GetFlowTask(
	ctx context.Context,
	req *studiotaskv1.GetFlowTaskRequest,
) (*studiotaskv1.GetFlowTaskResponse, error) {
	info, err := s.getFlowTask.Handle(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &studiotaskv1.GetFlowTaskResponse{Task: schema.ToProtoFlowTask(info)}, nil
}
