package model

import (
	"database/sql"
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MailboxType 訊息類型
type MailboxType int16

const (
	MailboxTypeUnspecified MailboxType = 0 // 未指定
	MailboxTypeSystem      MailboxType = 1 // 系統公告
	MailboxTypeActivity    MailboxType = 2 // 活動通知
	MailboxTypeSecurity    MailboxType = 3 // 安全通知
	MailboxTypeGeneral     MailboxType = 4 // 一般訊息
)

// MailboxStatus 訊息狀態
type MailboxStatus int16

const (
	MailboxStatusUnspecified MailboxStatus = 0 // 未指定
	MailboxStatusDraft       MailboxStatus = 1 // 草稿
	MailboxStatusSending     MailboxStatus = 2 // 發送中
	MailboxStatusSent        MailboxStatus = 3 // 已發送
	MailboxStatusDisabled    MailboxStatus = 4 // 停用
)

// RecipientType 收件對象類型
type RecipientType int16

const (
	RecipientTypeUnspecified RecipientType = 0 // 未指定
	RecipientTypeSingle      RecipientType = 1 // 單一會員
	RecipientTypeGroup       RecipientType = 2 // 群組
	RecipientTypeTag         RecipientType = 3 // 標籤
	RecipientTypeLevel       RecipientType = 4 // 等級
	RecipientTypeCondition   RecipientType = 5 // 條件篩選
)

// Mailbox 站內信主表
type Mailbox struct {
	ID uuid.UUID `gorm:"column:id;type:uuid;primarykey"`

	// 基本訊息內容
	Title   string        `gorm:"column:title;size:200;not null;index:idx_mailboxes_title"` // 訊息標題
	Content string        `gorm:"column:content;type:text;not null"`                        // 訊息內容 (支援富文字)
	Type    MailboxType   `gorm:"column:type;not null;index:idx_mailboxes_type"`            // 訊息類型
	Status  MailboxStatus `gorm:"column:status;not null;index:idx_mailboxes_status"`        // 訊息狀態

	// 收件設定
	RecipientType   RecipientType  `gorm:"column:recipient_type;not null"`     // 收件對象類型
	RecipientConfig sql.NullString `gorm:"column:recipient_config;type:jsonb"` // 收件對象配置(JSON)

	// 附加功能
	AttachmentURL sql.NullString `gorm:"column:attachment_url;size:500"`                    // 附加連結
	ScheduledAt   sql.NullTime   `gorm:"column:scheduled_at;index:idx_mailboxes_scheduled"` // 預約發送時間

	// 管理資訊
	CreatorID uuid.UUID      `gorm:"column:creator_id;type:uuid;not null;index:idx_mailboxes_creator"` // 建立人員ID
	Notes     sql.NullString `gorm:"column:notes;type:text"`                                           // 備註 (內部使用)

	// 統計資訊 (冗餘欄位，提升查詢效能)
	TotalRecipients int32 `gorm:"column:total_recipients;default:0"` // 總發送人數
	ReadCount       int32 `gorm:"column:read_count;default:0"`       // 已讀人數
	ClickCount      int32 `gorm:"column:click_count;default:0"`      // 點擊人數

	// 系統欄位
	CreatedAt time.Time      `gorm:"column:created_at;index:idx_mailboxes_created"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (m *Mailbox) BeforeCreate(_ *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.Must(uuid.NewV7())
	}
	return nil
}

func (m *Mailbox) TableName() string {
	const tableName = "mailboxes"
	prefix := config.GetConfig().Database.TablePrefix
	if prefix == "" {
		return tableName
	} else {
		return fmt.Sprintf("%s%s", prefix, tableName)
	}
}
