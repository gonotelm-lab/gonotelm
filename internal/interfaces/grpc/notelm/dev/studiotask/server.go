package studiotask

import (
	"context"

	artifactapp "github.com/gonotelm-lab/gonotelm/internal/application/notelm/artifact"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/grpc/notelm/schema"

	studiotaskv1 "github.com/gonotelm-lab/apis-go-client/apps/notelm/dev/studiotask/v1"
)

type Deps struct {
	GetStudioTask *artifactapp.GetStudioTaskHandler
}

type Server struct {
	studiotaskv1.UnimplementedStudioTaskServiceServer

	getStudioTask *artifactapp.GetStudioTaskHandler
}

func NewServer(deps Deps) *Server {
	return &Server{getStudioTask: deps.GetStudioTask}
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
