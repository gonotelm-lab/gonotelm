package repository

import (
	"context"
	"testing"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	searchentity "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/entity"
	sourcesearcherrors "github.com/gonotelm-lab/gonotelm/internal/domain/sourcesearch/errors"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database/schema"
	"github.com/gonotelm-lab/gonotelm/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeSourceSearchStore struct {
	rows      map[valobj.Uid]map[valobj.Id]*schema.SourceSearch
	created   int
	updated   int
	deleted   int
	getErr    error
	createErr error
	updateErr error
	deleteErr error
}

func newFakeSourceSearchStore() *fakeSourceSearchStore {
	return &fakeSourceSearchStore{rows: map[valobj.Uid]map[valobj.Id]*schema.SourceSearch{}}
}

func (f *fakeSourceSearchStore) Create(_ context.Context, row *schema.SourceSearch) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created++
	if f.rows[row.UserId] == nil {
		f.rows[row.UserId] = map[valobj.Id]*schema.SourceSearch{}
	}
	f.rows[row.UserId][valobj.Id(row.NotebookId)] = row
	return nil
}

func (f *fakeSourceSearchStore) Get(_ context.Context, userId valobj.Uid, notebookId database.Id) (*schema.SourceSearch, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	row, ok := f.rows[userId][notebookId]
	if !ok {
		return nil, errors.ErrNoRecord
	}
	return row, nil
}

func (f *fakeSourceSearchStore) Update(_ context.Context, row *schema.SourceSearch) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.updated++
	f.rows[row.UserId][valobj.Id(row.NotebookId)] = row
	return nil
}

func (f *fakeSourceSearchStore) Delete(_ context.Context, userId valobj.Uid, notebookId database.Id) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.deleted++
	delete(f.rows[userId], notebookId)
	return nil
}

func TestSourceSearchRepositoryCreate(t *testing.T) {
	store := newFakeSourceSearchStore()
	repo := NewSourceSearchRepository(store)
	ctx := t.Context()

	search := searchentity.NewWebFastResearch(valobj.NewUid(), valobj.NewId(), "first")
	require.NoError(t, repo.Create(ctx, search))
	assert.Equal(t, 1, store.created)
	assert.Equal(t, 0, store.updated)

	got, err := repo.Get(ctx, search.UserId, search.NotebookId)
	require.NoError(t, err)
	assert.Equal(t, "first", got.Query)
}

func TestSourceSearchRepositoryUpdate(t *testing.T) {
	store := newFakeSourceSearchStore()
	repo := NewSourceSearchRepository(store)
	ctx := t.Context()

	search := searchentity.NewWebFastResearch(valobj.NewUid(), valobj.NewId(), "first")
	require.NoError(t, repo.Create(ctx, search))

	search.Query = "second"
	require.NoError(t, repo.Update(ctx, search))
	assert.Equal(t, 1, store.created)
	assert.Equal(t, 1, store.updated)

	got, err := repo.Get(ctx, search.UserId, search.NotebookId)
	require.NoError(t, err)
	assert.Equal(t, "second", got.Query)
}

func TestSourceSearchRepositoryDelete(t *testing.T) {
	store := newFakeSourceSearchStore()
	repo := NewSourceSearchRepository(store)
	ctx := t.Context()

	search := searchentity.NewWebFastResearch(valobj.NewUid(), valobj.NewId(), "q")
	require.NoError(t, repo.Create(ctx, search))

	require.NoError(t, repo.Delete(ctx, search.UserId, search.NotebookId))
	assert.Equal(t, 1, store.deleted)

	_, err := repo.Get(ctx, search.UserId, search.NotebookId)
	assert.ErrorIs(t, err, sourcesearcherrors.ErrSearchNotFound)
}

func TestSourceSearchRepositoryGetNotFound(t *testing.T) {
	store := newFakeSourceSearchStore()
	repo := NewSourceSearchRepository(store)

	_, err := repo.Get(t.Context(), valobj.NewUid(), valobj.NewId())
	assert.ErrorIs(t, err, sourcesearcherrors.ErrSearchNotFound)
}

func TestSourceSearchRepositoryPassesThroughStoreErrors(t *testing.T) {
	store := newFakeSourceSearchStore()
	repo := NewSourceSearchRepository(store)
	ctx := t.Context()
	search := searchentity.NewWebFastResearch(valobj.NewUid(), valobj.NewId(), "q")

	store.getErr = errors.ErrDatabase
	_, err := repo.Get(ctx, valobj.NewUid(), valobj.NewId())
	assert.ErrorIs(t, err, errors.ErrDatabase)
	store.getErr = nil

	store.createErr = errors.ErrDatabase
	err = repo.Create(ctx, search)
	assert.ErrorIs(t, err, errors.ErrDatabase)
	store.createErr = nil

	store.updateErr = errors.ErrDatabase
	err = repo.Update(ctx, search)
	assert.ErrorIs(t, err, errors.ErrDatabase)
	store.updateErr = nil

	store.deleteErr = errors.ErrDatabase
	err = repo.Delete(ctx, search.UserId, search.NotebookId)
	assert.ErrorIs(t, err, errors.ErrDatabase)
}
