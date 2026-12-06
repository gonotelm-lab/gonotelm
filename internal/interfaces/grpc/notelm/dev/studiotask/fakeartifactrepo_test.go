package studiotask

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	artifactentity "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/entity"
	artifactrepo "github.com/gonotelm-lab/gonotelm/internal/domain/artifact/repository"
)

var _ artifactrepo.Repository = (*fakeArtifactRepo)(nil)

type fakeArtifactRepo struct {
	findByIdFn func(ctx context.Context, id valobj.Id) (*artifactentity.Artifact, error)
}

func (f *fakeArtifactRepo) Create(context.Context, *artifactentity.Artifact) error {
	panic("not used")
}

func (f *fakeArtifactRepo) UpdateExisting(context.Context, *artifactentity.Artifact) (int64, error) {
	panic("not used")
}

func (f *fakeArtifactRepo) FindById(
	ctx context.Context,
	id valobj.Id,
) (*artifactentity.Artifact, error) {
	return f.findByIdFn(ctx, id)
}

func (f *fakeArtifactRepo) PageListByNotebookId(
	context.Context,
	valobj.Id,
	*artifactrepo.PageListSpec,
) ([]*artifactentity.Artifact, error) {
	panic("not used")
}

func (f *fakeArtifactRepo) PageListByStatus(
	context.Context,
	*artifactrepo.PageListByStatusSpec,
) ([]*artifactentity.Artifact, error) {
	panic("not used")
}

func (f *fakeArtifactRepo) DeleteById(context.Context, valobj.Id) error {
	panic("not used")
}

func (f *fakeArtifactRepo) DeleteByNotebookId(context.Context, valobj.Id) error {
	panic("not used")
}
