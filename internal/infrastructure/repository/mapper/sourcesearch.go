package mapper

import (
	coreentity "github.com/gonotelm-lab/gonotelm/internal/core/entity"
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	searchentity "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database/schema"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"

	"github.com/vmihailenco/msgpack/v5"
)

func SourceSearchToSchema(search *searchentity.Search) (*schema.SourceSearch, error) {
	var result []byte
	if search.Result != nil {
		b, err := msgpack.Marshal(search.Result)
		if err != nil {
			return nil, errors.Wrap(errors.ErrSerde, err.Error())
		}
		result = b
	}

	return &schema.SourceSearch{
		UserId:     search.UserId,
		NotebookId: search.NotebookId,
		SourceType: search.SourceType.String(),
		Kind:       search.Kind.String(),
		Query:      search.Query,
		Result:     result,
		Status:     search.Status.String(),
		TaskId:     search.TaskId,
		CreatedAt:  search.CreateTime.Value(),
		UpdatedAt:  search.UpdateTime.Value(),
	}, nil
}

func SourceSearchFromSchema(sch *schema.SourceSearch) (*searchentity.Search, error) {
	var result searchentity.SearchResult
	if len(sch.Result) > 0 {
		if err := msgpack.Unmarshal(sch.Result, &result); err != nil {
			return nil, errors.Wrap(errors.ErrSerde, err.Error())
		}
	}

	return &searchentity.Search{
		// 表没有单独的 id 列，主键是 (user_id, notebook_id)，Id 留空
		Base: coreentity.Base{
			CreateTime: valobj.NewTimeFrom(sch.CreatedAt),
			UpdateTime: valobj.NewTimeFrom(sch.UpdatedAt),
		},
		UserId:     sch.UserId,
		NotebookId: valobj.Id(sch.NotebookId),
		SourceType: searchentity.SourceType(sch.SourceType),
		Kind:       searchentity.SearchKind(sch.Kind),
		Query:      sch.Query,
		Result:     &result,
		Status:     searchentity.SearchStatus(sch.Status),
		TaskId:     sch.TaskId,
	}, nil
}
