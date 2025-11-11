package v1mailbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/mailbox/internal/model"
	"git.elitepro.ltd/micro-services/mailbox/internal/utils/converter"
	"git.elitepro.ltd/micro-services/mailbox/internal/utils/logger"

	"connectrpc.com/connect"
	v1 "git.elitepro.ltd/micro-services/mailbox-proto/gen/mailbox/v1"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service 站內信服務實作
type Service struct {
	db *gorm.DB
}

// New 建立新的服務實例
func New(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

// ListMailboxes 查詢站內信列表
func (s Service) ListMailboxes(ctx context.Context, req *connect.Request[v1.ListMailboxesRequest]) (*connect.Response[v1.ListMailboxesResponse], error) {
	msg := req.Msg
	logger.Infof("ListMailboxes called with page: %d, page_size: %d", msg.GetPage(), msg.GetPageSize())

	// 建立查詢
	query := s.db.WithContext(ctx).Model(&model.Mailbox{})

	// 動態篩選條件
	if msg.Title != nil {
		query = query.Where("title ILIKE ?", "%"+*msg.Title+"%")
	}
	if msg.CreatorId != nil {
		creatorID, err := uuid.Parse(*msg.CreatorId)
		if err != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid creator ID format"))
		}
		query = query.Where("creator_id = ?", creatorID)
	}
	if msg.Type != nil {
		query = query.Where("type = ?", *msg.Type)
	}
	if msg.Status != nil {
		query = query.Where("status = ?", *msg.Status)
	}
	if msg.RecipientType != nil {
		query = query.Where("recipient_type = ?", *msg.RecipientType)
	}
	if msg.CreatedStart != nil {
		if startTime, err := time.Parse(time.RFC3339, *msg.CreatedStart); err == nil {
			query = query.Where("created_at >= ?", startTime)
		}
	}
	if msg.CreatedEnd != nil {
		if endTime, err := time.Parse(time.RFC3339, *msg.CreatedEnd); err == nil {
			query = query.Where("created_at <= ?", endTime)
		}
	}
	if msg.ScheduledStart != nil {
		if startTime, err := time.Parse(time.RFC3339, *msg.ScheduledStart); err == nil {
			query = query.Where("scheduled_at >= ?", startTime)
		}
	}
	if msg.ScheduledEnd != nil {
		if endTime, err := time.Parse(time.RFC3339, *msg.ScheduledEnd); err == nil {
			query = query.Where("scheduled_at <= ?", endTime)
		}
	}

	// 計算總數
	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Errorf("Failed to count mailboxes: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 分頁查詢
	var mailboxes []model.Mailbox
	offset := (msg.GetPage() - 1) * msg.GetPageSize()
	if err := query.
		Offset(int(offset)).
		Limit(int(msg.GetPageSize())).
		Order("created_at DESC").
		Find(&mailboxes).Error; err != nil {
		logger.Errorf("Failed to list mailboxes: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 轉換為 proto 格式
	protoMailboxes := make([]*v1.Mailbox, len(mailboxes))
	for i, mailbox := range mailboxes {
		protoMailboxes[i] = mailboxToProto(&mailbox)
	}

	response := &v1.ListMailboxesResponse{
		Mailboxes: protoMailboxes,
		Total:     int32(total),
		Page:      msg.GetPage(),
		PageSize:  msg.GetPageSize(),
	}

	return connect.NewResponse(response), nil
}

// CreateMailbox 建立新站內信
func (s Service) CreateMailbox(ctx context.Context, req *connect.Request[v1.CreateMailboxRequest]) (*connect.Response[v1.CreateMailboxResponse], error) {
	msg := req.Msg
	logger.Infof("CreateMailbox called with title: %s", msg.GetTitle())

	// 解析 creator_id (從 JWT token 或 header 中取得，這裡暫時使用固定值)
	creatorID := uuid.New() // 實際使用時應從認證系統取得

	// 建立 Mailbox 模型
	mailbox := &model.Mailbox{
		Title:           msg.GetTitle(),
		Content:         msg.GetContent(),
		Type:            model.MailboxType(msg.GetType()),
		Status:          model.MailboxStatusDraft,
		RecipientType:   model.RecipientType(msg.GetRecipientType()),
		RecipientConfig: converter.ToNullString(&msg.RecipientConfig),
		AttachmentURL:   converter.ToNullString(msg.AttachmentUrl),
		ScheduledAt:     converter.ToNullTimeFromString(msg.ScheduledAt),
		CreatorID:       creatorID,
		Notes:           converter.ToNullString(msg.Notes),
	}

	// 開始事務
	tx := s.db.WithContext(ctx).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 創建站內信
	if err := tx.Create(mailbox).Error; err != nil {
		tx.Rollback()
		logger.Errorf("Failed to create mailbox: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 如果有條件設定，建立條件記錄
	for _, condition := range msg.GetConditions() {
		mailboxCondition := &model.MailboxCondition{
			MailboxID:         mailbox.ID,
			ConditionType:     model.ConditionType(condition.GetConditionType()),
			ConditionOperator: model.ConditionOperator(condition.GetConditionOperator()),
			ConditionValue:    condition.GetConditionValue(),
			Logic:             model.ConditionLogic(condition.GetLogic()),
			Priority:          int16(condition.GetPriority()),
			Description:       converter.ToNullString(condition.Description),
		}

		if err := tx.Create(mailboxCondition).Error; err != nil {
			tx.Rollback()
			logger.Errorf("Failed to create mailbox condition: %v", err)
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}

	// 建立統計記錄
	stats := &model.MailboxStats{
		MailboxID: mailbox.ID,
	}
	if err := tx.Create(stats).Error; err != nil {
		tx.Rollback()
		logger.Errorf("Failed to create mailbox stats: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 提交事務
	if err := tx.Commit().Error; err != nil {
		logger.Errorf("Failed to commit transaction: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	logger.Infof("Mailbox created successfully with ID: %s", mailbox.ID.String())

	response := &v1.CreateMailboxResponse{
		Mailbox: mailboxToProto(mailbox),
		Message: "站內信建立成功",
	}

	return connect.NewResponse(response), nil
}

// GetMailbox 取得單一站內信詳情
func (s Service) GetMailbox(ctx context.Context, req *connect.Request[v1.GetMailboxRequest]) (*connect.Response[v1.GetMailboxResponse], error) {
	logger.Infof("GetMailbox called with id: %s", req.Msg.GetId())

	// 驗證 UUID 格式
	mailboxID, err := uuid.Parse(req.Msg.GetId())
	if err != nil {
		logger.Errorf("Invalid mailbox ID format: %v", err)
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid mailbox ID format"))
	}

	// 查詢站內信
	var mailbox model.Mailbox
	if err := s.db.WithContext(ctx).First(&mailbox, mailboxID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logger.Errorf("Mailbox not found: %s", mailboxID.String())
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("mailbox not found"))
		}
		logger.Errorf("Failed to get mailbox: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 查詢關聯的條件
	var conditions []model.MailboxCondition
	if err := s.db.WithContext(ctx).Where("mailbox_id = ?", mailboxID).Find(&conditions).Error; err != nil {
		logger.Errorf("Failed to get mailbox conditions: %v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 查詢統計資料
	var stats model.MailboxStats
	if err := s.db.WithContext(ctx).Where("mailbox_id = ?", mailboxID).First(&stats).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 如果統計記錄不存在，建立一個空的
			stats = model.MailboxStats{
				MailboxID: mailboxID,
			}
			if createErr := s.db.WithContext(ctx).Create(&stats).Error; createErr != nil {
				logger.Errorf("Failed to create mailbox stats: %v", createErr)
				return nil, connect.NewError(connect.CodeInternal, createErr)
			}
		} else {
			logger.Errorf("Failed to get mailbox stats: %v", err)
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}

	// 轉換為 proto 格式
	protoConditions := make([]*v1.MailboxCondition, len(conditions))
	for i, condition := range conditions {
		protoConditions[i] = conditionToProto(&condition)
	}

	response := &v1.GetMailboxResponse{
		Mailbox:    mailboxToProto(&mailbox),
		Conditions: protoConditions,
		Stats:      statsToProto(&stats),
	}

	return connect.NewResponse(response), nil
}

// UpdateMailbox 更新站內信
func (s Service) UpdateMailbox(ctx context.Context, req *connect.Request[v1.UpdateMailboxRequest]) (*connect.Response[v1.UpdateMailboxResponse], error) {
	msg := req.Msg
	logger.Infof("UpdateMailbox called with id: %s", msg.GetId())

	// 驗證 UUID 格式
	mailboxID, err := uuid.Parse(msg.GetId())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid mailbox ID format"))
	}

	// 檢查站內信是否存在
	var mailbox model.Mailbox
	if err := s.db.WithContext(ctx).First(&mailbox, mailboxID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, fmt.Errorf("mailbox not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	// 建立更新 map
	updates := make(map[string]interface{})
	if msg.Title != nil {
		updates["title"] = *msg.Title
	}
	if msg.Content != nil {
		updates["content"] = *msg.Content
	}
	if msg.Type != nil {
		updates["type"] = *msg.Type
	}
	if msg.RecipientType != nil {
		updates["recipient_type"] = *msg.RecipientType
	}
	if msg.RecipientConfig != nil {
		updates["recipient_config"] = converter.ToNullString(msg.RecipientConfig)
	}
	if msg.AttachmentUrl != nil {
		updates["attachment_url"] = converter.ToNullString(msg.AttachmentUrl)
	}
	if msg.ScheduledAt != nil {
		updates["scheduled_at"] = converter.ToNullTimeFromString(msg.ScheduledAt)
	}
	if msg.Notes != nil {
		updates["notes"] = converter.ToNullString(msg.Notes)
	}
	if msg.Status != nil {
		updates["status"] = *msg.Status
	}

	// 執行更新
	if len(updates) > 0 {
		if err := s.db.WithContext(ctx).Model(&mailbox).Updates(updates).Error; err != nil {
			logger.Errorf("Failed to update mailbox: %v", err)
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}

	// 處理條件更新
	if msg.Conditions != nil {
		// 刪除舊條件
		if err := s.db.WithContext(ctx).Where("mailbox_id = ?", mailboxID).Delete(&model.MailboxCondition{}).Error; err != nil {
			logger.Errorf("Failed to delete old conditions: %v", err)
			return nil, connect.NewError(connect.CodeInternal, err)
		}

		// 建立新條件
		for _, condition := range msg.GetConditions() {
			mailboxCondition := &model.MailboxCondition{
				MailboxID:         mailboxID,
				ConditionType:     model.ConditionType(condition.GetConditionType()),
				ConditionOperator: model.ConditionOperator(condition.GetConditionOperator()),
				ConditionValue:    condition.GetConditionValue(),
				Logic:             model.ConditionLogic(condition.GetLogic()),
				Priority:          int16(condition.GetPriority()),
				Description:       converter.ToNullString(condition.Description),
			}

			if err := s.db.WithContext(ctx).Create(mailboxCondition).Error; err != nil {
				logger.Errorf("Failed to create new condition: %v", err)
				return nil, connect.NewError(connect.CodeInternal, err)
			}
		}
	}

	// 重新查詢最新資料
	if err := s.db.WithContext(ctx).First(&mailbox, mailboxID).Error; err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	response := &v1.UpdateMailboxResponse{
		Mailbox: mailboxToProto(&mailbox),
		Message: "站內信更新成功",
	}

	return connect.NewResponse(response), nil
}

// DeleteMailbox 刪除站內信
func (s Service) DeleteMailbox(ctx context.Context, req *connect.Request[v1.DeleteMailboxRequest]) (*connect.Response[v1.DeleteMailboxResponse], error) {
	logger.Infof("DeleteMailbox called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的刪除邏輯
	response := &v1.DeleteMailboxResponse{
		Message: "站內信刪除成功",
	}

	return connect.NewResponse(response), nil
}

// BatchDelete 批次刪除站內信
func (s Service) BatchDelete(ctx context.Context, req *connect.Request[v1.BatchDeleteRequest]) (*connect.Response[v1.BatchDeleteResponse], error) {
	logger.Infof("BatchDelete called with %d ids", len(req.Msg.GetIds()))

	// TODO: 實作實際的批次刪除邏輯
	response := &v1.BatchDeleteResponse{
		DeletedCount: int32(len(req.Msg.GetIds())),
		FailedIds:    []string{},
		Message:      "批次刪除完成",
	}

	return connect.NewResponse(response), nil
}

// SendMailbox 發送站內信
func (s Service) SendMailbox(ctx context.Context, req *connect.Request[v1.SendMailboxRequest]) (*connect.Response[v1.SendMailboxResponse], error) {
	logger.Infof("SendMailbox called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的發送邏輯
	response := &v1.SendMailboxResponse{
		Message:        "站內信發送中",
		RecipientCount: 100, // 模擬預計發送數
		JobId:          "job-123-456",
	}

	return connect.NewResponse(response), nil
}

// StopSending 停止發送
func (s Service) StopSending(ctx context.Context, req *connect.Request[v1.StopSendingRequest]) (*connect.Response[v1.StopSendingResponse], error) {
	logger.Infof("StopSending called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的停止發送邏輯
	response := &v1.StopSendingResponse{
		Message:      "發送已停止",
		StoppedCount: 50, // 模擬已停止發送數量
	}

	return connect.NewResponse(response), nil
}

// PreviewRecipients 預覽收件人
func (s Service) PreviewRecipients(ctx context.Context, req *connect.Request[v1.PreviewRecipientsRequest]) (*connect.Response[v1.PreviewRecipientsResponse], error) {
	logger.Infof("PreviewRecipients called with recipient_type: %v", req.Msg.GetRecipientType())

	// TODO: 實作實際的條件篩選邏輯
	response := &v1.PreviewRecipientsResponse{
		UserIds:    []string{"user-1", "user-2", "user-3"},
		TotalCount: 100, // 模擬總符合條件數量
		HasMore:    true,
	}

	return connect.NewResponse(response), nil
}

// CloneMailbox 複製站內信
func (s Service) CloneMailbox(ctx context.Context, req *connect.Request[v1.CloneMailboxRequest]) (*connect.Response[v1.CloneMailboxResponse], error) {
	logger.Infof("CloneMailbox called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的複製邏輯
	response := &v1.CloneMailboxResponse{
		Mailbox: &v1.Mailbox{
			Id:      "cloned-id-789",
			Title:   req.Msg.GetNewTitle(),
			Content: "複製的內容",
			Type:    v1.MailboxType_MAILBOX_TYPE_GENERAL,
			Status:  v1.MailboxStatus_MAILBOX_STATUS_DRAFT,
		},
		Message: "站內信複製成功",
	}

	return connect.NewResponse(response), nil
}

// GetMailboxStats 取得統計資料
func (s Service) GetMailboxStats(ctx context.Context, req *connect.Request[v1.GetMailboxStatsRequest]) (*connect.Response[v1.GetMailboxStatsResponse], error) {
	logger.Infof("GetMailboxStats called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的統計查詢邏輯
	response := &v1.GetMailboxStatsResponse{
		Stats: &v1.MailboxStats{
			Id:              "stats-id-123",
			MailboxId:       req.Msg.GetId(),
			TotalRecipients: 1000,
			SentCount:       950,
			FailedCount:     50,
			ReadCount:       600,
			ReadRate:        63.16, // 600/950 * 100
			ClickCount:      200,
			ClickRate:       21.05, // 200/950 * 100
		},
	}

	return connect.NewResponse(response), nil
}

// ListUserMessages 會員端：列出收到的站內信
func (s Service) ListUserMessages(ctx context.Context, req *connect.Request[v1.ListUserMessagesRequest]) (*connect.Response[v1.ListUserMessagesResponse], error) {
	logger.Infof("ListUserMessages called for user: %s", req.Msg.GetUserId())

	// TODO: 實作實際的會員訊息查詢邏輯
	response := &v1.ListUserMessagesResponse{
		Messages: []*v1.UserMessage{
			{
				Id:        "msg-1",
				MailboxId: "mailbox-1",
				Title:     "歡迎訊息",
				Content:   "歡迎加入我們的平台",
				Type:      v1.MailboxType_MAILBOX_TYPE_SYSTEM,
				Status:    v1.RecipientStatus_RECIPIENT_STATUS_UNREAD,
				SentAt:    "2025-11-06T10:00:00Z",
			},
		},
		Total:       10,
		UnreadCount: 3,
	}

	return connect.NewResponse(response), nil
}

// MarkAsRead 會員端：標記為已讀
func (s Service) MarkAsRead(ctx context.Context, req *connect.Request[v1.MarkAsReadRequest]) (*connect.Response[v1.MarkAsReadResponse], error) {
	logger.Infof("MarkAsRead called for user: %s, mailbox: %s", req.Msg.GetUserId(), req.Msg.GetMailboxId())

	// TODO: 實作實際的標記已讀邏輯
	response := &v1.MarkAsReadResponse{
		Message: "訊息已標記為已讀",
	}

	return connect.NewResponse(response), nil
}

// DeleteUserMessage 會員端：刪除訊息
func (s Service) DeleteUserMessage(ctx context.Context, req *connect.Request[v1.DeleteUserMessageRequest]) (*connect.Response[v1.DeleteUserMessageResponse], error) {
	logger.Infof("DeleteUserMessage called for user: %s, mailbox: %s", req.Msg.GetUserId(), req.Msg.GetMailboxId())

	// TODO: 實作實際的會員刪除訊息邏輯
	response := &v1.DeleteUserMessageResponse{
		Message: "訊息已刪除",
	}

	return connect.NewResponse(response), nil
}

// mailboxToProto 將 model.Mailbox 轉換為 proto Mailbox
func mailboxToProto(m *model.Mailbox) *v1.Mailbox {
	var attachmentURL *string
	if m.AttachmentURL.Valid {
		attachmentURL = &m.AttachmentURL.String
	}

	var scheduledAt *string
	if m.ScheduledAt.Valid {
		scheduledAt = converter.StringPtr(m.ScheduledAt.Time.Format(time.RFC3339))
	}

	var notes *string
	if m.Notes.Valid {
		notes = &m.Notes.String
	}

	return &v1.Mailbox{
		Id:              m.ID.String(),
		Title:           m.Title,
		Content:         m.Content,
		Type:            v1.MailboxType(m.Type),
		Status:          v1.MailboxStatus(m.Status),
		RecipientType:   v1.RecipientType(m.RecipientType),
		RecipientConfig: m.RecipientConfig.String,
		AttachmentUrl:   attachmentURL,
		ScheduledAt:     scheduledAt,
		CreatorId:       m.CreatorID.String(),
		Notes:           notes,
		TotalRecipients: m.TotalRecipients,
		ReadCount:       m.ReadCount,
		ClickCount:      m.ClickCount,
		CreatedAt:       m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       m.UpdatedAt.Format(time.RFC3339),
	}
}

// conditionToProto 將 model.MailboxCondition 轉換為 proto MailboxCondition
func conditionToProto(c *model.MailboxCondition) *v1.MailboxCondition {
	var description *string
	if c.Description.Valid {
		description = &c.Description.String
	}

	return &v1.MailboxCondition{
		Id:                c.ID.String(),
		MailboxId:         c.MailboxID.String(),
		ConditionType:     v1.ConditionType(c.ConditionType),
		ConditionOperator: v1.ConditionOperator(c.ConditionOperator),
		ConditionValue:    c.ConditionValue,
		Logic:             v1.ConditionLogic(c.Logic),
		Priority:          int32(c.Priority),
		Description:       description,
	}
}

// statsToProto 將 model.MailboxStats 轉換為 proto MailboxStats
func statsToProto(s *model.MailboxStats) *v1.MailboxStats {
	proto := &v1.MailboxStats{
		Id:              s.ID.String(),
		MailboxId:       s.MailboxID.String(),
		TotalRecipients: s.TotalRecipients,
		SentCount:       s.SentCount,
		FailedCount:     s.FailedCount,
		ReadCount:       s.ReadCount,
		ReadRate:        s.ReadRate,
		ClickCount:      s.ClickCount,
		ClickRate:       s.ClickRate,
		DeleteCount:     s.DeleteCount,
		DeleteRate:      s.DeleteRate,
		SendDuration:    s.SendDuration,
	}

	if s.FirstReadAt != nil {
		proto.FirstReadAt = converter.StringPtr(s.FirstReadAt.Format(time.RFC3339))
	}
	if s.LastReadAt != nil {
		proto.LastReadAt = converter.StringPtr(s.LastReadAt.Format(time.RFC3339))
	}
	if s.FirstClickAt != nil {
		proto.FirstClickAt = converter.StringPtr(s.FirstClickAt.Format(time.RFC3339))
	}
	if s.LastClickAt != nil {
		proto.LastClickAt = converter.StringPtr(s.LastClickAt.Format(time.RFC3339))
	}
	if s.SendStartAt != nil {
		proto.SendStartAt = converter.StringPtr(s.SendStartAt.Format(time.RFC3339))
	}
	if s.SendCompleteAt != nil {
		proto.SendCompleteAt = converter.StringPtr(s.SendCompleteAt.Format(time.RFC3339))
	}

	return proto
}

// recipientToUserMessage 將 model.MailboxRecipient 轉換為 proto UserMessage
func recipientToUserMessage(r *model.MailboxRecipient, m *model.Mailbox) *v1.UserMessage {
	var attachmentURL *string
	if m.AttachmentURL.Valid {
		attachmentURL = &m.AttachmentURL.String
	}

	var readAt *string
	if r.ReadAt != nil {
		readAt = converter.StringPtr(r.ReadAt.Format(time.RFC3339))
	}

	var sentAt string
	if r.SentAt != nil {
		sentAt = r.SentAt.Format(time.RFC3339)
	}

	return &v1.UserMessage{
		Id:            r.ID.String(),
		MailboxId:     r.MailboxID.String(),
		Title:         m.Title,
		Content:       m.Content,
		Type:          v1.MailboxType(m.Type),
		Status:        v1.RecipientStatus(r.Status),
		AttachmentUrl: attachmentURL,
		SentAt:        sentAt,
		ReadAt:        readAt,
	}
}
