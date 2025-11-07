package model

import (
	"database/sql"
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ConditionType 條件類型
type ConditionType int16

const (
	ConditionTypeUnspecified ConditionType = 0  // 未指定
	ConditionTypeAccount     ConditionType = 1  // 基本屬性條件 - 會員帳號
	ConditionTypeName        ConditionType = 2  // 基本屬性條件 - 姓名/暱稱
	ConditionTypeStatus      ConditionType = 3  // 基本屬性條件 - 會員狀態
	ConditionTypeTag         ConditionType = 4  // 基本屬性條件 - 會員標籤
	ConditionTypeVIPLevel    ConditionType = 5  // 基本屬性條件 - VIP等級
	ConditionTypeAgent       ConditionType = 6  // 基本屬性條件 - 所屬代理
	ConditionTypeRegDate     ConditionType = 7  // 基本屬性條件 - 註冊日期
	ConditionTypeLastLogin   ConditionType = 8  // 基本屬性條件 - 最後登入時間
	ConditionTypeDevice      ConditionType = 9  // 基本屬性條件 - 登入裝置類型
	ConditionTypeCountry     ConditionType = 10 // 基本屬性條件 - 國家/地區

	ConditionTypeBalance       ConditionType = 21 // 帳務條件 - 主錢包餘額
	ConditionTypeDepositTotal  ConditionType = 22 // 帳務條件 - 累積儲值金額
	ConditionTypeWithdrawTotal ConditionType = 23 // 帳務條件 - 累積提領金額
	ConditionTypeDepositCount  ConditionType = 24 // 帳務條件 - 儲值次數
	ConditionTypeWithdrawCount ConditionType = 25 // 帳務條件 - 提領次數
	ConditionTypeLastDeposit   ConditionType = 26 // 帳務條件 - 最近儲值日期
	ConditionTypeLastWithdraw  ConditionType = 27 // 帳務條件 - 最近提領日期

	ConditionTypeActivityJoin  ConditionType = 41 // 活動與行為條件 - 是否參與活動
	ConditionTypeActivityName  ConditionType = 42 // 活動與行為條件 - 活動名稱
	ConditionTypeActivityTime  ConditionType = 43 // 活動與行為條件 - 活動參與時間
	ConditionTypePromoReceived ConditionType = 44 // 活動與行為條件 - 是否領取優惠
	ConditionTypePromoName     ConditionType = 45 // 活動與行為條件 - 優惠名稱
	ConditionTypeLastPromo     ConditionType = 46 // 活動與行為條件 - 上次領取日期
	ConditionTypeLoginCount    ConditionType = 47 // 活動與行為條件 - 登入次數
	ConditionTypeLoginInterval ConditionType = 48 // 活動與行為條件 - 平均登入間隔
	ConditionTypeGameLogin     ConditionType = 49 // 活動與行為條件 - 遊戲登入次數
	ConditionTypeGamePlatform  ConditionType = 50 // 活動與行為條件 - 遊戲平台

	ConditionTypeRiskLevel     ConditionType = 61 // 風險與管控條件 - 風險等級
	ConditionTypeBlacklist     ConditionType = 62 // 風險與管控條件 - 黑名單標記
	ConditionTypeAbnormalTrade ConditionType = 63 // 風險與管控條件 - 異常交易標記
	ConditionTypeMultiAccount  ConditionType = 64 // 風險與管控條件 - 多帳號綁定
	ConditionTypeRecentWarning ConditionType = 65 // 風險與管控條件 - 近期警示次數

	ConditionTypeMarketingConsent ConditionType = 81 // 通知偏好條件 - 是否接收行銷信件
	ConditionTypeLastMessage      ConditionType = 82 // 通知偏好條件 - 上次收到站內信時間
	ConditionTypeReplyRate        ConditionType = 83 // 通知偏好條件 - 回覆率
	ConditionTypePushEnabled      ConditionType = 84 // 通知偏好條件 - 是否開啟推播通知
)

// ConditionOperator 條件運算子
type ConditionOperator int16

const (
	ConditionOperatorUnspecified ConditionOperator = 0  // 未指定
	ConditionOperatorEqual       ConditionOperator = 1  // 等於 =
	ConditionOperatorNotEqual    ConditionOperator = 2  // 不等於 !=
	ConditionOperatorGreater     ConditionOperator = 3  // 大於 >
	ConditionOperatorGreaterEq   ConditionOperator = 4  // 大於等於 >=
	ConditionOperatorLess        ConditionOperator = 5  // 小於 <
	ConditionOperatorLessEq      ConditionOperator = 6  // 小於等於 <=
	ConditionOperatorLike        ConditionOperator = 7  // 模糊搜尋 LIKE
	ConditionOperatorIn          ConditionOperator = 8  // 包含 IN
	ConditionOperatorNotIn       ConditionOperator = 9  // 不包含 NOT IN
	ConditionOperatorBetween     ConditionOperator = 10 // 區間 BETWEEN
	ConditionOperatorIsNull      ConditionOperator = 11 // 為空 IS NULL
	ConditionOperatorIsNotNull   ConditionOperator = 12 // 不為空 IS NOT NULL
)

// ConditionLogic 條件邏輯
type ConditionLogic int16

const (
	ConditionLogicUnspecified ConditionLogic = 0 // 未指定
	ConditionLogicAnd         ConditionLogic = 1 // AND
	ConditionLogicOr          ConditionLogic = 2 // OR
)

// MailboxCondition 條件設定表
type MailboxCondition struct {
	ID uuid.UUID `gorm:"column:id;type:uuid;primarykey"`

	// 關聯資訊
	MailboxID uuid.UUID `gorm:"column:mailbox_id;type:uuid;not null;index:idx_mailbox_conditions_mailbox"` // 站內信ID

	// 條件設定
	ConditionType     ConditionType     `gorm:"column:condition_type;not null"`                                       // 條件類型
	ConditionOperator ConditionOperator `gorm:"column:condition_operator;not null"`                                   // 運算子
	ConditionValue    string            `gorm:"column:condition_value;size:1000;not null"`                            // 條件值 (JSON格式存儲複雜值)
	Logic             ConditionLogic    `gorm:"column:logic;not null;default:1"`                                      // 與下一個條件的邏輯關係
	Priority          int16             `gorm:"column:priority;not null;default:0;index:idx_mailbox_conditions_sort"` // 優先順序 (用於排序)

	// 描述資訊
	Description sql.NullString `gorm:"column:description;size:500"` // 條件描述 (便於管理員理解)

	// 系統欄位
	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// BeforeCreate UUID v7初始化
func (mc *MailboxCondition) BeforeCreate(_ *gorm.DB) error {
	if mc.ID == uuid.Nil {
		mc.ID = uuid.Must(uuid.NewV7())
	}
	return nil
}

// TableName 表名
func (mc *MailboxCondition) TableName() string {
	const tableName = "mailbox_conditions"
	prefix := config.GetConfig().Database.TablePrefix
	if prefix == "" {
		return tableName
	}
	return fmt.Sprintf("%s%s", prefix, tableName)
}
