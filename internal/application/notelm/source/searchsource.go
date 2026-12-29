package source

import (
	"context"
	"log/slog"

	"github.com/gonotelm-lab/gonotelm/internal/application/shared/contract"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	notebookservice "github.com/gonotelm-lab/gonotelm/internal/domain/notebook/service"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	domainerr "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/errors"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/flow"

	pkgcontext "github.com/gonotelm-lab/gonotelm/pkg/context"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/safe"
)

type SearchSourceHandler struct {
	sourceSearchRepo      sourcesearchrepo.Repository
	notebookAccessService *notebookservice.AccessService

	flow flow.TaskClient
}

func NewSearchSourceHandler(
	sourceSearchRepo sourcesearchrepo.Repository,
	flow flow.TaskClient,
	notebookAccessService *notebookservice.AccessService,
) *SearchSourceHandler {
	return &SearchSourceHandler{
		flow:                  flow,
		sourceSearchRepo:      sourceSearchRepo,
		notebookAccessService: notebookAccessService,
	}
}

func (s *SearchSourceHandler) DerivePollHandler() *PollSearchSourceHandler {
	return &PollSearchSourceHandler{
		sourceSearchRepo: s.sourceSearchRepo,
		flow:             s.flow,
		parent:           s,
	}
}

func (s *SearchSourceHandler) DeriveGetHandler() *GetSearchSourceHandler {
	return &GetSearchSourceHandler{
		sourceSearchRepo: s.sourceSearchRepo,
		flow:             s.flow,
		parent:           s,
	}
}

func (s *SearchSourceHandler) DeriveRejectHandler() *RejectSearchSourceHandler {
	return &RejectSearchSourceHandler{
		parent:           s,
		sourceSearchRepo: s.sourceSearchRepo,
	}
}

func (s *SearchSourceHandler) DeriveAcceptHandler() *AcceptSearchSourceHandler {
	return &AcceptSearchSourceHandler{
		parent:           s,
		sourceSearchRepo: s.sourceSearchRepo,
	}
}

func (s *SearchSourceHandler) DeriveCancelHandler() *CancelSearchSourceHandler {
	return &CancelSearchSourceHandler{
		parent:           s,
		sourceSearchRepo: s.sourceSearchRepo,
	}
}

type SearchSourceCommand struct {
	NotebookId valobj.Id
	Query      string
	SourceType entity.SourceType
	SearchKind entity.SearchKind

	userId valobj.Uid
}

func (c *SearchSourceCommand) createSearch() (*entity.Search, error) {
	var search *entity.Search
	switch c.SourceType {
	case entity.SourceTypeWeb:
		switch c.SearchKind {
		case entity.SearchKindFastResearch:
			search = entity.NewWebFastResearch(c.userId, c.NotebookId, c.Query)
		case entity.SearchKindDeepResearch:
			search = entity.NewWebDeepResearch(c.userId, c.NotebookId, c.Query)
		default:
			return nil, errors.ErrParams.Msgf("search kind %s not supported", c.SearchKind)
		}

	default:
		return nil, errors.ErrParams.Msgf("source type %s not supported", c.SourceType)
	}

	return search, nil
}

func (h *SearchSourceHandler) checkPermission(
	ctx context.Context,
	notebookId valobj.Id,
	userId valobj.Uid,
) error {
	access, err := h.notebookAccessService.Resolve(ctx, notebookId, userId)
	if err != nil {
		return errors.WithMessagef(err, "get note book failed, notebook_id=%s", notebookId)
	}
	if err := access.CanView(); err != nil {
		return err
	}
	if err := access.CanManageContent(); err != nil {
		return err
	}

	return nil
}

// 发起一次来源搜索 同一时间一个用户在一本笔记中只能有一次搜索 不论搜索是否已经结束
func (h *SearchSourceHandler) Handle(
	ctx context.Context,
	cmd *SearchSourceCommand,
) (*entity.Search, error) {
	userId := pkgcontext.GetUserId(ctx)
	cmd.userId = userId
	if err := h.checkPermission(ctx, cmd.NotebookId, cmd.userId); err != nil {
		return nil, err
	}

	current, err := h.sourceSearchRepo.Get(ctx, userId, cmd.NotebookId)
	if err != nil {
		if !errors.Is(err, domainerr.ErrSearchNotFound) {
			return nil, errors.WithMessagef(err, "get source search failed, notebook=%s", cmd.NotebookId)
		}
	}

	if current != nil {
		// 已经存在不能继续
		return nil, domainerr.ErrSearchAlreadyExists
	}

	search, err := cmd.createSearch()
	if err != nil {
		return nil, err
	}

	// create task
	input, err := (&contract.SourceSearchWorkerInput{
		UserId:     userId,
		Lang:       pkgcontext.GetLang(ctx),
		NotebookId: cmd.NotebookId,
		Query:      cmd.Query,
		SearchKind: cmd.SearchKind.String(),
		SourceType: cmd.SourceType.String(),
	}).Marshal()
	if err != nil {
		return nil, errors.WithMessagef(err, "marshal source search worker input failed, notebook=%s", cmd.NotebookId)
	}

	taskId, err := h.flow.Submit(ctx, contract.SourceSearchTaskType, input)
	if err != nil {
		return nil, errors.WithMessagef(err, "failed to submit worker task, notebook=%s", cmd.NotebookId)
	}

	search.BindTaskId(taskId)
	err = h.sourceSearchRepo.Create(ctx, search)
	if err != nil {
		// 失败尽可能取消task
		defer func() {
			safe.Go(ctx, "search-source-cancel-failure-save", func(ctx context.Context) {
				if err := h.flow.Cancel(ctx, taskId); err != nil {
					slog.ErrorContext(ctx, "search source cancel failure-save task err", slog.String("task_id", taskId))
				}
			})
		}()

		return nil, errors.WithMessagef(err, "save new search failed, notebook=%s", cmd.NotebookId)
	}

	return search, nil
}
