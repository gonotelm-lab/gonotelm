package postgres

import (
	"context"

	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database"
	"github.com/gonotelm-lab/gonotelm/internal/infrastructure/database/schema"
	"github.com/gonotelm-lab/gonotelm/pkg/sql"

	"gorm.io/gorm"
)

type SourceSearchStoreImpl struct {
	db *gorm.DB
}

var _ database.SourceSearchStore = &SourceSearchStoreImpl{}

func NewSourceSearchStoreImpl(db *gorm.DB) *SourceSearchStoreImpl {
	return &SourceSearchStoreImpl{db: db}
}

func (s *SourceSearchStoreImpl) Create(
	ctx context.Context,
	result *schema.SourceSearch,
) error {
	if err := s.db.WithContext(ctx).Create(result).Error; err != nil {
		return sql.WrapErr(err)
	}

	return nil
}

func (s *SourceSearchStoreImpl) Get(
	ctx context.Context,
	userId valobj.Uid,
	notebookId database.Id,
) (*schema.SourceSearch, error) {
	var result schema.SourceSearch
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND notebook_id = ?", userId, notebookId).
		Take(&result).Error
	if err != nil {
		return nil, sql.WrapErr(err)
	}

	return &result, nil
}

func (s *SourceSearchStoreImpl) Update(
	ctx context.Context,
	result *schema.SourceSearch,
) error {
	err := s.db.WithContext(ctx).
		Model(&schema.SourceSearch{}).
		Where("user_id = ? AND notebook_id = ?", result.UserId, result.NotebookId).
		Updates(map[string]any{
			"source_type": result.SourceType,
			"kind":        result.Kind,
			"query":       result.Query,
			"result":      result.Result,
			"status":      result.Status,
			"task_id":     result.TaskId,
			"updated_at":  result.UpdatedAt,
		}).Error
	if err != nil {
		return sql.WrapErr(err)
	}

	return nil
}

func (s *SourceSearchStoreImpl) Delete(
	ctx context.Context,
	userId valobj.Uid,
	notebookId database.Id,
) error {
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND notebook_id = ?", userId, notebookId).
		Delete(&schema.SourceSearch{}).Error
	if err != nil {
		return sql.WrapErr(err)
	}

	return nil
}
