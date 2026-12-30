package source

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"

	pkgcontext "github.com/gonotelm-lab/gonotelm/pkg/context"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type CancelSearchSourceHandler struct {
	sourceSearchRepo sourcesearchrepo.Repository

	parent *SearchSourceHandler
}

// Handle 停止进行中的来源搜索：先取消 flow 任务，再删除搜索结果记录。
func (h *CancelSearchSourceHandler) Handle(ctx context.Context, notebookId valobj.Id) error {
	userId := pkgcontext.GetUserId(ctx)

	if err := h.parent.checkPermission(ctx, notebookId, userId); err != nil {
		return err
	}

	search, err := h.sourceSearchRepo.Get(ctx, userId, notebookId)
	if err != nil {
		return errors.WithMessagef(err, "get search source failed, user=%s, notebook=%s", userId, notebookId)
	}
	if search.TaskId == "" {
		return errors.ErrNoRecord.Msgf("search task not found, notebook=%s", notebookId)
	}

	if err := h.parent.flow.Cancel(ctx, search.TaskId); err != nil {
		return errors.WithMessagef(err, "cancel search source task failed, task_id=%s, notebook=%s", search.TaskId, notebookId)
	}

	if err := h.sourceSearchRepo.Delete(ctx, userId, notebookId); err != nil {
		return errors.WithMessagef(err, "delete search source failed, notebook=%s", notebookId)
	}

	return nil
}
