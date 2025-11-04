# Git Commit

**commit 需要更據變更內容編寫 不可一次推送過多變更**

## Commit類型

- feat 新增
- fix 修復
- docs 文檔
- style 樣式(無功能修改)
- refactor 修改
- test 測試
- chore 雜務(包含依賴)
- revert 回退
- ci 流水線

## 欄位

\* 為必填

- \* Commit類型
- 變更範圍
- \* 變更摘要
- 詳細變更敘述
- 重大變更敘述
- 關閉ISSUS

## 格式

```
[Commit類型]([變更範圍]): [變更摘要]

[詳細變更敘述]

BREAKING CHANGE: [重大變更敘述]

Closes: #[issus id]
```