package schema

import (
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"

	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/gonotelm-lab/gonotelm/pkg/slices"
	"github.com/gonotelm-lab/gonotelm/pkg/uuid"
)

type SearchSourcesRequest struct {
	NotebookId uuid.UUID `path:"id,required"`
	Query      string    `json:"query,required"`
	SearchKind string    `json:"search_kind,required"` // fast-research or deep-research
	SourceType string    `json:"source_type,required"`
}

func (r *SearchSourcesRequest) Validate() error {
	if r == nil {
		return errors.ErrParams.Msg("req is nil")
	}

	if len(r.Query) == 0 {
		return errors.ErrParams.Msg("query empty")
	}

	if !entity.IsSearchKindSupported(r.SearchKind) {
		return errors.ErrParams.Msg("unknown search kind")
	}
	if !entity.IsSourceTypeSupported(r.SourceType) {
		return errors.ErrParams.Msg("unknown source type")
	}

	return nil
}

type SearchSourcesResponse struct {
	TaskId    string `json:"task_id"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"created_at"`
}

type PollSearchSourcesTaskRequest struct {
	TaskId     string    `path:"task_id,required"`
	NotebookId uuid.UUID `path:"id,required"`
}

type PollSearchSourcesTaskResponse struct {
	Status string `json:"status"`
}

type GetSearchSourcesRequest struct {
	NotebookId uuid.UUID `path:"id,required"`
}

type SearchSourceItem struct {
	Url     string `json:"url"`
	Title   string `json:"title"`
	Content string `json:"content,omitempty"`
	Summary string `json:"summary,omitempty"`
}

type GetSearchSourcesResponse struct {
	Query      string              `json:"query"`
	SourceType string              `json:"source_type"`
	SearchKind string              `json:"search_kind"`
	Status     string              `json:"status"`
	TaskId     string              `json:"task_id"`
	Items      []*SearchSourceItem `json:"items"`
	CreatedAt  int64               `json:"created_at"`
	UpdatedAt  int64               `json:"updated_at"`
}

func ToGetSearchSourcesResponse(search *entity.Search) *GetSearchSourcesResponse {
	if search == nil {
		return nil
	}

	var resultItems []*entity.SearchItem
	if search.Result != nil {
		resultItems = search.Result.Items
	}
	items := slices.Map(resultItems, func(item *entity.SearchItem) *SearchSourceItem {
		if item == nil {
			return nil
		}
		return &SearchSourceItem{
			Url:     item.Url,
			Title:   item.Title,
			Content: item.Content,
			Summary: item.Summary,
		}
	})

	return &GetSearchSourcesResponse{
		Query:      search.Query,
		SourceType: search.SourceType.String(),
		SearchKind: search.Kind.String(),
		Status:     search.Status.String(),
		TaskId:     search.TaskId,
		Items:      items,
		CreatedAt:  search.CreateTime.Value(),
		UpdatedAt:  search.UpdateTime.Value(),
	}
}

type AcceptSearchSourceRequest struct {
	NotebookId uuid.UUID `path:"id,required"`
}

type RejectSearchSourcesRequest struct {
	NotebookId uuid.UUID `path:"id,required"`
}

type CancelSearchSourcesRequest struct {
	NotebookId uuid.UUID `path:"id,required"`
}
