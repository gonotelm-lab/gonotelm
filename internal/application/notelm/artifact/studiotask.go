package artifact

import (
	"context"
	"strings"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	artifactentity "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/entity"
	artifactrepo "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

// StudioTaskView 是管理面查询 Studio 任务时返回的视图：artifact id + flow 任务信息。
type StudioTaskView struct {
	ArtifactId string
	Task       *flow.TaskInfo
}

func findArtifactForStudioTask(
	ctx context.Context,
	repo artifactrepo.Repository,
	artifactId string,
) (*artifactentity.Artifact, error) {
	artifactId = strings.TrimSpace(artifactId)
	if artifactId == "" {
		return nil, errors.ErrParams.Msg("artifact id is required")
	}

	id, err := valobj.NewIdFromString(artifactId)
	if err != nil {
		return nil, errors.ErrParams.Msg("invalid artifact id")
	}

	artifact, err := repo.FindById(ctx, id)
	if err != nil {
		return nil, errors.WithMessagef(err, "get artifact failed, artifact_id=%s", artifactId)
	}

	return artifact, nil
}
