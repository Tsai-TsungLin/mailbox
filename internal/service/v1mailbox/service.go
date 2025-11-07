package v1mailbox

import (
	"context"

	"git.elitepro.ltd/micro-services/mailbox/internal/utils/logger"

	"connectrpc.com/connect"
	v1 "git.elitepro.ltd/micro-services/mailbox-proto/gen/mailbox/v1"
)

// Service 站內信服務實作
type Service struct{}

// ListMailboxes 查詢站內信列表
func (s Service) ListMailboxes(ctx context.Context, req *connect.Request[v1.ListMailboxesRequest]) (*connect.Response[v1.ListMailboxesResponse], error) {
	logger.Infof("ListMailboxes called with page: %d, page_size: %d", req.Msg.GetPage(), req.Msg.GetPageSize())

	// TODO: 實作實際的查詢邏輯
	// 暫時返回空列表作為測試
	response := &v1.ListMailboxesResponse{
		Mailboxes: []*v1.Mailbox{},
		Total:     0,
		Page:      req.Msg.GetPage(),
		PageSize:  req.Msg.GetPageSize(),
	}

	return connect.NewResponse(response), nil
}

// CreateMailbox 建立新站內信
func (s Service) CreateMailbox(ctx context.Context, req *connect.Request[v1.CreateMailboxRequest]) (*connect.Response[v1.CreateMailboxResponse], error) {
	logger.Infof("CreateMailbox called with title: %s", req.Msg.GetTitle())

	// TODO: 實作實際的建立邏輯
	// 暫時返回測試回應
	response := &v1.CreateMailboxResponse{
		Mailbox: &v1.Mailbox{
			Id:      "test-id-123",
			Title:   req.Msg.GetTitle(),
			Content: req.Msg.GetContent(),
			Type:    req.Msg.GetType(),
			Status:  v1.MailboxStatus_MAILBOX_STATUS_DRAFT,
		},
		Message: "站內信建立成功",
	}

	return connect.NewResponse(response), nil
}

// GetMailbox 取得單一站內信詳情
func (s Service) GetMailbox(ctx context.Context, req *connect.Request[v1.GetMailboxRequest]) (*connect.Response[v1.GetMailboxResponse], error) {
	logger.Infof("GetMailbox called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的查詢邏輯
	response := &v1.GetMailboxResponse{
		Mailbox: &v1.Mailbox{
			Id:      req.Msg.GetId(),
			Title:   "測試站內信",
			Content: "這是測試內容",
			Type:    v1.MailboxType_MAILBOX_TYPE_SYSTEM,
			Status:  v1.MailboxStatus_MAILBOX_STATUS_DRAFT,
		},
		Conditions: []*v1.MailboxCondition{},
		Stats: &v1.MailboxStats{
			Id:              "stats-id-123",
			MailboxId:       req.Msg.GetId(),
			TotalRecipients: 0,
			SentCount:       0,
			ReadCount:       0,
		},
	}

	return connect.NewResponse(response), nil
}

// UpdateMailbox 更新站內信
func (s Service) UpdateMailbox(ctx context.Context, req *connect.Request[v1.UpdateMailboxRequest]) (*connect.Response[v1.UpdateMailboxResponse], error) {
	logger.Infof("UpdateMailbox called with id: %s", req.Msg.GetId())

	// TODO: 實作實際的更新邏輯
	response := &v1.UpdateMailboxResponse{
		Mailbox: &v1.Mailbox{
			Id:      req.Msg.GetId(),
			Title:   req.Msg.GetTitle(),
			Content: req.Msg.GetContent(),
			Status:  req.Msg.GetStatus(),
		},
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
