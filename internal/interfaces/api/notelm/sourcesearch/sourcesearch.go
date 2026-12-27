package sourcesearch

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/application/notelm/source"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	"github.com/gonotelm-lab/gonotelm/internal/interfaces/api/notelm/schema"
	"github.com/gonotelm-lab/gonotelm/pkg/http"

	"github.com/cloudwego/hertz/pkg/app"
)

func (s *Server) SearchSources(ctx context.Context, c *app.RequestContext) {
	var req schema.SearchSourcesRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	searchTask, err := s.sourceSearchHandler.Handle(ctx, &source.SearchSourceCommand{
		NotebookId: req.NotebookId,
		Query:      req.Query,
		SearchKind: entity.SearchKind(req.SearchKind),
		SourceType: entity.SourceType(req.SourceType),
	})
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	http.OkResp(c, &schema.SearchSourcesResponse{
		TaskId:    searchTask.TaskId,
		Status:    searchTask.Status.String(),
		CreatedAt: searchTask.CreateTime.Value(),
	})
}

func (s *Server) PollSearchSourcesTask(ctx context.Context, c *app.RequestContext) {
	var req schema.PollSearchSourcesTaskRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	result, err := s.pollSourceSearchHandler.Handle(ctx, &source.PollSearchSourceCommand{
		TaskId:     req.TaskId,
		NotebookId: req.NotebookId,
	})
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	http.OkResp(c, &schema.PollSearchSourcesTaskResponse{Status: result.Status.String()})
}

func (s *Server) GetSearchSources(ctx context.Context, c *app.RequestContext) {
	var req schema.GetSearchSourcesRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	search, err := s.getSourceSearchHandler.Handle(ctx, req.NotebookId)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	http.OkResp(c, schema.ToGetSearchSourcesResponse(search))
}

func (s *Server) AcceptSearchSources(ctx context.Context, c *app.RequestContext) {
	var req schema.AcceptSearchSourceRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	err = s.acceptSourceSearchHanler.Handle(ctx, req.NotebookId)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	http.OkRespNoContent(c)
}

func (s *Server) RejectSearchSources(ctx context.Context, c *app.RequestContext) {
	var req schema.RejectSearchSourcesRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	err = s.rejectSourceSearchHandler.Handle(ctx, req.NotebookId)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	http.OkRespNoContent(c)
}

func (s *Server) CancelSearchSources(ctx context.Context, c *app.RequestContext) {
	var req schema.CancelSearchSourcesRequest
	err := c.BindAndValidate(&req)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	err = s.cancelSourceSearchHandler.Handle(ctx, req.NotebookId)
	if err != nil {
		http.ErrResp(c, err)
		return
	}

	http.OkRespNoContent(c)
}
