package model

import (
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RecipientStatus 收件狀態
type RecipientStatus int16

const (
	RecipientStatusUnspecified RecipientStatus = 0 // 未指定
	RecipientStatusUnread      RecipientStatus = 1 // 未讀
	RecipientStatusRead        RecipientStatus = 2 // 已讀
	RecipientStatusDeleted     RecipientStatus = 3 // 已刪除
)

// MailboxRecipient 收件記錄表
type MailboxRecipient struct {
	ID uuid.UUID `gorm:"column:id;type:uuid;primarykey"`

	// 關聯資訊
	MailboxID uuid.UUID `gorm:"column:mailbox_id;type:uuid;not null;index:idx_mailbox_recipients_mailbox"` // 站內信ID
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;not null;index:idx_mailbox_recipients_user"`       // 收件會員ID

	// 狀態資訊
	Status RecipientStatus `gorm:"column:status;not null;default:1;index:idx_mailbox_recipients_status"` // 收件狀態

	// 操作時間
	SentAt        *time.Time `gorm:"column:sent_at;index:idx_mailbox_recipients_sent"` // 實際發送時間
	ReadAt        *time.Time `gorm:"column:read_at"`                                   // 讀取時間
	ClickedAt     *time.Time `gorm:"column:clicked_at"`                                // 點擊時間
	UserDeletedAt *time.Time `gorm:"column:deleted_at_user"`                           // 會員刪除時間 (不是gorm軟刪除)

	// 系統欄位
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"` // 系統軟刪除
}

// BeforeCreate UUID v7初始化
func (mr *MailboxRecipient) BeforeCreate(_ *gorm.DB) error {
	if mr.ID == uuid.Nil {
		mr.ID = uuid.Must(uuid.NewV7())
	}
	return nil
}

// TableName 表名
func (mr *MailboxRecipient) TableName() string {
	const tableName = "mailbox_recipients"
	prefix := config.GetConfig().Database.TablePrefix
	if prefix == "" {
		return tableName
	}
	return fmt.Sprintf("%s%s", prefix, tableName)
}
