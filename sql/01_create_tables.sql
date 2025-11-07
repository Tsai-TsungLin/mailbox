-- ==========================================
-- 站內信系統資料庫結構 (PostgreSQL)
-- 版本: v1.0
-- 日期: 2025-11-06
-- ==========================================

-- 設定資料庫編碼和時區
SET timezone = 'Asia/Taipei';

-- ==========================================
-- 1. 站內信主表 (mailboxes)
-- API對應: CreateMailbox, GetMailbox, UpdateMailbox, ListMailboxes
-- 用途: 存儲站內信的基本資訊、內容、狀態等
-- ==========================================

CREATE TABLE y_mailboxes (
    -- 主鍵 (UUID v7 提供更好的排序性能) - 需在應用層生成UUID v7
    id UUID PRIMARY KEY,
    
    -- 基本訊息內容 (對應 CreateMailboxRequest)
    title VARCHAR(200) NOT NULL,                    -- 訊息標題
    content TEXT NOT NULL,                          -- 訊息內容 (支援HTML富文字)
    type SMALLINT NOT NULL DEFAULT 0,               -- 訊息類型: 0=未指定, 1=系統公告, 2=活動通知, 3=安全通知, 4=一般訊息
    status SMALLINT NOT NULL DEFAULT 1,             -- 訊息狀態: 0=未指定, 1=草稿, 2=發送中, 3=已發送, 4=停用
    
    -- 收件設定 (對應 PreviewRecipients, SendMailbox)
    recipient_type SMALLINT NOT NULL DEFAULT 0,     -- 收件對象類型: 0=未指定, 1=單一會員, 2=群組, 3=標籤, 4=等級, 5=條件篩選
    recipient_config JSONB,                         -- 收件對象配置 (JSON格式存儲複雜配置)
    
    -- 附加功能 (對應 CreateMailboxRequest.attachment_url, scheduled_at)
    attachment_url VARCHAR(500),                    -- 附加連結 (點擊跳轉頁面)
    scheduled_at TIMESTAMPTZ,                       -- 預約發送時間 (NULL表示立即發送)
    
    -- 管理資訊 (對應操作日誌功能)
    creator_id UUID NOT NULL,                       -- 建立人員ID (關聯到account系統)
    notes TEXT,                                     -- 備註 (內部使用，不顯示給會員)
    
    -- 統計資訊 (冗餘欄位，提升 GetMailboxStats 查詢效能)
    total_recipients INTEGER DEFAULT 0,             -- 總發送人數
    read_count INTEGER DEFAULT 0,                   -- 已讀人數
    click_count INTEGER DEFAULT 0,                  -- 點擊人數
    
    -- 系統欄位
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,                         -- 軟刪除
    
    -- 索引設計 (基於 ListMailboxes 查詢需求)
    CONSTRAINT chk_mailbox_type CHECK (type BETWEEN 0 AND 4),
    CONSTRAINT chk_mailbox_status CHECK (status BETWEEN 0 AND 4),
    CONSTRAINT chk_recipient_type CHECK (recipient_type BETWEEN 0 AND 5)
);

-- 索引設計 (針對 ListMailboxes API 的篩選條件)
CREATE INDEX idx_mailboxes_title ON y_mailboxes(title) WHERE deleted_at IS NULL;           -- 標題搜尋
CREATE INDEX idx_mailboxes_type ON y_mailboxes(type) WHERE deleted_at IS NULL;             -- 類型篩選
CREATE INDEX idx_mailboxes_status ON y_mailboxes(status) WHERE deleted_at IS NULL;         -- 狀態篩選
CREATE INDEX idx_mailboxes_creator ON y_mailboxes(creator_id) WHERE deleted_at IS NULL;    -- 發送人篩選
CREATE INDEX idx_mailboxes_created ON y_mailboxes(created_at) WHERE deleted_at IS NULL;    -- 建立時間排序
CREATE INDEX idx_mailboxes_scheduled ON y_mailboxes(scheduled_at) WHERE deleted_at IS NULL AND scheduled_at IS NOT NULL; -- 預約發送查詢
CREATE INDEX idx_mailboxes_deleted ON y_mailboxes(deleted_at);                             -- 軟刪除查詢

-- ==========================================
-- 2. 收件記錄表 (mailbox_recipients)  
-- API對應: SendMailbox, MarkAsRead, ListUserMessages, DeleteUserMessage
-- 用途: 追蹤每個會員的收件狀態、已讀狀態、操作時間等
-- ==========================================

CREATE TABLE y_mailbox_recipients (
    -- 主鍵 (UUID v7) 
    id UUID PRIMARY KEY,
    
    -- 關聯資訊  
    mailbox_id UUID NOT NULL REFERENCES y_mailboxes(id) ON DELETE CASCADE,    -- 站內信ID
    user_id UUID NOT NULL,                                                     -- 收件會員ID (關聯到account系統)
    
    -- 狀態資訊 (對應 MarkAsRead, DeleteUserMessage API)
    status SMALLINT NOT NULL DEFAULT 1,                                        -- 收件狀態: 0=未指定, 1=未讀, 2=已讀, 3=已刪除
    
    -- 操作時間追蹤 (用於統計分析)
    sent_at TIMESTAMPTZ,                                                       -- 實際發送時間 (SendMailbox執行時設定)
    read_at TIMESTAMPTZ,                                                       -- 讀取時間 (MarkAsRead API設定)
    clicked_at TIMESTAMPTZ,                                                    -- 點擊時間 (點擊附加連結時設定)
    deleted_at_user TIMESTAMPTZ,                                               -- 會員刪除時間 (DeleteUserMessage API設定)
    
    -- 系統欄位
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,                                                    -- 系統軟刪除
    
    -- 約束設計
    CONSTRAINT chk_recipient_status CHECK (status BETWEEN 0 AND 3),
    CONSTRAINT uk_mailbox_user UNIQUE (mailbox_id, user_id)                    -- 防止重複發送給同一會員
);

-- 索引設計 (針對各API的查詢需求)
CREATE INDEX idx_mailbox_recipients_mailbox ON y_mailbox_recipients(mailbox_id) WHERE deleted_at IS NULL;     -- GetMailbox 查詢收件列表
CREATE INDEX idx_mailbox_recipients_user ON y_mailbox_recipients(user_id) WHERE deleted_at IS NULL;           -- ListUserMessages API
CREATE INDEX idx_mailbox_recipients_status ON y_mailbox_recipients(status) WHERE deleted_at IS NULL;          -- 狀態篩選
CREATE INDEX idx_mailbox_recipients_sent ON y_mailbox_recipients(sent_at) WHERE deleted_at IS NULL;           -- 發送時間排序
CREATE INDEX idx_mailbox_recipients_user_status ON y_mailbox_recipients(user_id, status) WHERE deleted_at IS NULL; -- 會員端未讀數量查詢

-- ==========================================
-- 3. 條件設定表 (mailbox_conditions)
-- API對應: CreateMailbox, PreviewRecipients (條件發送功能)
-- 用途: 存儲複雜的條件篩選規則，支援AND/OR邏輯組合
-- ==========================================

CREATE TABLE y_mailbox_conditions (
    -- 主鍵 (UUID v7) 
    id UUID PRIMARY KEY,
    
    -- 關聯資訊
    mailbox_id UUID NOT NULL REFERENCES y_mailboxes(id) ON DELETE CASCADE,    -- 站內信ID
    
    -- 條件設定 (對應 PreviewRecipients API 的條件篩選)
    condition_type SMALLINT NOT NULL,                                          -- 條件類型: 1-20=基本屬性, 21-40=帳務, 41-60=活動, 61-80=風險, 81-100=通知偏好
    condition_operator SMALLINT NOT NULL,                                      -- 運算子: 1=等於, 2=不等於, 3=大於, 4=大於等於, 5=小於, 6=小於等於, 7=模糊搜尋, 8=包含, 9=不包含, 10=區間, 11=為空, 12=不為空
    condition_value VARCHAR(1000) NOT NULL,                                    -- 條件值 (可存JSON格式的複雜值)
    logic SMALLINT NOT NULL DEFAULT 1,                                         -- 邏輯關係: 1=AND, 2=OR (與下一個條件的關係)
    priority SMALLINT NOT NULL DEFAULT 0,                                      -- 優先順序 (用於條件排序和執行順序)
    
    -- 描述資訊 (便於管理員理解條件)
    description VARCHAR(500),                                                  -- 條件描述
    
    -- 系統欄位
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- 約束設計
    CONSTRAINT chk_condition_type CHECK (condition_type BETWEEN 1 AND 100),
    CONSTRAINT chk_condition_operator CHECK (condition_operator BETWEEN 1 AND 12),
    CONSTRAINT chk_logic CHECK (logic BETWEEN 1 AND 2)
);

-- 索引設計
CREATE INDEX idx_mailbox_conditions_mailbox ON y_mailbox_conditions(mailbox_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_mailbox_conditions_sort ON y_mailbox_conditions(mailbox_id, priority) WHERE deleted_at IS NULL;

-- ==========================================
-- 4. 統計資料表 (mailbox_stats)
-- API對應: GetMailboxStats (詳細統計查詢)
-- 用途: 存儲詳細的發送統計、已讀率、點擊率等指標
-- ==========================================

CREATE TABLE y_mailbox_stats (
    -- 主鍵 (UUID v7) 
    id UUID PRIMARY KEY,
    
    -- 關聯資訊 (一對一關係)
    mailbox_id UUID NOT NULL UNIQUE REFERENCES y_mailboxes(id) ON DELETE CASCADE,
    
    -- 發送統計 (SendMailbox API 執行時更新)
    total_recipients INTEGER NOT NULL DEFAULT 0,                              -- 總發送人數
    sent_count INTEGER NOT NULL DEFAULT 0,                                    -- 成功發送數
    failed_count INTEGER NOT NULL DEFAULT 0,                                  -- 發送失敗數
    
    -- 閱讀統計 (MarkAsRead API 觸發時更新)
    read_count INTEGER NOT NULL DEFAULT 0,                                    -- 已讀人數
    read_rate DECIMAL(5,2) NOT NULL DEFAULT 0,                                -- 已讀率 (%) = read_count/sent_count*100
    first_read_at TIMESTAMPTZ,                                                -- 首次閱讀時間
    last_read_at TIMESTAMPTZ,                                                 -- 最後閱讀時間
    
    -- 點擊統計 (點擊附加連結時更新)
    click_count INTEGER NOT NULL DEFAULT 0,                                   -- 點擊人數
    click_rate DECIMAL(5,2) NOT NULL DEFAULT 0,                               -- 點擊率 (%) = click_count/sent_count*100
    first_click_at TIMESTAMPTZ,                                               -- 首次點擊時間
    last_click_at TIMESTAMPTZ,                                                -- 最後點擊時間
    
    -- 刪除統計 (DeleteUserMessage API 觸發時更新)
    delete_count INTEGER NOT NULL DEFAULT 0,                                  -- 刪除人數
    delete_rate DECIMAL(5,2) NOT NULL DEFAULT 0,                              -- 刪除率 (%) = delete_count/sent_count*100
    
    -- 發送時間統計 (SendMailbox API 執行時間追蹤)
    send_start_at TIMESTAMPTZ,                                                -- 發送開始時間
    send_complete_at TIMESTAMPTZ,                                             -- 發送完成時間
    send_duration INTEGER DEFAULT 0,                                          -- 發送耗時 (秒)
    
    -- 系統欄位
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- 索引設計
CREATE UNIQUE INDEX idx_mailbox_stats_mailbox ON y_mailbox_stats(mailbox_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_mailbox_stats_updated ON y_mailbox_stats(updated_at) WHERE deleted_at IS NULL;

-- ==========================================
-- 5. 操作日誌表 (mailbox_logs)
-- API對應: 所有管理端API (記錄操作歷史)
-- 用途: 記錄管理員的所有操作，用於審計和追蹤
-- ==========================================

CREATE TABLE y_mailbox_logs (
    -- 主鍵 (UUID v7) 
    id UUID PRIMARY KEY,
    
    -- 關聯資訊 (可空，如匯出操作不關聯特定站內信)
    mailbox_id UUID REFERENCES y_mailboxes(id) ON DELETE SET NULL,            -- 站內信ID
    operator_id UUID NOT NULL,                                                -- 操作人員ID (關聯到account系統)
    
    -- 操作資訊 (記錄所有API調用)
    action SMALLINT NOT NULL,                                                  -- 操作類型: 1=建立, 2=修改, 3=刪除, 4=發送, 5=停止發送, 6=複製, 7=預覽, 8=匯出
    description VARCHAR(500) NOT NULL,                                        -- 操作描述
    content JSONB,                                                            -- 操作內容詳情 (JSON格式存儲請求參數)
    ip_address INET NOT NULL,                                                 -- 操作IP (支援IPv6)
    user_agent VARCHAR(500),                                                  -- 瀏覽器資訊
    
    -- 操作結果
    success BOOLEAN NOT NULL DEFAULT TRUE,                                    -- 操作是否成功
    error_message VARCHAR(1000),                                              -- 錯誤訊息 (失敗時記錄)
    
    -- 系統欄位
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    
    -- 約束設計
    CONSTRAINT chk_action CHECK (action BETWEEN 1 AND 8)
);

-- 索引設計 (支援操作歷史查詢和審計)
CREATE INDEX idx_mailbox_logs_mailbox ON y_mailbox_logs(mailbox_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_mailbox_logs_operator ON y_mailbox_logs(operator_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_mailbox_logs_action ON y_mailbox_logs(action) WHERE deleted_at IS NULL;
CREATE INDEX idx_mailbox_logs_created ON y_mailbox_logs(created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_mailbox_logs_result ON y_mailbox_logs(success) WHERE deleted_at IS NULL;

-- ==========================================
-- 建立更新時間自動觸發器
-- ==========================================

-- 建立更新 updated_at 的函數
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 為所有表建立 updated_at 觸發器
CREATE TRIGGER update_mailboxes_updated_at BEFORE UPDATE ON y_mailboxes FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_mailbox_recipients_updated_at BEFORE UPDATE ON y_mailbox_recipients FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_mailbox_conditions_updated_at BEFORE UPDATE ON y_mailbox_conditions FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_mailbox_stats_updated_at BEFORE UPDATE ON y_mailbox_stats FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_mailbox_logs_updated_at BEFORE UPDATE ON y_mailbox_logs FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==========================================
-- 建立統計更新觸發器 (自動維護統計數據)
-- ==========================================

-- 統計數據同步函數
CREATE OR REPLACE FUNCTION sync_mailbox_stats()
RETURNS TRIGGER AS $$
BEGIN
    -- 當收件記錄狀態改變時，更新統計
    IF TG_OP = 'UPDATE' AND OLD.status != NEW.status THEN
        -- 更新主表的統計欄位
        UPDATE y_mailboxes 
        SET 
            read_count = (
                SELECT COUNT(*) 
                FROM y_mailbox_recipients 
                WHERE mailbox_id = NEW.mailbox_id 
                AND status = 2 
                AND deleted_at IS NULL
            ),
            click_count = (
                SELECT COUNT(*) 
                FROM y_mailbox_recipients 
                WHERE mailbox_id = NEW.mailbox_id 
                AND clicked_at IS NOT NULL 
                AND deleted_at IS NULL
            )
        WHERE id = NEW.mailbox_id;
        
        -- 更新詳細統計表
        INSERT INTO y_mailbox_stats (mailbox_id, read_count, click_count)
        VALUES (NEW.mailbox_id, 
            (SELECT COUNT(*) FROM y_mailbox_recipients WHERE mailbox_id = NEW.mailbox_id AND status = 2 AND deleted_at IS NULL),
            (SELECT COUNT(*) FROM y_mailbox_recipients WHERE mailbox_id = NEW.mailbox_id AND clicked_at IS NOT NULL AND deleted_at IS NULL)
        )
        ON CONFLICT (mailbox_id) DO UPDATE SET
            read_count = EXCLUDED.read_count,
            click_count = EXCLUDED.click_count,
            read_rate = CASE 
                WHEN y_mailbox_stats.sent_count > 0 
                THEN ROUND((EXCLUDED.read_count::DECIMAL / y_mailbox_stats.sent_count) * 100, 2)
                ELSE 0 
            END,
            click_rate = CASE 
                WHEN y_mailbox_stats.sent_count > 0 
                THEN ROUND((EXCLUDED.click_count::DECIMAL / y_mailbox_stats.sent_count) * 100, 2)
                ELSE 0 
            END,
            updated_at = NOW();
    END IF;
    
    RETURN NEW;
END;
$$ language 'plpgsql';

-- 建立統計同步觸發器
CREATE TRIGGER sync_mailbox_stats_trigger
    AFTER UPDATE ON y_mailbox_recipients
    FOR EACH ROW EXECUTE FUNCTION sync_mailbox_stats();

-- ==========================================
-- 建立視圖 (簡化常用查詢)
-- ==========================================

-- 站內信列表視圖 (對應 ListMailboxes API)
CREATE VIEW v_mailbox_list AS
SELECT 
    m.id,
    m.title,
    m.type,
    m.status,
    m.recipient_type,
    m.total_recipients,
    m.read_count,
    m.click_count,
    CASE 
        WHEN m.total_recipients > 0 
        THEN ROUND((m.read_count::DECIMAL / m.total_recipients) * 100, 2)
        ELSE 0 
    END as read_rate,
    m.creator_id,
    m.scheduled_at,
    m.created_at,
    m.updated_at
FROM y_mailboxes m
WHERE m.deleted_at IS NULL;

-- 會員訊息視圖 (對應 ListUserMessages API)  
CREATE VIEW v_user_messages AS
SELECT 
    mr.id,
    mr.mailbox_id,
    mr.user_id,
    m.title,
    m.content,
    m.type,
    m.attachment_url,
    mr.status,
    mr.sent_at,
    mr.read_at,
    mr.clicked_at
FROM y_mailbox_recipients mr
INNER JOIN y_mailboxes m ON mr.mailbox_id = m.id
WHERE mr.deleted_at IS NULL 
AND m.deleted_at IS NULL
AND mr.status != 3; -- 排除已刪除的訊息

-- ==========================================
-- 資料表註解說明
-- ==========================================

COMMENT ON TABLE y_mailboxes IS '站內信主表 - 存儲訊息基本資訊、發送設定、統計冗餘欄位';
COMMENT ON COLUMN y_mailboxes.type IS '訊息類型: 0=未指定, 1=系統公告, 2=活動通知, 3=安全通知, 4=一般訊息';
COMMENT ON COLUMN y_mailboxes.status IS '訊息狀態: 0=未指定, 1=草稿, 2=發送中, 3=已發送, 4=停用';
COMMENT ON COLUMN y_mailboxes.recipient_type IS '收件對象類型: 0=未指定, 1=單一會員, 2=群組, 3=標籤, 4=等級, 5=條件篩選';
COMMENT ON COLUMN y_mailboxes.recipient_config IS '收件對象配置，JSON格式，根據recipient_type存儲不同配置';
COMMENT ON COLUMN y_mailboxes.scheduled_at IS '預約發送時間，NULL表示立即發送';
COMMENT ON COLUMN y_mailboxes.total_recipients IS '總發送人數，冗餘欄位用於快速查詢';
COMMENT ON COLUMN y_mailboxes.read_count IS '已讀人數，冗餘欄位用於快速計算已讀率';
COMMENT ON COLUMN y_mailboxes.click_count IS '點擊人數，冗餘欄位用於快速計算點擊率';

COMMENT ON TABLE y_mailbox_recipients IS '收件記錄表 - 追蹤每個會員的收件狀態、閱讀時間、點擊記錄';
COMMENT ON COLUMN y_mailbox_recipients.status IS '收件狀態: 0=未指定, 1=未讀, 2=已讀, 3=已刪除';
COMMENT ON COLUMN y_mailbox_recipients.sent_at IS '實際發送時間，SendMailbox API執行時設定';
COMMENT ON COLUMN y_mailbox_recipients.read_at IS '首次閱讀時間，MarkAsRead API觸發時設定';
COMMENT ON COLUMN y_mailbox_recipients.clicked_at IS '首次點擊附加連結時間';
COMMENT ON COLUMN y_mailbox_recipients.deleted_at_user IS '會員刪除時間，與系統deleted_at區分';

COMMENT ON TABLE y_mailbox_conditions IS '條件設定表 - 存儲複雜的篩選條件，支援AND/OR邏輯組合';
COMMENT ON COLUMN y_mailbox_conditions.condition_type IS '條件類型: 1-20=基本屬性(帳號/VIP等級等), 21-40=帳務(餘額/儲值等), 41-60=活動, 61-80=風險, 81-100=通知偏好';
COMMENT ON COLUMN y_mailbox_conditions.condition_operator IS '運算子: 1=等於, 2=不等於, 3=大於, 4=大於等於, 5=小於, 6=小於等於, 7=模糊搜尋, 8=包含, 9=不包含, 10=區間, 11=為空, 12=不為空';
COMMENT ON COLUMN y_mailbox_conditions.condition_value IS '條件值，字串格式，可存JSON表示複雜值如日期區間';
COMMENT ON COLUMN y_mailbox_conditions.logic IS '邏輯關係: 1=AND, 2=OR，表示與下一個條件的關係';
COMMENT ON COLUMN y_mailbox_conditions.priority IS '條件執行優先順序，數值越小優先級越高';

COMMENT ON TABLE y_mailbox_stats IS '統計資料表 - 詳細的發送和閱讀統計，用於報表分析';
COMMENT ON COLUMN y_mailbox_stats.read_rate IS '已讀率百分比，保留兩位小數';
COMMENT ON COLUMN y_mailbox_stats.click_rate IS '點擊率百分比，保留兩位小數'; 
COMMENT ON COLUMN y_mailbox_stats.delete_rate IS '刪除率百分比，保留兩位小數';
COMMENT ON COLUMN y_mailbox_stats.send_duration IS '發送耗時，單位：秒';

COMMENT ON TABLE y_mailbox_logs IS '操作日誌表 - 記錄所有管理操作，用於審計追蹤';
COMMENT ON COLUMN y_mailbox_logs.action IS '操作類型: 1=建立, 2=修改, 3=刪除, 4=發送, 5=停止發送, 6=複製, 7=預覽, 8=匯出';
COMMENT ON COLUMN y_mailbox_logs.content IS '操作內容詳情，JSON格式存儲請求參數和重要資訊';
COMMENT ON COLUMN y_mailbox_logs.ip_address IS '操作來源IP地址，支援IPv4和IPv6格式';
COMMENT ON COLUMN y_mailbox_logs.success IS '操作是否成功，false時查看error_message瞭解失敗原因';