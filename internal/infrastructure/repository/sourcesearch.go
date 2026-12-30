package repository

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	searchentity "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	sourcesearcherrors "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/errors"
	sourcesearchrepo "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/repository"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/repository/mapper"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
)

type SourceSearchRepositoryImpl struct {
	sourceSearchStore database.SourceSearchStore
}

func NewSourceSearchRepository(
	sourceSearchStore database.SourceSearchStore,
) sourcesearchrepo.Repository {
	return &SourceSearchRepositoryImpl{sourceSearchStore: sourceSearchStore}
}

var _ sourcesearchrepo.Repository = &SourceSearchRepositoryImpl{}

func (r *SourceSearchRepositoryImpl) Create(
	ctx context.Context,
	search *searchentity.Search,
) error {
	sch, err := mapper.SourceSearchToSchema(search)
	if err != nil {
		return err
	}

	return r.sourceSearchStore.Create(ctx, sch)
}

func (r *SourceSearchRepositoryImpl) Update(
	ctx context.Context,
	search *searchentity.Search,
) error {
	sch, err := mapper.SourceSearchToSchema(search)
	if err != nil {
		return err
	}

	return r.sourceSearchStore.Update(ctx, sch)
}

func (r *SourceSearchRepositoryImpl) Get(
	ctx context.Context,
	userId valobj.Uid,
	notebookId valobj.Id,
) (*searchentity.Search, error) {
	sch, err := r.sourceSearchStore.Get(ctx, userId, notebookId)
	if err != nil {
		if errors.Is(err, errors.ErrNoRecord) {
			return nil, sourcesearcherrors.ErrSearchNotFound
		}
		return nil, err
	}

	return mapper.SourceSearchFromSchema(sch)
}

func (r *SourceSearchRepositoryImpl) Delete(
	ctx context.Context,
	userId valobj.Uid,
	notebookId valobj.Id,
) error {
	return r.sourceSearchStore.Delete(ctx, userId, notebookId)
}
