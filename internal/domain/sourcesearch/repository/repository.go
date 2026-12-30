package repository

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
)

type Repository interface {
	Create(ctx context.Context, search *entity.Search) error
	Update(ctx context.Context, search *entity.Search) error
	Get(ctx context.Context, userId valobj.Uid, notebookId valobj.Id) (*entity.Search, error)
	Delete(ctx context.Context, userId valobj.Uid, notebookId valobj.Id) error
}
