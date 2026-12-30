package source

import (
	"context"
	"log/slog"

	"github.com/gonotelm-lab/gonotelm/internal/application/shared/contract"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"

	pkgcontext "github.com/gonotelm-lab/gonotelm/pkg/context"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/slices"

	"github.com/bytedance/sonic"
	"github.com/gonotelm-lab/flow/client/task/v2"
)

type PollSearchSourceHandler struct {
	sourceSearchRepo sourcesearchrepo.Repository
	flow             flow.TaskClient

	parent *SearchSourceHandler
}

type PollSearchSourceCommand struct {
	TaskId     string
	NotebookId valobj.Id

	userId valobj.Uid
}

type PollSearchSourceResult struct {
	Status entity.SearchStatus
	TaskId string
	Result *entity.SearchResult
}

func (h *PollSearchSourceHandler) Handle(ctx context.Context, cmd *PollSearchSourceCommand) (*PollSearchSourceResult, error) {
	userId := pkgcontext.GetUserId(ctx)
	cmd.userId = userId

	if err := h.parent.checkPermission(ctx, cmd.NotebookId, userId); err != nil {
		return nil, err
	}

	search, err := h.sourceSearchRepo.Get(ctx, userId, cmd.NotebookId)
	if err != nil {
		return nil, errors.WithMessagef(err, "get search source failed, user=%s, notebook=%s", userId, cmd.NotebookId)
	}
	if err := search.SameTask(cmd.TaskId); err != nil {
		return nil, err
	}
	flowTask, err := h.flow.Get(ctx, search.TaskId)
	if err != nil {
		return nil, errors.WithMessagef(err, "get flow task failed, id=%s", search.TaskId)
	}
	// 检查状态是否完成 是成功还是失败 依据此更新search的状态
	needUpdate := false
	switch flowTask.State {
	case flow.TaskStateDone:
		// success
		var workerOutput contract.SourceSearchWorkerOutput
		err = sonic.Unmarshal(flowTask.Result, &workerOutput)
		if err != nil {
			slog.ErrorContext(ctx, "unmarshal source search task output err, task_id=%s, notebook%s", cmd.TaskId, cmd.NotebookId)
			search.MarkFailure() // worker结果解析失败 一般都是有问题 这里直接失败
		} else {
			searchResultItems := slices.Map(workerOutput.Items,
				func(item *contract.SourceSearchWorkerOuputItem) *entity.SearchItem {
					return &entity.SearchItem{
						Url:     item.Url,
						Title:   item.Title,
						Content: item.Content,
						Summary: item.Summary,
					}
				})
			search.MarkSuccess(&entity.SearchResult{Items: searchResultItems})
		}
		needUpdate = true
	case flow.TaskStateFailed, task.StateCancelled:
		// failure
		search.MarkFailure()
		needUpdate = true
	default:
		// treat as running
	}

	if needUpdate {
		if err := h.sourceSearchRepo.Update(ctx, search); err != nil {
			return nil, errors.WithMessagef(err, "update search source failed, user=%s, notebook=%s", userId, cmd.NotebookId)
		}
	}

	return &PollSearchSourceResult{
		TaskId: search.TaskId,
		Status: search.Status,
		Result: search.Result,
	}, nil
}
