package entity

import (
	core "github.com/gonotelm-lab/gonotelm/internal/core/entity"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	domainerr "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/errors"

	pkgerr "github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type SearchItem struct {
	Url     string `json:"url"               msgpack:"a"`
	Title   string `json:"title"             msgpack:"b"`
	Content string `json:"content,omitempty" msgpack:"c,omitempty"`
	Summary string `json:"summary,omitempty" msgpack:"summary,omitempty"`
}

type SearchResult struct {
	Items []*SearchItem `json:"items,omitempty" msgpack:"a,omitempty"`
}

type Search struct {
	core.Base

	UserId     valobj.Uid
	NotebookId valobj.Id
	SourceType SourceType // web or others
	Kind       SearchKind // fast or deep
	Query      string
	Result     *SearchResult
	Status     SearchStatus
	TaskId     string
}

func (s *Search) BindTaskId(taskId string) {
	s.TaskId = taskId
}

func (s *Search) Acceptable() error {
	if s == nil {
		return pkgerr.ErrInner.Msg("search is nil")
	}

	if !s.Status.IsSuccess() {
		return domainerr.ErrSearchUnAcceptable
	}

	if len(s.Result.Items) <= 0 {
		return domainerr.ErrSearchUnAcceptable.Msg("search unacceptable due to empty items")
	}

	return nil
}

func (s *Search) MarkSuccess(r *SearchResult) {
	s.Status = SearchStatusSuccess
	s.Result = r
	s.UpdateTime = valobj.NewTime()
}

func (s *Search) MarkFailure() {
	s.Status = SearchStatusFailure
	s.UpdateTime = valobj.NewTime()
	s.Result = nil
}

func (s *Search) SameTask(taskId string) error {
	if s.TaskId == taskId {
		return nil
	}

	return domainerr.ErrSearchTaskMismatch
}

func NewWebFastResearch(userId valobj.Uid, notebookId valobj.Id, query string) *Search {
	return &Search{
		Base: core.NewBase(),

		UserId:     userId,
		NotebookId: notebookId,
		SourceType: SourceTypeWeb,
		Kind:       SearchKindFastResearch,
		Query:      query,
		Status:     SearchStatusInited,
	}
}

func NewWebDeepResearch(userId valobj.Uid, notebookId valobj.Id, query string) *Search {
	return &Search{
		Base: core.NewBase(),

		UserId:     userId,
		NotebookId: notebookId,
		SourceType: SourceTypeWeb,
		Kind:       SearchKindDeepResearch,
		Query:      query,
		Status:     SearchStatusInited,
	}
}
