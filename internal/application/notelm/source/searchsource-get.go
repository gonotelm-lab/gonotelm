package source

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"

	pkgcontext "github.com/gonotelm-lab/gonotelm/pkg/context"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type GetSearchSourceHandler struct {
	sourceSearchRepo sourcesearchrepo.Repository
	flow             flow.TaskClient

	parent *SearchSourceHandler
}

func (h *GetSearchSourceHandler) Handle(ctx context.Context, notebookId valobj.Id) (*entity.Search, error) {
	userId := pkgcontext.GetUserId(ctx)

	if err := h.parent.checkPermission(ctx, notebookId, userId); err != nil {
		return nil, err
	}

	search, err := h.sourceSearchRepo.Get(ctx, userId, notebookId)
	if err != nil {
		return nil, errors.WithMessagef(err, "get search source failed, user=%s, notebook=%s", userId, notebookId)
	}

	return search, nil
}
