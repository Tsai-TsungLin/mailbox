# Mailbox Service

站內信微服務

[commit規範](commit.md)

## 初始化專案

clone 專案

```shell
git clone git@git.elitepro.ltd:micro-services/mailbox.git
```

安裝項目依賴

```shell
go mod download
```

生成設定文件

```shell
go run main.go config create [env|json|yaml|toml]
```

啟動項目

```shell
go run main.go
```

資料庫遷移(初始化資料表)

```shell
go run main.go database migrate
```

創建預設資料

```shell
go run main.go database migrate --default
```

## 設定檔

會優先讀取系統環境變量, 然後會讀取 `.env` 文件, 最後會讀取 `config.[json|yaml|toml]` 文件

權重 `config.[json|yaml|toml]` > `.env` > 系統環境變量

若有新增設定的需求, 需於字段配置 `mapstructure` 標籤

## 專案結構

```
├── cmd                 # 命令行工具
├── internal
│   ├── bootstrap       # 引導
│   ├── config          # 設定
│   ├── flags           # 命令行標誌
│   ├── model           # 資料庫模型
│   ├── service         # 服務
│   │   └── {name}      # 命名規則 `v${版本}${服務}`
│   └── utils           # 工具
│       ├── database    # 資料庫
│       ├── logger      # 日誌
│       ├── redis       # Redis
│       ├── server      # 伺服器
│       ├── types       # 簡易的類型
│       ├── validator   # 驗證器
│       └──{*}.go       # 通用方法
└── main.go             # 入口文件
```

`main.go` 只會調用命令行工具

命令行工具 只會調用 引導

## 規範

- 代碼
    1. 鏈式調用若超過三個調用需換行處理
    2. 若參數為枚舉值須定義 `type` 和 `const`
    3. 若 package 是會報錯的, 需統一於該包底下創建 `error.go` 文件放置錯誤類型
    4. 枚舉註解需寫於參數後方
    5. 字段, 方法註解需寫於前一行
    6. 公開方法都需要寫註解, 註解開頭須為方法名稱
    7. 方法註解若為長文, 每行長度英文不可超過70字, 中文40個字, 除專有名詞過長的情況
    8. 方法註解若為參數註解則每個參數開頭必須為 `\t`, 且第二行必須留空
- Model
    1. 新增模型後都需於 `GetAll` 方法中新增模型
    2. 所有字段都要明確標記 `column`
    3. `column` 命名採用 **蛇形** 方式
    4. 所有 Model 都必須實現 `schema.Tabler` 接口, 以及需有 id、created_at、updated_at、deleted_at 字段
    5. 若字段類型為浮點數, 類型必須使用 `decimal.Decimal`/`decimal.NullDecimal`, 且標籤必須定義 type 為 `numeric(20,8)`
       #實際參數依需求修改
    6. 若字段類型為 uuid.UUID 需要於 tag 中標記 `type:uuid`
    7. 若 uuid 有索引需使用 uuidV7 並在 BeforeCreate Hook 中初始化
    8. 若資料可能被`單獨`作為搜尋條件, 需要配置索引及size

### 註解範本

```go
package main

// Add 將兩數相加
func Add(a, b int) int {
	return a + b
}

// SetAccountPassword 設置帳戶密碼
//
//	account 帳戶
//	password 新密碼
func SetAccountPassword(account *model.Account, password string) {
	// TODO
}

// Status 狀態
type Status int

const (
	StatusOff Status = 0 // 關閉
	StatusOn  Status = 1 // 開啟
)

```

### Model範本

```go
package model

import (
	"gorm.io/gorm"
	"time"
)

type Account struct {
	ID uint `gorm:"column:id;primarykey"`

	Username string `gorm:"column:username;size:50;not null"`
	Password string `gorm:"column:password;size:70;not null"`

	CreatedAt time.Time      `gorm:"column:created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (a *Account) TableName() string {
	return "y_accounts"
}

```