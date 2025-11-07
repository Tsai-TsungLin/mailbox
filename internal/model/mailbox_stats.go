package model

import (
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MailboxStats 站內信統計表
type MailboxStats struct {
	ID uuid.UUID `gorm:"column:id;type:uuid;primarykey"`

	// 關聯資訊
	MailboxID uuid.UUID `gorm:"column:mailbox_id;type:uuid;not null;uniqueIndex:idx_mailbox_stats_mailbox"` // 站內信ID

	// 發送統計
	TotalRecipients int32 `gorm:"column:total_recipients;not null;default:0"` // 總發送人數
	SentCount       int32 `gorm:"column:sent_count;not null;default:0"`       // 成功發送數
	FailedCount     int32 `gorm:"column:failed_count;not null;default:0"`     // 發送失敗數

	// 閱讀統計
	ReadCount   int32      `gorm:"column:read_count;not null;default:0"` // 已讀人數
	ReadRate    float64    `gorm:"column:read_rate;not null;default:0"`  // 已讀率 (%)
	FirstReadAt *time.Time `gorm:"column:first_read_at"`                 // 首次閱讀時間
	LastReadAt  *time.Time `gorm:"column:last_read_at"`                  // 最後閱讀時間

	// 點擊統計
	ClickCount   int32      `gorm:"column:click_count;not null;default:0"` // 點擊人數
	ClickRate    float64    `gorm:"column:click_rate;not null;default:0"`  // 點擊率 (%)
	FirstClickAt *time.Time `gorm:"column:first_click_at"`                 // 首次點擊時間
	LastClickAt  *time.Time `gorm:"column:last_click_at"`                  // 最後點擊時間

	// 刪除統計
	DeleteCount int32   `gorm:"column:delete_count;not null;default:0"` // 刪除人數
	DeleteRate  float64 `gorm:"column:delete_rate;not null;default:0"`  // 刪除率 (%)

	// 發送時間統計
	SendStartAt    *time.Time `gorm:"column:send_start_at"`           // 發送開始時間
	SendCompleteAt *time.Time `gorm:"column:send_complete_at"`        // 發送完成時間
	SendDuration   int32      `gorm:"column:send_duration;default:0"` // 發送耗時 (秒)

	// 系統欄位
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;index:idx_mailbox_stats_updated"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// BeforeCreate UUID v7初始化
func (ms *MailboxStats) BeforeCreate(_ *gorm.DB) error {
	if ms.ID == uuid.Nil {
		ms.ID = uuid.Must(uuid.NewV7())
	}
	return nil
}

// TableName 表名
func (ms *MailboxStats) TableName() string {
	const tableName = "mailbox_stats"
	prefix := config.GetConfig().Database.TablePrefix
	if prefix == "" {
		return tableName
	}
	return fmt.Sprintf("%s%s", prefix, tableName)
}

// UpdateRates 更新統計比率
func (ms *MailboxStats) UpdateRates() {
	if ms.SentCount > 0 {
		ms.ReadRate = float64(ms.ReadCount) / float64(ms.SentCount) * 100
		ms.ClickRate = float64(ms.ClickCount) / float64(ms.SentCount) * 100
		ms.DeleteRate = float64(ms.DeleteCount) / float64(ms.SentCount) * 100
	} else {
		ms.ReadRate = 0
		ms.ClickRate = 0
		ms.DeleteRate = 0
	}
}
