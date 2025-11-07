# 站內信API實現指南

## 🚀 核心業務邏輯實現

### 📤 **SendMailbox API 實現邏輯**

```go
func (s *Service) SendMailbox(ctx context.Context, req *connect.Request[v1.SendMailboxRequest]) (*connect.Response[v1.SendMailboxResponse], error) {
    mailboxID := req.Msg.GetId()
    
    // 1. 驗證站內信狀態
    mailbox, err := s.getMailboxByID(ctx, mailboxID)
    if err != nil {
        return nil, err
    }
    
    if mailbox.Status != model.MailboxStatusDraft && !req.Msg.GetForceSend() {
        return nil, errors.New("只能發送草稿狀態的站內信")
    }
    
    // 2. 根據收件類型獲取目標會員列表
    recipientIDs, err := s.getRecipientsByType(ctx, mailbox)
    if err != nil {
        return nil, err
    }
    
    // 3. 更新狀態為發送中
    err = s.updateMailboxStatus(ctx, mailboxID, model.MailboxStatusSending)
    if err != nil {
        return nil, err
    }
    
    // 4. 創建發送任務 (異步處理)
    jobID := uuid.NewString()
    sendJob := &SendJob{
        JobID:        jobID,
        MailboxID:    mailboxID,
        RecipientIDs: recipientIDs,
        BatchSize:    1000, // 每批次1000人
    }
    
    // 5. 提交到任務隊列
    err = s.jobQueue.SubmitSendJob(sendJob)
    if err != nil {
        // 回滾狀態
        s.updateMailboxStatus(ctx, mailboxID, model.MailboxStatusDraft)
        return nil, err
    }
    
    // 6. 記錄操作日誌
    s.logOperation(ctx, mailboxID, model.LogActionSend, "開始發送站內信", map[string]interface{}{
        "recipient_count": len(recipientIDs),
        "job_id": jobID,
    })
    
    return connect.NewResponse(&v1.SendMailboxResponse{
        Message:        "站內信發送任務已提交",
        RecipientCount: int32(len(recipientIDs)),
        JobId:          jobID,
    }), nil
}

// 異步發送任務處理
func (s *Service) ProcessSendJob(job *SendJob) error {
    startTime := time.Now()
    
    // 1. 初始化統計記錄
    stats := &model.MailboxStats{
        MailboxID:       uuid.MustParse(job.MailboxID),
        TotalRecipients: int32(len(job.RecipientIDs)),
        SendStartAt:     &startTime,
    }
    err := s.db.Create(stats).Error
    if err != nil {
        return err
    }
    
    sentCount := 0
    failedCount := 0
    
    // 2. 分批處理收件人
    for i := 0; i < len(job.RecipientIDs); i += job.BatchSize {
        end := i + job.BatchSize
        if end > len(job.RecipientIDs) {
            end = len(job.RecipientIDs)
        }
        
        batch := job.RecipientIDs[i:end]
        
        // 批量插入收件記錄
        recipients := make([]model.MailboxRecipient, len(batch))
        now := time.Now()
        
        for j, userID := range batch {
            recipients[j] = model.MailboxRecipient{
                MailboxID: uuid.MustParse(job.MailboxID),
                UserID:    uuid.MustParse(userID),
                Status:    model.RecipientStatusUnread,
                SentAt:    &now,
            }
        }
        
        // 批量插入
        result := s.db.Create(&recipients)
        if result.Error != nil {
            failedCount += len(batch)
            continue
        }
        
        sentCount += len(batch)
        
        // 更新進度 (可以通過Redis或其他方式通知前端)
        s.updateJobProgress(job.JobID, sentCount, len(job.RecipientIDs))
    }
    
    // 3. 完成發送，更新狀態
    completeTime := time.Now()
    duration := int32(completeTime.Sub(startTime).Seconds())
    
    // 更新統計
    s.db.Model(stats).Updates(map[string]interface{}{
        "sent_count":       sentCount,
        "failed_count":     failedCount,
        "send_complete_at": &completeTime,
        "send_duration":    duration,
    })
    
    // 更新主表
    s.db.Model(&model.Mailbox{}).Where("id = ?", job.MailboxID).Updates(map[string]interface{}{
        "status":           model.MailboxStatusSent,
        "total_recipients": sentCount,
    })
    
    // 記錄完成日誌
    s.logOperation(context.Background(), job.MailboxID, model.LogActionSend, "站內信發送完成", map[string]interface{}{
        "sent_count":   sentCount,
        "failed_count": failedCount,
        "duration":     duration,
    })
    
    return nil
}
```

### 📖 **MarkAsRead API 實現邏輯**

```go
func (s *Service) MarkAsRead(ctx context.Context, req *connect.Request[v1.MarkAsReadRequest]) (*connect.Response[v1.MarkAsReadResponse], error) {
    userID := req.Msg.GetUserId()
    mailboxID := req.Msg.GetMailboxId()
    
    // 1. 查找收件記錄
    var recipient model.MailboxRecipient
    err := s.db.Where("user_id = ? AND mailbox_id = ? AND deleted_at IS NULL", userID, mailboxID).
        First(&recipient).Error
    
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("未找到該訊息")
        }
        return nil, err
    }
    
    // 2. 檢查當前狀態
    if recipient.Status == model.RecipientStatusRead {
        return connect.NewResponse(&v1.MarkAsReadResponse{
            Message: "訊息已經是已讀狀態",
        }), nil
    }
    
    if recipient.Status == model.RecipientStatusDeleted {
        return nil, errors.New("已刪除的訊息無法標記為已讀")
    }
    
    // 3. 更新為已讀狀態
    now := time.Now()
    err = s.db.Model(&recipient).Updates(map[string]interface{}{
        "status":  model.RecipientStatusRead,
        "read_at": &now,
    }).Error
    
    if err != nil {
        return nil, err
    }
    
    // 4. 觸發器會自動更新統計，但我們也可以手動觸發
    // s.updateMailboxStats(ctx, mailboxID)
    
    return connect.NewResponse(&v1.MarkAsReadResponse{
        Message: "訊息已標記為已讀",
    }), nil
}
```

### 🔍 **PreviewRecipients API 實現邏輯**

```go
func (s *Service) PreviewRecipients(ctx context.Context, req *connect.Request[v1.PreviewRecipientsRequest]) (*connect.Response[v1.PreviewRecipientsResponse], error) {
    recipientType := req.Msg.GetRecipientType()
    recipientConfig := req.Msg.GetRecipientConfig()
    conditions := req.Msg.GetConditions()
    limit := req.Msg.GetLimit()
    
    if limit == 0 {
        limit = 100 // 預設限制100筆
    }
    
    var userIDs []string
    var totalCount int32
    var err error
    
    switch recipientType {
    case v1.RecipientType_RECIPIENT_TYPE_SINGLE:
        // 單一會員
        userIDs, err = s.getSingleRecipients(recipientConfig)
        
    case v1.RecipientType_RECIPIENT_TYPE_GROUP:
        // 群組發送
        userIDs, err = s.getGroupRecipients(recipientConfig)
        
    case v1.RecipientType_RECIPIENT_TYPE_CONDITION:
        // 條件篩選 - 最複雜的邏輯
        userIDs, totalCount, err = s.getConditionRecipients(ctx, conditions, limit)
        
    default:
        return nil, errors.New("不支援的收件對象類型")
    }
    
    if err != nil {
        return nil, err
    }
    
    // 如果不是條件篩選，需要計算總數
    if recipientType != v1.RecipientType_RECIPIENT_TYPE_CONDITION {
        totalCount = int32(len(userIDs))
        
        // 限制返回數量
        if int(limit) < len(userIDs) {
            userIDs = userIDs[:limit]
        }
    }
    
    return connect.NewResponse(&v1.PreviewRecipientsResponse{
        UserIds:    userIDs,
        TotalCount: totalCount,
        HasMore:    totalCount > int32(len(userIDs)),
    }), nil
}

// 條件篩選的核心邏輯
func (s *Service) getConditionRecipients(ctx context.Context, conditions []*v1.MailboxCondition, limit int32) ([]string, int32, error) {
    // 構建動態SQL查詢
    query := s.db.Table("users u").Select("u.id")
    
    // 處理每個條件
    for i, condition := range conditions {
        whereClause, args := s.buildConditionSQL(condition)
        
        if i == 0 {
            query = query.Where(whereClause, args...)
        } else {
            // 根據邏輯關係連接
            if condition.GetLogic() == v1.ConditionLogic_CONDITION_LOGIC_AND {
                query = query.Where(whereClause, args...)
            } else {
                query = query.Or(whereClause, args...)
            }
        }
    }
    
    // 計算總數
    var totalCount int64
    err := query.Count(&totalCount).Error
    if err != nil {
        return nil, 0, err
    }
    
    // 獲取限制數量的結果
    var userIDs []string
    err = query.Limit(int(limit)).Pluck("id", &userIDs).Error
    if err != nil {
        return nil, 0, err
    }
    
    return userIDs, int32(totalCount), nil
}

// 構建條件SQL (根據84種條件類型)
func (s *Service) buildConditionSQL(condition *v1.MailboxCondition) (string, []interface{}) {
    conditionType := condition.GetConditionType()
    operator := condition.GetConditionOperator()
    value := condition.GetConditionValue()
    
    switch conditionType {
    case v1.ConditionType_CONDITION_TYPE_ACCOUNT:
        // 會員帳號
        return s.buildStringCondition("u.account", operator, value)
        
    case v1.ConditionType_CONDITION_TYPE_VIP_LEVEL:
        // VIP等級
        return s.buildNumberCondition("u.vip_level", operator, value)
        
    case v1.ConditionType_CONDITION_TYPE_LAST_LOGIN:
        // 最後登入時間
        return s.buildDateCondition("u.last_login_at", operator, value)
        
    case v1.ConditionType_CONDITION_TYPE_BALANCE:
        // 主錢包餘額 (需要JOIN wallet表)
        query := "EXISTS (SELECT 1 FROM wallets w WHERE w.user_id = u.id AND w.balance " + s.getOperatorSQL(operator) + " ?)"
        return query, []interface{}{value}
        
    // ... 其他條件類型的實現
    default:
        return "1=1", []interface{}{} // 預設不篩選
    }
}
```

## 📊 **統計更新機制**

### **實時統計更新觸發器**

```sql
-- 當收件狀態改變時自動更新統計
CREATE OR REPLACE FUNCTION sync_mailbox_stats()
RETURNS TRIGGER AS $$
DECLARE
    mailbox_record RECORD;
    stats_record RECORD;
BEGIN
    -- 獲取該站內信的最新統計
    SELECT 
        COUNT(*) as total_recipients,
        COUNT(CASE WHEN status = 2 THEN 1 END) as read_count,
        COUNT(CASE WHEN clicked_at IS NOT NULL THEN 1 END) as click_count,
        COUNT(CASE WHEN status = 3 THEN 1 END) as delete_count,
        MIN(CASE WHEN status = 2 THEN read_at END) as first_read_at,
        MAX(CASE WHEN status = 2 THEN read_at END) as last_read_at,
        MIN(clicked_at) as first_click_at,
        MAX(clicked_at) as last_click_at
    INTO stats_record
    FROM y_mailbox_recipients 
    WHERE mailbox_id = NEW.mailbox_id AND deleted_at IS NULL;
    
    -- 更新主表統計
    UPDATE y_mailboxes 
    SET 
        read_count = stats_record.read_count,
        click_count = stats_record.click_count,
        updated_at = NOW()
    WHERE id = NEW.mailbox_id;
    
    -- 更新詳細統計表
    INSERT INTO y_mailbox_stats (
        mailbox_id, total_recipients, read_count, click_count, delete_count,
        read_rate, click_rate, delete_rate,
        first_read_at, last_read_at, first_click_at, last_click_at
    ) VALUES (
        NEW.mailbox_id,
        stats_record.total_recipients,
        stats_record.read_count,
        stats_record.click_count,
        stats_record.delete_count,
        CASE WHEN stats_record.total_recipients > 0 
             THEN ROUND((stats_record.read_count::DECIMAL / stats_record.total_recipients) * 100, 2)
             ELSE 0 END,
        CASE WHEN stats_record.total_recipients > 0 
             THEN ROUND((stats_record.click_count::DECIMAL / stats_record.total_recipients) * 100, 2)
             ELSE 0 END,
        CASE WHEN stats_record.total_recipients > 0 
             THEN ROUND((stats_record.delete_count::DECIMAL / stats_record.total_recipients) * 100, 2)
             ELSE 0 END,
        stats_record.first_read_at,
        stats_record.last_read_at,
        stats_record.first_click_at,
        stats_record.last_click_at
    )
    ON CONFLICT (mailbox_id) DO UPDATE SET
        read_count = EXCLUDED.read_count,
        click_count = EXCLUDED.click_count,
        delete_count = EXCLUDED.delete_count,
        read_rate = EXCLUDED.read_rate,
        click_rate = EXCLUDED.click_rate,
        delete_rate = EXCLUDED.delete_rate,
        last_read_at = EXCLUDED.last_read_at,
        last_click_at = EXCLUDED.last_click_at,
        updated_at = NOW();
    
    RETURN NEW;
END;
$$ language 'plpgsql';
```

## 🎯 **性能優化建議**

### **1. 索引優化策略**

```sql
-- 針對高頻查詢的複合索引
CREATE INDEX CONCURRENTLY idx_recipients_user_status_sent 
ON y_mailbox_recipients(user_id, status, sent_at DESC) 
WHERE deleted_at IS NULL;

-- 分區索引 (按月分區)
CREATE INDEX CONCURRENTLY idx_mailboxes_created_month 
ON y_mailboxes(date_trunc('month', created_at), status) 
WHERE deleted_at IS NULL;

-- 條件查詢優化索引
CREATE INDEX CONCURRENTLY idx_conditions_mailbox_priority 
ON y_mailbox_conditions(mailbox_id, priority ASC) 
WHERE deleted_at IS NULL;
```

### **2. 查詢優化**

```go
// 使用預編譯語句
var (
    getUserMessagesStmt = `
        SELECT mr.id, mr.mailbox_id, m.title, m.content, m.type, 
               mr.status, mr.sent_at, mr.read_at, m.attachment_url
        FROM y_mailbox_recipients mr
        INNER JOIN y_mailboxes m ON mr.mailbox_id = m.id
        WHERE mr.user_id = $1 AND mr.deleted_at IS NULL AND mr.status != 3
        ORDER BY mr.sent_at DESC
        LIMIT $2 OFFSET $3`
        
    getUnreadCountStmt = `
        SELECT COUNT(*) 
        FROM y_mailbox_recipients 
        WHERE user_id = $1 AND status = 1 AND deleted_at IS NULL`
)

// 批量查詢優化
func (s *Service) GetUserMessagesWithUnreadCount(userID string, page, pageSize int) (*UserMessagesResult, error) {
    offset := (page - 1) * pageSize
    
    // 並發執行兩個查詢
    var messages []UserMessage
    var unreadCount int
    var wg sync.WaitGroup
    var err1, err2 error
    
    wg.Add(2)
    
    // 查詢訊息列表
    go func() {
        defer wg.Done()
        err1 = s.db.Raw(getUserMessagesStmt, userID, pageSize, offset).Scan(&messages).Error
    }()
    
    // 查詢未讀數量
    go func() {
        defer wg.Done()
        err2 = s.db.Raw(getUnreadCountStmt, userID).Scan(&unreadCount).Error
    }()
    
    wg.Wait()
    
    if err1 != nil {
        return nil, err1
    }
    if err2 != nil {
        return nil, err2
    }
    
    return &UserMessagesResult{
        Messages:    messages,
        UnreadCount: unreadCount,
    }, nil
}
```

### **3. 快取策略**

```go
// Redis快取熱點數據
func (s *Service) GetMailboxWithCache(mailboxID string) (*model.Mailbox, error) {
    cacheKey := fmt.Sprintf("mailbox:%s", mailboxID)
    
    // 嘗試從快取讀取
    cached, err := s.redis.Get(ctx, cacheKey).Result()
    if err == nil {
        var mailbox model.Mailbox
        json.Unmarshal([]byte(cached), &mailbox)
        return &mailbox, nil
    }
    
    // 從資料庫讀取
    var mailbox model.Mailbox
    err = s.db.Where("id = ? AND deleted_at IS NULL", mailboxID).First(&mailbox).Error
    if err != nil {
        return nil, err
    }
    
    // 寫入快取 (TTL 5分鐘)
    mailboxJSON, _ := json.Marshal(mailbox)
    s.redis.Set(ctx, cacheKey, mailboxJSON, 5*time.Minute)
    
    return &mailbox, nil
}

// 快取失效策略
func (s *Service) InvalidateMailboxCache(mailboxID string) {
    cacheKey := fmt.Sprintf("mailbox:%s", mailboxID)
    s.redis.Del(ctx, cacheKey)
    
    // 同時失效相關統計快取
    statsKey := fmt.Sprintf("mailbox_stats:%s", mailboxID)
    s.redis.Del(ctx, statsKey)
}
```

這個設計能夠支援：
- ✅ **高併發讀取** - 索引優化 + Redis快取
- ✅ **大量發送** - 異步任務 + 批次處理  
- ✅ **實時統計** - 觸發器自動更新
- ✅ **條件篩選** - 動態SQL生成
- ✅ **操作審計** - 完整日誌記錄
- ✅ **性能監控** - 發送時間追蹤