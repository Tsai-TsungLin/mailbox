# 站內信系統資料庫設計說明

## 📊 核心功能流程設計

### 🔄 **發送流程 (SendMailbox API)**

#### 1. 準備階段
```sql
-- 1.1 更新站內信狀態為"發送中"
UPDATE y_mailboxes 
SET status = 2, updated_at = NOW() 
WHERE id = 'mailbox_id' AND status = 1;

-- 1.2 根據條件篩選目標會員
-- (根據 recipient_type 和 mailbox_conditions 動態生成查詢)
```

#### 2. 批量插入收件記錄
```sql
-- 2.1 為每個目標會員建立收件記錄
INSERT INTO y_mailbox_recipients (mailbox_id, user_id, status, sent_at)
SELECT 'mailbox_id', user_id, 1, NOW()
FROM (篩選出的會員列表);

-- 2.2 更新主表統計
UPDATE y_mailboxes 
SET total_recipients = (SELECT COUNT(*) FROM y_mailbox_recipients WHERE mailbox_id = 'mailbox_id'),
    status = 3  -- 改為"已發送"
WHERE id = 'mailbox_id';
```

#### 3. 初始化統計記錄
```sql
INSERT INTO y_mailbox_stats (
    mailbox_id, total_recipients, sent_count, 
    send_start_at, send_complete_at, send_duration
) VALUES (
    'mailbox_id', 
    (總會員數), 
    (成功發送數),
    '發送開始時間',
    '發送完成時間', 
    (耗時秒數)
);
```

### 📖 **已讀流程 (MarkAsRead API)**

#### 執行邏輯
```sql
-- 1. 更新收件記錄狀態
UPDATE y_mailbox_recipients 
SET 
    status = 2,              -- 設為已讀
    read_at = NOW(),         -- 記錄閱讀時間
    updated_at = NOW()
WHERE mailbox_id = 'mailbox_id' 
  AND user_id = 'user_id' 
  AND status = 1;            -- 只能從未讀改為已讀

-- 2. 觸發器自動更新統計 (sync_mailbox_stats_trigger)
-- 會自動更新 y_mailboxes.read_count 和 y_mailbox_stats 相關欄位
```

#### 統計更新邏輯
```sql
-- 觸發器會執行以下邏輯：
UPDATE y_mailboxes 
SET read_count = (
    SELECT COUNT(*) 
    FROM y_mailbox_recipients 
    WHERE mailbox_id = 'mailbox_id' AND status = 2
)
WHERE id = 'mailbox_id';

-- 同時更新詳細統計表的已讀率
UPDATE y_mailbox_stats 
SET 
    read_count = (新的已讀數),
    read_rate = ROUND((read_count / sent_count) * 100, 2),
    last_read_at = NOW()
WHERE mailbox_id = 'mailbox_id';
```

## 🗃 API欄位對應關係

### **ListMailboxes API ↔ 資料庫欄位**

| API 欄位 | 資料庫欄位 | 說明 |
|---------|-----------|------|
| `page`, `page_size` | `LIMIT`, `OFFSET` | 分頁查詢 |
| `title` | `y_mailboxes.title` | 標題模糊搜尋 |
| `creator_id` | `y_mailboxes.creator_id` | 發送人篩選 |
| `type` | `y_mailboxes.type` | 訊息類型篩選 |
| `status` | `y_mailboxes.status` | 狀態篩選 |
| `created_start/end` | `y_mailboxes.created_at` | 建立時間區間 |
| `scheduled_start/end` | `y_mailboxes.scheduled_at` | 預約時間區間 |

**對應SQL查詢:**
```sql
SELECT id, title, type, status, total_recipients, read_count, 
       ROUND((read_count::DECIMAL/total_recipients)*100, 2) as read_rate
FROM y_mailboxes 
WHERE deleted_at IS NULL
  AND title ILIKE '%搜尋關鍵字%'  -- title篩選
  AND type = 1                    -- type篩選  
  AND status = 3                  -- status篩選
  AND creator_id = 'user_uuid'    -- creator_id篩選
ORDER BY created_at DESC 
LIMIT 10 OFFSET 0;
```

### **CreateMailbox API ↔ 資料庫欄位**

| API 欄位 | 資料庫欄位 | 說明 |
|---------|-----------|------|
| `title` | `y_mailboxes.title` | 訊息標題 |
| `content` | `y_mailboxes.content` | 富文字內容 |
| `type` | `y_mailboxes.type` | 訊息類型枚舉 |
| `recipient_type` | `y_mailboxes.recipient_type` | 收件對象類型 |
| `recipient_config` | `y_mailboxes.recipient_config` | JSON配置 |
| `attachment_url` | `y_mailboxes.attachment_url` | 附加連結 |
| `scheduled_at` | `y_mailboxes.scheduled_at` | 預約發送時間 |
| `notes` | `y_mailboxes.notes` | 內部備註 |
| `conditions[]` | `y_mailbox_conditions.*` | 條件設定 |

**對應SQL操作:**
```sql
-- 1. 插入主記錄
INSERT INTO y_mailboxes (
    title, content, type, recipient_type, recipient_config,
    attachment_url, scheduled_at, creator_id, notes, status
) VALUES (...);

-- 2. 插入條件記錄 (如果是條件發送)
INSERT INTO y_mailbox_conditions (
    mailbox_id, condition_type, condition_operator, 
    condition_value, logic, priority, description
) VALUES (...);
```

### **GetMailbox API ↔ 資料庫欄位**

返回完整的站內信資訊，包含：
- 主要資訊：`y_mailboxes.*`
- 條件設定：`y_mailbox_conditions.*` 
- 統計資料：`y_mailbox_stats.*`

```sql
-- 主要資訊
SELECT * FROM y_mailboxes WHERE id = 'mailbox_id';

-- 關聯條件
SELECT * FROM y_mailbox_conditions 
WHERE mailbox_id = 'mailbox_id' 
ORDER BY priority;

-- 統計資料
SELECT * FROM y_mailbox_stats WHERE mailbox_id = 'mailbox_id';
```

### **ListUserMessages API ↔ 資料庫欄位**

| API 欄位 | 資料庫欄位 | 說明 |
|---------|-----------|------|
| `user_id` | `y_mailbox_recipients.user_id` | 會員ID篩選 |
| `status` | `y_mailbox_recipients.status` | 收件狀態篩選 |
| `type` | `y_mailboxes.type` | 訊息類型篩選 |
| `messages[].id` | `y_mailbox_recipients.id` | 收件記錄ID |
| `messages[].title` | `y_mailboxes.title` | 訊息標題 |
| `messages[].content` | `y_mailboxes.content` | 訊息內容 |
| `messages[].sent_at` | `y_mailbox_recipients.sent_at` | 發送時間 |
| `messages[].read_at` | `y_mailbox_recipients.read_at` | 閱讀時間 |
| `unread_count` | `COUNT(*)` WHERE `status=1` | 未讀數量 |

**對應SQL查詢:**
```sql
-- 會員訊息列表
SELECT 
    mr.id, mr.mailbox_id, m.title, m.content, m.type,
    mr.status, mr.sent_at, mr.read_at, m.attachment_url
FROM y_mailbox_recipients mr
INNER JOIN y_mailboxes m ON mr.mailbox_id = m.id
WHERE mr.user_id = 'user_id' 
  AND mr.deleted_at IS NULL 
  AND mr.status != 3  -- 排除已刪除
ORDER BY mr.sent_at DESC;

-- 未讀數量
SELECT COUNT(*) 
FROM y_mailbox_recipients 
WHERE user_id = 'user_id' AND status = 1 AND deleted_at IS NULL;
```

## 🎯 **關鍵設計特點**

### **1. 雙重統計機制**
- **主表冗餘** (`y_mailboxes.read_count`): 快速列表查詢
- **詳細統計表** (`y_mailbox_stats`): 完整分析數據

### **2. 軟刪除 vs 邏輯刪除**
- **系統軟刪除** (`deleted_at`): 管理端刪除，完全隱藏
- **會員邏輯刪除** (`status=3`): 會員端刪除，仍可統計

### **3. 時間追蹤機制**
- `sent_at`: 實際發送時間
- `read_at`: 首次閱讀時間  
- `clicked_at`: 首次點擊時間
- `deleted_at_user`: 會員刪除時間

### **4. 條件篩選引擎**
支援84種條件類型，通過 `y_mailbox_conditions` 表實現：
- 基本屬性 (1-20): 帳號、姓名、VIP等級等
- 帳務條件 (21-40): 餘額、儲值、提領等  
- 活動條件 (41-60): 參與活動、領取優惠等
- 風險條件 (61-80): 風險等級、黑名單等
- 通知偏好 (81-100): 行銷同意、推播設定等

### **5. 性能優化設計**
- **複合索引**: `(user_id, status)` 快速查詢會員未讀數
- **條件索引**: `WHERE deleted_at IS NULL` 提升軟刪除查詢
- **分區索引**: 按時間分區的 `created_at` 索引
- **統計觸發器**: 自動維護統計一致性

## 🔧 **發送任務設計建議**

### **異步發送架構**
```go
// 發送任務結構
type SendJob struct {
    MailboxID    string
    RecipientIDs []string
    BatchSize    int
    JobID        string
}

// 批次發送邏輯
func (s *Service) ProcessSendJob(job *SendJob) {
    // 1. 分批處理收件人
    for i := 0; i < len(job.RecipientIDs); i += job.BatchSize {
        batch := job.RecipientIDs[i:min(i+job.BatchSize, len(job.RecipientIDs))]
        
        // 2. 批量插入收件記錄
        s.batchInsertRecipients(job.MailboxID, batch)
        
        // 3. 更新進度
        s.updateSendProgress(job.JobID, i+len(batch), len(job.RecipientIDs))
    }
    
    // 4. 完成後更新狀態
    s.completeSending(job.MailboxID)
}
```

這樣的設計能夠支援：
- ✅ 大量會員批次發送
- ✅ 發送進度追蹤  
- ✅ 失敗重試機制
- ✅ 統計數據實時更新
- ✅ 操作審計完整記錄