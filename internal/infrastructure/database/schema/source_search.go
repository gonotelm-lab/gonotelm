package schema

import (
	"github.com/gonotelm-lab/gonotelm/internal/core/valobj"
	"github.com/gonotelm-lab/gonotelm/pkg/uuid"
)

type SourceSearch struct {
	UserId     valobj.Uid `gorm:"column:user_id;primaryKey"`
	NotebookId uuid.UUID  `gorm:"column:notebook_id;primaryKey"`
	SourceType string     `gorm:"column:source_type"`
	Kind       string     `gorm:"column:kind"`
	Query      string     `gorm:"column:query"`
	Result     []byte     `gorm:"column:result"`
	Status     string     `gorm:"column:status"`
	TaskId     string     `gorm:"column:task_id"`
	CreatedAt  int64      `gorm:"column:created_at"`
	UpdatedAt  int64      `gorm:"column:updated_at"`
}

func (SourceSearch) TableName() string {
	return "source_searches"
}
