package source

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"

	pkgcontext "github.com/gonotelm-lab/gonotelm/pkg/context"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type RejectSearchSourceHandler struct {
	sourceSearchRepo sourcesearchrepo.Repository

	parent *SearchSourceHandler
}

func (h *RejectSearchSourceHandler) Handle(ctx context.Context, notebookId valobj.Id) error {
	userId := pkgcontext.GetUserId(ctx)

	if err := h.parent.checkPermission(ctx, notebookId, userId); err != nil {
		return err
	}

	_, err := h.sourceSearchRepo.Get(ctx, userId, notebookId)
	if err != nil {
		return errors.WithMessagef(err, "get search source failed, user=%s, notebook=%s", userId, notebookId)
	}

	// reject is deleting
	err = h.sourceSearchRepo.Delete(ctx, userId, notebookId)
	if err != nil {
		return errors.WithMessagef(err, "delete search source failed, notebook=%s", notebookId)
	}

	return nil
}
