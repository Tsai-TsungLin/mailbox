package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"connectrpc.com/connect"

	v1 "git.elitepro.ltd/micro-services/mailbox-proto/gen/mailbox/v1"
	"git.elitepro.ltd/micro-services/mailbox-proto/gen/mailbox/v1/v1connect"
)

func main() {
	client := v1connect.NewMailboxServiceClient(http.DefaultClient, "http://localhost:9981")

	// 測試列表查詢
	fmt.Println("=== 測試 ListMailboxes ===")
	listResp, err := client.ListMailboxes(context.Background(), connect.NewRequest(&v1.ListMailboxesRequest{
		Page:     1,
		PageSize: 10,
	}))
	if err != nil {
		log.Printf("ListMailboxes error: %v", err)
	} else {
		fmt.Printf("列表查詢成功: 總數=%d, 頁數=%d\n", listResp.Msg.GetTotal(), listResp.Msg.GetPage())
	}

	// 測試創建站內信
	fmt.Println("\n=== 測試 CreateMailbox ===")
	createResp, err := client.CreateMailbox(context.Background(), connect.NewRequest(&v1.CreateMailboxRequest{
		Title:            "測試站內信標題",
		Content:          "這是一條測試訊息的內容",
		Type:             v1.MailboxType_MAILBOX_TYPE_SYSTEM,
		RecipientType:    v1.RecipientType_RECIPIENT_TYPE_SINGLE,
		RecipientConfig:  `{"user_ids":["user-123"]}`,
		AttachmentUrl:    nil, // 可選
		ScheduledAt:      nil, // 可選，立即發送
		Notes:            nil, // 可選
	}))
	if err != nil {
		log.Printf("CreateMailbox error: %v", err)
	} else {
		fmt.Printf("創建成功: %s, ID=%s\n", createResp.Msg.GetMessage(), createResp.Msg.GetMailbox().GetId())
	}

	// 測試查詢單一站內信
	fmt.Println("\n=== 測試 GetMailbox ===")
	getResp, err := client.GetMailbox(context.Background(), connect.NewRequest(&v1.GetMailboxRequest{
		Id: "test-id-123",
	}))
	if err != nil {
		log.Printf("GetMailbox error: %v", err)
	} else {
		mailbox := getResp.Msg.GetMailbox()
		fmt.Printf("查詢成功: 標題=%s, 類型=%v, 狀態=%v\n", 
			mailbox.GetTitle(), mailbox.GetType(), mailbox.GetStatus())
	}

	// 測試預覽收件人
	fmt.Println("\n=== 測試 PreviewRecipients ===")
	previewResp, err := client.PreviewRecipients(context.Background(), connect.NewRequest(&v1.PreviewRecipientsRequest{
		RecipientType:   v1.RecipientType_RECIPIENT_TYPE_CONDITION,
		RecipientConfig: `{"conditions":[]}`,
		Limit:           func(i int32) *int32 { return &i }(10),
	}))
	if err != nil {
		log.Printf("PreviewRecipients error: %v", err)
	} else {
		fmt.Printf("預覽成功: 符合條件用戶數=%d, 是否有更多=%v\n", 
			previewResp.Msg.GetTotalCount(), previewResp.Msg.GetHasMore())
	}

	// 測試會員端列表
	fmt.Println("\n=== 測試 ListUserMessages ===")
	userMsgResp, err := client.ListUserMessages(context.Background(), connect.NewRequest(&v1.ListUserMessagesRequest{
		UserId:   "user-123",
		Page:     1,
		PageSize: 10,
	}))
	if err != nil {
		log.Printf("ListUserMessages error: %v", err)
	} else {
		fmt.Printf("會員訊息查詢成功: 總數=%d, 未讀數=%d\n", 
			userMsgResp.Msg.GetTotal(), userMsgResp.Msg.GetUnreadCount())
		
		for _, msg := range userMsgResp.Msg.GetMessages() {
			fmt.Printf("  - 訊息: %s (狀態=%v)\n", msg.GetTitle(), msg.GetStatus())
		}
	}

	fmt.Println("\n=== 所有測試完成 ===")
}
