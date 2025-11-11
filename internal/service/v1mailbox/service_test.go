package v1mailbox

import (
	"testing"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/model"
	"git.elitepro.ltd/micro-services/mailbox/internal/utils/converter"
	v1 "git.elitepro.ltd/micro-services/mailbox-proto/gen/mailbox/v1"
	"github.com/google/uuid"
)

// TestMailboxToProto 測試 mailbox 模型轉換為 proto
func TestMailboxToProto(t *testing.T) {
	mailboxID := uuid.New()
	creatorID := uuid.New()
	now := time.Now()

	mailbox := &model.Mailbox{
		ID:              mailboxID,
		Title:           "測試標題",
		Content:         "測試內容",
		Type:            model.MailboxTypeSystem,
		Status:          model.MailboxStatusDraft,
		RecipientType:   model.RecipientTypeSingle,
		RecipientConfig: converter.ToNullString(converter.StringPtr(`{"user_ids": ["123"]}`)),
		AttachmentURL:   converter.ToNullString(converter.StringPtr("https://example.com")),
		ScheduledAt:     converter.ToNullTimeFromString(converter.StringPtr(now.Format(time.RFC3339))),
		CreatorID:       creatorID,
		Notes:           converter.ToNullString(converter.StringPtr("測試備註")),
		TotalRecipients: 100,
		ReadCount:       50,
		ClickCount:      25,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	proto := mailboxToProto(mailbox)

	// 驗證轉換結果
	if proto.Id != mailboxID.String() {
		t.Errorf("mailboxToProto() ID不匹配, got = %v, want %v", proto.Id, mailboxID.String())
	}
	if proto.Title != mailbox.Title {
		t.Errorf("mailboxToProto() Title不匹配, got = %v, want %v", proto.Title, mailbox.Title)
	}
	if proto.Content != mailbox.Content {
		t.Errorf("mailboxToProto() Content不匹配, got = %v, want %v", proto.Content, mailbox.Content)
	}
	if proto.Type != v1.MailboxType(mailbox.Type) {
		t.Errorf("mailboxToProto() Type不匹配, got = %v, want %v", proto.Type, mailbox.Type)
	}
	if proto.Status != v1.MailboxStatus(mailbox.Status) {
		t.Errorf("mailboxToProto() Status不匹配, got = %v, want %v", proto.Status, mailbox.Status)
	}
	if proto.RecipientType != v1.RecipientType(mailbox.RecipientType) {
		t.Errorf("mailboxToProto() RecipientType不匹配, got = %v, want %v", proto.RecipientType, mailbox.RecipientType)
	}
	if proto.RecipientConfig != mailbox.RecipientConfig.String {
		t.Errorf("mailboxToProto() RecipientConfig不匹配, got = %v, want %v", proto.RecipientConfig, mailbox.RecipientConfig.String)
	}
	if proto.AttachmentUrl == nil || *proto.AttachmentUrl != "https://example.com" {
		t.Errorf("mailboxToProto() AttachmentUrl不匹配, got = %v, want = %v", proto.AttachmentUrl, "https://example.com")
	}
	if proto.CreatorId != creatorID.String() {
		t.Errorf("mailboxToProto() CreatorId不匹配, got = %v, want %v", proto.CreatorId, creatorID.String())
	}
	if proto.Notes == nil || *proto.Notes != "測試備註" {
		t.Errorf("mailboxToProto() Notes不匹配, got = %v, want = %v", proto.Notes, "測試備註")
	}
	if proto.TotalRecipients != mailbox.TotalRecipients {
		t.Errorf("mailboxToProto() TotalRecipients不匹配, got = %v, want %v", proto.TotalRecipients, mailbox.TotalRecipients)
	}
	if proto.ReadCount != mailbox.ReadCount {
		t.Errorf("mailboxToProto() ReadCount不匹配, got = %v, want %v", proto.ReadCount, mailbox.ReadCount)
	}
	if proto.ClickCount != mailbox.ClickCount {
		t.Errorf("mailboxToProto() ClickCount不匹配, got = %v, want %v", proto.ClickCount, mailbox.ClickCount)
	}
}

// TestConditionToProto 測試 condition 模型轉換為 proto
func TestConditionToProto(t *testing.T) {
	conditionID := uuid.New()
	mailboxID := uuid.New()

	condition := &model.MailboxCondition{
		ID:                conditionID,
		MailboxID:         mailboxID,
		ConditionType:     model.ConditionTypeAccount,
		ConditionOperator: model.ConditionOperatorEqual,
		ConditionValue:    "test_value",
		Logic:             model.ConditionLogicAnd,
		Priority:          1,
		Description:       converter.ToNullString(converter.StringPtr("測試條件")),
	}

	proto := conditionToProto(condition)

	// 驗證轉換結果
	if proto.Id != conditionID.String() {
		t.Errorf("conditionToProto() ID不匹配, got = %v, want %v", proto.Id, conditionID.String())
	}
	if proto.MailboxId != mailboxID.String() {
		t.Errorf("conditionToProto() MailboxId不匹配, got = %v, want %v", proto.MailboxId, mailboxID.String())
	}
	if proto.ConditionType != v1.ConditionType(condition.ConditionType) {
		t.Errorf("conditionToProto() ConditionType不匹配, got = %v, want %v", proto.ConditionType, condition.ConditionType)
	}
	if proto.ConditionOperator != v1.ConditionOperator(condition.ConditionOperator) {
		t.Errorf("conditionToProto() ConditionOperator不匹配, got = %v, want %v", proto.ConditionOperator, condition.ConditionOperator)
	}
	if proto.ConditionValue != condition.ConditionValue {
		t.Errorf("conditionToProto() ConditionValue不匹配, got = %v, want %v", proto.ConditionValue, condition.ConditionValue)
	}
	if proto.Logic != v1.ConditionLogic(condition.Logic) {
		t.Errorf("conditionToProto() Logic不匹配, got = %v, want %v", proto.Logic, condition.Logic)
	}
	if proto.Priority != int32(condition.Priority) {
		t.Errorf("conditionToProto() Priority不匹配, got = %v, want %v", proto.Priority, condition.Priority)
	}
	if proto.Description == nil || *proto.Description != "測試條件" {
		t.Errorf("conditionToProto() Description不匹配, got = %v, want = %v", proto.Description, "測試條件")
	}
}

// TestStatsToProto 測試 stats 模型轉換為 proto
func TestStatsToProto(t *testing.T) {
	statsID := uuid.New()
	mailboxID := uuid.New()
	now := time.Now()

	stats := &model.MailboxStats{
		ID:              statsID,
		MailboxID:       mailboxID,
		TotalRecipients: 1000,
		SentCount:       950,
		FailedCount:     50,
		ReadCount:       600,
		ReadRate:        63.16,
		ClickCount:      200,
		ClickRate:       21.05,
		DeleteCount:     100,
		DeleteRate:      10.53,
		FirstReadAt:     &now,
		LastReadAt:      &now,
		FirstClickAt:    &now,
		LastClickAt:     &now,
		SendStartAt:     &now,
		SendCompleteAt:  &now,
		SendDuration:    300,
	}

	proto := statsToProto(stats)

	// 驗證轉換結果
	if proto.Id != statsID.String() {
		t.Errorf("statsToProto() ID不匹配, got = %v, want %v", proto.Id, statsID.String())
	}
	if proto.MailboxId != mailboxID.String() {
		t.Errorf("statsToProto() MailboxId不匹配, got = %v, want %v", proto.MailboxId, mailboxID.String())
	}
	if proto.TotalRecipients != stats.TotalRecipients {
		t.Errorf("statsToProto() TotalRecipients不匹配, got = %v, want %v", proto.TotalRecipients, stats.TotalRecipients)
	}
	if proto.SentCount != stats.SentCount {
		t.Errorf("statsToProto() SentCount不匹配, got = %v, want %v", proto.SentCount, stats.SentCount)
	}
	if proto.FailedCount != stats.FailedCount {
		t.Errorf("statsToProto() FailedCount不匹配, got = %v, want %v", proto.FailedCount, stats.FailedCount)
	}
	if proto.ReadCount != stats.ReadCount {
		t.Errorf("statsToProto() ReadCount不匹配, got = %v, want %v", proto.ReadCount, stats.ReadCount)
	}
	if proto.ReadRate != stats.ReadRate {
		t.Errorf("statsToProto() ReadRate不匹配, got = %v, want %v", proto.ReadRate, stats.ReadRate)
	}
	if proto.ClickCount != stats.ClickCount {
		t.Errorf("statsToProto() ClickCount不匹配, got = %v, want %v", proto.ClickCount, stats.ClickCount)
	}
	if proto.ClickRate != stats.ClickRate {
		t.Errorf("statsToProto() ClickRate不匹配, got = %v, want %v", proto.ClickRate, stats.ClickRate)
	}
	if proto.DeleteCount != stats.DeleteCount {
		t.Errorf("statsToProto() DeleteCount不匹配, got = %v, want %v", proto.DeleteCount, stats.DeleteCount)
	}
	if proto.DeleteRate != stats.DeleteRate {
		t.Errorf("statsToProto() DeleteRate不匹配, got = %v, want %v", proto.DeleteRate, stats.DeleteRate)
	}
	if proto.SendDuration != stats.SendDuration {
		t.Errorf("statsToProto() SendDuration不匹配, got = %v, want %v", proto.SendDuration, stats.SendDuration)
	}

	// 檢查時間欄位是否正確轉換
	if proto.FirstReadAt == nil {
		t.Error("statsToProto() FirstReadAt 應該不為空")
	}
	if proto.LastReadAt == nil {
		t.Error("statsToProto() LastReadAt 應該不為空")
	}
	if proto.FirstClickAt == nil {
		t.Error("statsToProto() FirstClickAt 應該不為空")
	}
	if proto.LastClickAt == nil {
		t.Error("statsToProto() LastClickAt 應該不為空")
	}
	if proto.SendStartAt == nil {
		t.Error("statsToProto() SendStartAt 應該不為空")
	}
	if proto.SendCompleteAt == nil {
		t.Error("statsToProto() SendCompleteAt 應該不為空")
	}
}

// TestRecipientToUserMessage 測試 recipient 轉換為 UserMessage
func TestRecipientToUserMessage(t *testing.T) {
	recipientID := uuid.New()
	mailboxID := uuid.New()
	userID := uuid.New()
	now := time.Now()

	recipient := &model.MailboxRecipient{
		ID:        recipientID,
		MailboxID: mailboxID,
		UserID:    userID,
		Status:    model.RecipientStatusUnread,
		SentAt:    &now,
		ReadAt:    &now,
	}

	mailbox := &model.Mailbox{
		ID:            mailboxID,
		Title:         "測試郵件標題",
		Content:       "測試郵件內容",
		Type:          model.MailboxTypeActivity,
		AttachmentURL: converter.ToNullString(converter.StringPtr("https://example.com/attachment")),
	}

	proto := recipientToUserMessage(recipient, mailbox)

	// 驗證轉換結果
	if proto.Id != recipientID.String() {
		t.Errorf("recipientToUserMessage() ID不匹配, got = %v, want %v", proto.Id, recipientID.String())
	}
	if proto.MailboxId != mailboxID.String() {
		t.Errorf("recipientToUserMessage() MailboxId不匹配, got = %v, want %v", proto.MailboxId, mailboxID.String())
	}
	if proto.Title != mailbox.Title {
		t.Errorf("recipientToUserMessage() Title不匹配, got = %v, want %v", proto.Title, mailbox.Title)
	}
	if proto.Content != mailbox.Content {
		t.Errorf("recipientToUserMessage() Content不匹配, got = %v, want %v", proto.Content, mailbox.Content)
	}
	if proto.Type != v1.MailboxType(mailbox.Type) {
		t.Errorf("recipientToUserMessage() Type不匹配, got = %v, want %v", proto.Type, mailbox.Type)
	}
	if proto.Status != v1.RecipientStatus(recipient.Status) {
		t.Errorf("recipientToUserMessage() Status不匹配, got = %v, want %v", proto.Status, recipient.Status)
	}
	if proto.AttachmentUrl == nil || *proto.AttachmentUrl != "https://example.com/attachment" {
		t.Errorf("recipientToUserMessage() AttachmentUrl不匹配, got = %v, want = %v", proto.AttachmentUrl, "https://example.com/attachment")
	}
	if proto.SentAt == "" {
		t.Error("recipientToUserMessage() SentAt 不應該為空")
	}
	if proto.ReadAt == nil {
		t.Error("recipientToUserMessage() ReadAt 應該不為空")
	}
}

// TestMailboxTypeEnumRange 測試 MailboxType 枚舉範圍
func TestMailboxTypeEnumRange(t *testing.T) {
	validTypes := []model.MailboxType{
		model.MailboxTypeUnspecified,
		model.MailboxTypeSystem,
		model.MailboxTypeActivity,
		model.MailboxTypeSecurity,
		model.MailboxTypeGeneral,
	}

	for _, mailboxType := range validTypes {
		if mailboxType < 0 || mailboxType > 4 {
			t.Errorf("MailboxType 枚舉值超出範圍: %v", mailboxType)
		}
	}
}

// TestMailboxStatusEnumRange 測試 MailboxStatus 枚舉範圍
func TestMailboxStatusEnumRange(t *testing.T) {
	validStatuses := []model.MailboxStatus{
		model.MailboxStatusUnspecified,
		model.MailboxStatusDraft,
		model.MailboxStatusSending,
		model.MailboxStatusSent,
		model.MailboxStatusDisabled,
	}

	for _, status := range validStatuses {
		if status < 0 || status > 4 {
			t.Errorf("MailboxStatus 枚舉值超出範圍: %v", status)
		}
	}
}

// TestRecipientTypeEnumRange 測試 RecipientType 枚舉範圍
func TestRecipientTypeEnumRange(t *testing.T) {
	validTypes := []model.RecipientType{
		model.RecipientTypeUnspecified,
		model.RecipientTypeSingle,
		model.RecipientTypeGroup,
		model.RecipientTypeTag,
		model.RecipientTypeLevel,
		model.RecipientTypeCondition,
	}

	for _, recipientType := range validTypes {
		if recipientType < 0 || recipientType > 5 {
			t.Errorf("RecipientType 枚舉值超出範圍: %v", recipientType)
		}
	}
}