package artifact

import (
	"context"

	artifactrepo "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type CancelStudioTaskHandler struct {
	artifactRepo artifactrepo.Repository
	flow         flow.TaskClient
}

func NewCancelStudioTaskHandler(
	artifactRepo artifactrepo.Repository,
	flowc flow.TaskClient,
) *CancelStudioTaskHandler {
	return &CancelStudioTaskHandler{artifactRepo: artifactRepo, flow: flowc}
}

func (h *CancelStudioTaskHandler) Handle(ctx context.Context, artifactId string) error {
	artifact, err := findArtifactForStudioTask(ctx, h.artifactRepo, artifactId)
	if err != nil {
		return err
	}
	if artifact.FlowTaskId == "" {
		return errors.ErrNoRecord.Msgf("studio task not found, artifact_id=%s", artifact.Id)
	}

	if err := h.flow.Cancel(ctx, artifact.FlowTaskId); err != nil {
		return errors.WithMessagef(err, "cancel studio task failed, flow_task_id=%s", artifact.FlowTaskId)
	}

	return nil
}
