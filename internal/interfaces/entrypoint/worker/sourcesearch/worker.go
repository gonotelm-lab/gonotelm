package sourcesearch

import (
	"context"

	"github.com/bytedance/sonic"
	"github.com/gonotelm-lab/gonotelm/internal/application/shared/contract"
	"github.com/gonotelm-lab/gonotelm/internal/application/worker/sourcesearch"
	"github.com/gonotelm-lab/gonotelm/internal/application/worker/sourcesearch/fastresearch"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/entrypoint/worker/shared"
	pkgctx "github.com/gonotelm-lab/gonotelm/pkg/context"
	"github.com/gonotelm-lab/gonotelm/pkg/slices"
	"github.com/gonotelm-lab/gonotelm/pkg/trace"

	flowworker "github.com/gonotelm-lab/flow/client/worker"
)

func Register(c *flowworker.Client, deps sourcesearch.Deps) {
	worker := worker{
		deps: deps,
		fast: fastresearch.New(deps.WebSearcher, deps.LLMGateway),
	}

	flowworker.RegisterTypedResult(c, worker.handle)
}

type worker struct {
	deps sourcesearch.Deps

	fast *fastresearch.FastResearcher
}

func (w *worker) handle(ctx context.Context, in contract.SourceSearchWorkerInput) (flowworker.Result, error) {
	if err := in.Validate(); err != nil {
		return shared.ParamErrorResult("args invalid: %v", err), nil
	}

	ctx = trace.RestoreReqIdFromTrace(ctx)
	ctx = pkgctx.WithUserId(ctx, in.UserId)
	ctx = pkgctx.WithLang(ctx, in.Lang)

	// 处理search
	switch entity.SearchKind(in.SearchKind) {
	case entity.SearchKindFastResearch:
		ctx = pkgctx.WithScene(ctx, pkgctx.FastResearchScene, in.NotebookId.String())
		return w.handleFastResearch(ctx, in)
	case entity.SearchKindDeepResearch:
		// ctx = pkgctx.WithScene(ctx, pkgctx.DeepResearchScene, in.NotebookId.String())
		return shared.ParamErrorResult("stay tuned"), nil
	default:
		return shared.ParamErrorResult("impossible search kind here"), nil
	}
}

func (w *worker) handleFastResearch(ctx context.Context, in contract.SourceSearchWorkerInput) (flowworker.Result, error) {
	resp, err := w.fast.Search(ctx, &fastresearch.SearchQuery{
		NotebookId: in.NotebookId,
		Query:      in.Query,
		Count:      in.Count,
	})
	if err != nil {
		return flowworker.ErrorResult{
			Data:      []byte("fast research err: " + err.Error()),
			SkipRetry: true,
		}, nil
	}

	output := contract.SourceSearchWorkerOutput{
		Items: slices.Map(resp.Items, func(t *fastresearch.SearchItem) *contract.SourceSearchWorkerOuputItem {
			return &contract.SourceSearchWorkerOuputItem{
				Url:     t.Url,
				Title:   t.Title,
				Summary: t.Summary,
				// Content: t.Content, // we do not need content here
			}
		}),
	}

	data, err := sonic.Marshal(&output)
	if err != nil {
		return flowworker.ErrorResult{
			Data:      []byte("marshal output err: " + err.Error()),
			SkipRetry: true,
		}, nil
	}

	return flowworker.OkResult{
		Data: data,
	}, nil
}
