package artifact

import (
	"context"

	artifactrepo "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type GetStudioTaskHandler struct {
	artifactRepo artifactrepo.Repository
	flow         flow.TaskClient
}

func NewGetStudioTaskHandler(
	artifactRepo artifactrepo.Repository,
	flowc flow.TaskClient,
) *GetStudioTaskHandler {
	return &GetStudioTaskHandler{artifactRepo: artifactRepo, flow: flowc}
}

func (h *GetStudioTaskHandler) Handle(ctx context.Context, artifactId string) (*StudioTaskView, error) {
	artifact, err := findArtifactForStudioTask(ctx, h.artifactRepo, artifactId)
	if err != nil {
		return nil, err
	}
	if artifact.FlowTaskId == "" {
		return nil, errors.ErrNoRecord.Msgf("studio task not found, artifact_id=%s", artifact.Id)
	}

	info, err := h.flow.Get(ctx, artifact.FlowTaskId)
	if err != nil {
		return nil, errors.WithMessagef(err, "get studio task failed, flow_task_id=%s", artifact.FlowTaskId)
	}

	return &StudioTaskView{ArtifactId: artifact.Id.String(), Task: info}, nil
}
