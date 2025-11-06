package model

import (
	"fmt"
	"git.elitepro.ltd/micro-services/template/internal/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

// Template 模板
type Template struct {
	ID uuid.UUID `gorm:"column:id;type:uuid;primarykey"`

	Data string `gorm:"column:data;type:text;not null"`

	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (t *Template) BeforeCreate(_ *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.Must(uuid.NewV7())
	}
	return nil
}

func (t *Template) TableName() string {
	const tableName = "templates"
	prefix := config.GetConfig().Database.TablePrefix
	if prefix == "" {
		return tableName
	} else {
		return fmt.Sprintf("%s%s", prefix, tableName)
	}
}
