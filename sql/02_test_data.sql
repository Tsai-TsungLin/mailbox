-- ==========================================
-- 站內信系統測試數據
-- 用途: 展示實際使用案例和API調用效果
-- ==========================================

-- ==========================================
-- 1. 基本測試數據
-- ==========================================

-- 插入測試站內信 (對應 CreateMailbox API)
INSERT INTO y_mailboxes (
    id, title, content, type, status, recipient_type, recipient_config,
    attachment_url, creator_id, notes, total_recipients, read_count, click_count
) VALUES 
-- 系統公告 - 全體會員
('01234567-89ab-cdef-0123-456789abcdef', 
 '【系統維護通知】預計維護時間', 
 '<h2>系統維護通知</h2><p>系統將於 <strong>2025年11月10日 02:00-04:00</strong> 進行維護</p><p>期間可能影響部分功能使用，造成不便敬請見諒。</p>', 
 1, 3, 2, 
 '{"group_type":"all_users"}',
 'https://example.com/maintenance-info', 
 'admin-001', 
 '緊急維護通知，需推送給所有會員',
 8705, 3421, 234),

-- 活動通知 - VIP會員
('11234567-89ab-cdef-0123-456789abcdef',
 '【週末優惠活動開跑】限時加碼送', 
 '<h2>🎉 週末狂歡活動</h2><p>活動時間：2025/11/08-11/10</p><ul><li>首儲加倍送</li><li>每日簽到送紅包</li><li>VIP專屬禮品</li></ul><p>點擊查看詳情 ⬇️</p>',
 2, 3, 4,
 '{"vip_level_min":3,"vip_level_max":10}',
 'https://example.com/weekend-promo',
 'marketing01',
 'VIP專屬活動推廣',
 1408, 1208, 856),

-- 安全通知 - 條件發送
('21234567-89ab-cdef-0123-456789abcdef',
 '【安全提醒】檢測到異常登入',
 '<h2>🔒 安全提醒</h2><p>我們檢測到您的帳號在 <strong>未知裝置</strong> 上有登入記錄</p><p>如非本人操作，請立即：</p><ol><li>修改密碼</li><li>檢查帳戶安全</li><li>聯繫客服</li></ol>',
 3, 3, 5,
 '{"conditions":[{"type":8,"operator":5,"value":"7"},{"type":62,"operator":2,"value":"true"}]}',
 'https://example.com/security-check',
 'sys_admin',
 '7天內未登入且非黑名單用戶的安全提醒',
 2156, 1823, 1456),

-- 草稿狀態 - 一般訊息  
('31234567-89ab-cdef-0123-456789abcdef',
 '【客服回覆】您的問題已處理完成',
 '<p>親愛的會員您好，</p><p>您於 2025/11/05 提交的問題已處理完成。</p><p>處理結果：問題已解決</p><p>如有其他疑問歡迎隨時聯繫我們。</p>',
 4, 1, 1,
 '{"user_ids":["user-889"]}',
 NULL,
 'support01', 
 '個別客服回覆，待確認後發送',
 0, 0, 0);

-- 插入條件設定 (對應安全通知的條件發送)
INSERT INTO y_mailbox_conditions (
    mailbox_id, condition_type, condition_operator, condition_value, logic, priority, description
) VALUES 
-- 條件1: 最後登入時間 < 7天前
('21234567-89ab-cdef-0123-456789abcdef', 8, 5, '7', 1, 1, '7天內未登入'),
-- 條件2: AND 非黑名單用戶  
('21234567-89ab-cdef-0123-456789abcdef', 62, 2, 'true', 1, 2, '且非黑名單用戶');

-- ==========================================
-- 2. 收件記錄測試數據 (展示不同狀態)
-- ==========================================

-- 系統公告的收件記錄 (模擬大量發送)
INSERT INTO y_mailbox_recipients (
    mailbox_id, user_id, status, sent_at, read_at, clicked_at
) VALUES 
-- 已讀用戶
('01234567-89ab-cdef-0123-456789abcdef', 'user-001', 2, '2025-11-06 14:00:00+08', '2025-11-06 14:05:23+08', NULL),
('01234567-89ab-cdef-0123-456789abcdef', 'user-002', 2, '2025-11-06 14:00:00+08', '2025-11-06 14:12:45+08', '2025-11-06 14:13:01+08'),
('01234567-89ab-cdef-0123-456789abcdef', 'user-003', 2, '2025-11-06 14:00:00+08', '2025-11-06 14:25:12+08', NULL),

-- 未讀用戶
('01234567-89ab-cdef-0123-456789abcdef', 'user-004', 1, '2025-11-06 14:00:00+08', NULL, NULL),
('01234567-89ab-cdef-0123-456789abcdef', 'user-005', 1, '2025-11-06 14:00:00+08', NULL, NULL),

-- 已刪除用戶
('01234567-89ab-cdef-0123-456789abcdef', 'user-006', 3, '2025-11-06 14:00:00+08', '2025-11-06 14:08:15+08', NULL);

-- VIP活動通知的收件記錄
INSERT INTO y_mailbox_recipients (
    mailbox_id, user_id, status, sent_at, read_at, clicked_at
) VALUES 
-- 高參與度VIP用戶
('11234567-89ab-cdef-0123-456789abcdef', 'vip-001', 2, '2025-11-06 09:30:00+08', '2025-11-06 09:32:15+08', '2025-11-06 09:35:20+08'),
('11234567-89ab-cdef-0123-456789abcdef', 'vip-002', 2, '2025-11-06 09:30:00+08', '2025-11-06 10:15:30+08', '2025-11-06 10:16:45+08'),
('11234567-89ab-cdef-0123-456789abcdef', 'vip-003', 2, '2025-11-06 09:30:00+08', '2025-11-06 11:22:10+08', NULL),

-- 未讀VIP用戶
('11234567-89ab-cdef-0123-456789abcdef', 'vip-004', 1, '2025-11-06 09:30:00+08', NULL, NULL);

-- ==========================================
-- 3. 統計數據 (對應 GetMailboxStats API)
-- ==========================================

INSERT INTO y_mailbox_stats (
    mailbox_id, total_recipients, sent_count, failed_count,
    read_count, read_rate, first_read_at, last_read_at,
    click_count, click_rate, first_click_at, last_click_at,
    delete_count, delete_rate,
    send_start_at, send_complete_at, send_duration
) VALUES 
-- 系統公告統計
('01234567-89ab-cdef-0123-456789abcdef', 
 8705, 8705, 0,  -- 全部成功發送
 3421, 39.29,    -- 已讀率 39.29%
 '2025-11-06 14:02:15+08', '2025-11-06 18:45:32+08',
 234, 2.69,      -- 點擊率 2.69%  
 '2025-11-06 14:13:01+08', '2025-11-06 17:22:18+08',
 145, 1.67,      -- 刪除率 1.67%
 '2025-11-06 14:00:00+08', '2025-11-06 14:03:45+08', 225),

-- VIP活動統計  
('11234567-89ab-cdef-0123-456789abcdef',
 1408, 1408, 0,
 1208, 85.80,    -- VIP用戶高參與度
 '2025-11-06 09:32:15+08', '2025-11-06 16:12:08+08', 
 856, 60.80,     -- 高點擊率
 '2025-11-06 09:35:20+08', '2025-11-06 15:45:55+08',
 23, 1.63,
 '2025-11-06 09:30:00+08', '2025-11-06 09:32:30+08', 150),

-- 安全通知統計
('21234567-89ab-cdef-0123-456789abcdef',
 2156, 2156, 0,
 1823, 84.56,    -- 安全通知高關注度
 '2025-11-06 10:05:42+08', '2025-11-06 19:33:21+08',
 1456, 67.56,    -- 高點擊率 (用戶關心安全)
 '2025-11-06 10:08:15+08', '2025-11-06 18:55:44+08',
 98, 4.54,
 '2025-11-06 10:00:00+08', '2025-11-06 10:05:20+08', 320);

-- ==========================================
-- 4. 操作日誌 (展示管理員操作記錄)
-- ==========================================

INSERT INTO y_mailbox_logs (
    mailbox_id, operator_id, action, description, content, 
    ip_address, user_agent, success, error_message
) VALUES 
-- 創建站內信
('01234567-89ab-cdef-0123-456789abcdef', 'admin-001', 1, 
 '創建系統維護通知', 
 '{"title":"系統維護通知","type":1,"recipient_type":2}',
 '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
 true, NULL),

-- 發送站內信  
('01234567-89ab-cdef-0123-456789abcdef', 'admin-001', 4,
 '發送系統維護通知給全體會員',
 '{"recipient_count":8705,"estimated_time":"3分45秒"}',
 '192.168.1.100', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
 true, NULL),

-- 創建VIP活動
('11234567-89ab-cdef-0123-456789abcdef', 'marketing01', 1,
 '創建週末優惠活動通知',
 '{"title":"週末優惠活動","type":2,"target":"VIP會員"}',
 '10.0.1.50', 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36',
 true, NULL),

-- 預覽收件人
('21234567-89ab-cdef-0123-456789abcdef', 'sys_admin', 7,
 '預覽安全通知條件篩選結果', 
 '{"conditions":2,"preview_count":2156}',
 '172.16.0.10', 'Mozilla/5.0 (Linux; X11; Ubuntu) AppleWebKit/537.36',
 true, NULL),

-- 失敗操作示例
(NULL, 'marketing02', 8,
 '嘗試匯出站內信發送報表',
 '{"export_type":"monthly","date_range":"2025-10"}',
 '192.168.1.105', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
 false, '權限不足：缺少Export權限');

-- ==========================================
-- 5. 測試查詢範例 (模擬API調用)
-- ==========================================

-- 查詢範例1: ListMailboxes API (分頁查詢)
/*
SELECT 
    id, title, type, status, total_recipients, read_count, click_count,
    ROUND((read_count::DECIMAL/NULLIF(total_recipients,0))*100, 2) as read_rate,
    creator_id, created_at
FROM y_mailboxes 
WHERE deleted_at IS NULL 
  AND type = 1  -- 只看系統公告
ORDER BY created_at DESC 
LIMIT 10 OFFSET 0;
*/

-- 查詢範例2: ListUserMessages API (會員收件箱)  
/*
SELECT 
    mr.id, mr.mailbox_id, m.title, m.type, mr.status,
    mr.sent_at, mr.read_at, m.attachment_url
FROM y_mailbox_recipients mr
INNER JOIN y_mailboxes m ON mr.mailbox_id = m.id
WHERE mr.user_id = 'user-001'
  AND mr.deleted_at IS NULL 
  AND mr.status != 3  -- 排除已刪除
ORDER BY mr.sent_at DESC
LIMIT 20;
*/

-- 查詢範例3: 統計dashboard (管理端總覽)
/*
SELECT 
    COUNT(*) as total_messages,
    COUNT(CASE WHEN status = 3 THEN 1 END) as sent_messages,
    COUNT(CASE WHEN status = 1 THEN 1 END) as draft_messages,
    SUM(total_recipients) as total_sent,
    SUM(read_count) as total_reads,
    ROUND(AVG(read_count::DECIMAL/NULLIF(total_recipients,0))*100, 2) as avg_read_rate
FROM y_mailboxes 
WHERE deleted_at IS NULL 
  AND created_at >= CURRENT_DATE - INTERVAL '30 days';
*/

-- 查詢範例4: 會員未讀數量 (用於紅點提示)
/*
SELECT COUNT(*) as unread_count
FROM y_mailbox_recipients 
WHERE user_id = 'user-001' 
  AND status = 1 
  AND deleted_at IS NULL;
*/

COMMENT ON TABLE y_mailboxes IS '測試數據: 包含系統公告、VIP活動、安全通知等不同類型站內信';
COMMENT ON TABLE y_mailbox_recipients IS '測試數據: 展示已讀、未讀、已刪除等不同收件狀態';
COMMENT ON TABLE y_mailbox_stats IS '測試數據: 真實的發送統計、已讀率、點擊率數據';
COMMENT ON TABLE y_mailbox_logs IS '測試數據: 管理員操作記錄，包含成功和失敗案例';