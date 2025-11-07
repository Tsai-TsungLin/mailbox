package model

import (
	"database/sql"
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LogAction 操作類型
type LogAction int16

const (
	LogActionUnspecified LogAction = 0 // 未指定
	LogActionCreate      LogAction = 1 // 建立
	LogActionUpdate      LogAction = 2 // 修改
	LogActionDelete      LogAction = 3 // 刪除
	LogActionSend        LogAction = 4 // 發送
	LogActionStop        LogAction = 5 // 停止發送
	LogActionClone       LogAction = 6 // 複製
	LogActionPreview     LogAction = 7 // 預覽
	LogActionExport      LogAction = 8 // 匯出
)

// MailboxLog 操作日誌表
type MailboxLog struct {
	ID uuid.UUID `gorm:"column:id;type:uuid;primarykey"`

	// 關聯資訊
	MailboxID  *uuid.UUID `gorm:"column:mailbox_id;type:uuid;index:idx_mailbox_logs_mailbox"`            // 站內信ID (可空，如匯出操作)
	OperatorID uuid.UUID  `gorm:"column:operator_id;type:uuid;not null;index:idx_mailbox_logs_operator"` // 操作人員ID

	// 操作資訊
	Action      LogAction      `gorm:"column:action;not null;index:idx_mailbox_logs_action"` // 操作類型
	Description string         `gorm:"column:description;size:500;not null"`                 // 操作描述
	Content     sql.NullString `gorm:"column:content;type:jsonb"`                            // 操作內容詳情 (JSON)
	IPAddress   string         `gorm:"column:ip_address;size:45;not null"`                   // 操作IP
	UserAgent   sql.NullString `gorm:"column:user_agent;size:500"`                           // 瀏覽器資訊

	// 操作結果
	Success      bool           `gorm:"column:success;not null;default:true;index:idx_mailbox_logs_result"` // 是否成功
	ErrorMessage sql.NullString `gorm:"column:error_message;size:1000"`                                     // 錯誤訊息

	// 系統欄位
	CreatedAt time.Time      `gorm:"column:created_at;index:idx_mailbox_logs_created"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// BeforeCreate UUID v7初始化
func (ml *MailboxLog) BeforeCreate(_ *gorm.DB) error {
	if ml.ID == uuid.Nil {
		ml.ID = uuid.Must(uuid.NewV7())
	}
	return nil
}

// TableName 表名
func (ml *MailboxLog) TableName() string {
	const tableName = "mailbox_logs"
	prefix := config.GetConfig().Database.TablePrefix
	if prefix == "" {
		return tableName
	}
	return fmt.Sprintf("%s%s", prefix, tableName)
}
