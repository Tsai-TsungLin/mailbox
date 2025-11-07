# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go microservice for mailbox/message management using Connect RPC, GORM, Redis, and PostgreSQL. The project follows a clean architecture pattern with clear separation between API definitions (proto), business logic (services), and data models.

## Commands

### Development Commands
```bash
# Start the service
go run main.go

# Start with auto-migration enabled
go run main.go --am

# Start with custom env file
go run main.go -e production.env

# Start with auto-migration and default data
go run main.go --am --default
```

### Database Commands
```bash
# Create database tables
go run main.go database migrate

# Create tables with default data
go run main.go database migrate --default
```

### Configuration Commands
```bash
# Generate configuration files
go run main.go config create env
go run main.go config create json
go run main.go config create yaml
go run main.go config create toml
```

### Testing Commands
```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./internal/utils/validator

# Run with coverage
go test -cover ./...

# Run example client
go run example/example.go
```

### Linting Commands
```bash
# Run golangci-lint (install first: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
golangci-lint run

# Auto-fix issues
golangci-lint run --fix
```

### Proto Commands
```bash
# Check proto files for lint issues
buf lint

# Generate Go code from proto files
buf generate

# Both commands should be run from the mailbox-proto directory
cd ../mailbox-proto
buf lint
buf generate
```

## Architecture

### Core Components

1. **Bootstrap (`internal/bootstrap/`)**: Application initialization and lifecycle management
   - `main.go`: Main bootstrap orchestration with graceful shutdown
   - `config.go`: Configuration loading from env/json/yaml/toml
   - `database.go`: PostgreSQL setup with GORM
   - `redis.go`: Redis connection management
   - `server.go`: HTTP server with Connect RPC handlers

2. **Services (`internal/service/`)**: Business logic implementation
   - Versioned services (e.g., `v1mailbox`)
   - Each service implements Connect RPC interfaces
   - Services receive database connections via dependency injection

3. **Models (`internal/model/`)**: Database entities with GORM
   - `mailbox.go`: Mailbox model with comprehensive fields and enums
   - All models implement `schema.Tabler` interface
   - Follow naming convention: `y_table_name` (configurable)

4. **Utils (`internal/utils/`)**: Shared utilities
   - `database/`: Database connection and configuration
   - `logger/`: Zap-based structured logging
   - `redis/`: Redis client management
   - `server/`: HTTP server utilities
   - `types/`: Custom types (IP whitelist, permissions)
   - `validator/`: Request validation utilities
   - `crypto/`: Password hashing and cryptographic utilities
   - `converter/`: Data type conversion utilities (proto to model, null types, pointers)

### Service Architecture

- **Protocol**: Connect RPC over HTTP/2 with Protocol Buffers
- **Validation**: Automatic request validation using buf.validate
- **Database**: PostgreSQL with GORM ORM
- **Caching**: Redis for session/cache management
- **Logging**: Structured logging with Zap
- **Configuration**: Multi-format config (env, json, yaml, toml) with Viper

### External Dependencies

- Proto definitions are imported from `../mailbox-proto` (sibling directory)
- The service expects `mailbox-proto` to be available locally via go.mod replace directive

## Development Workflow

### Adding New Services

1. Define API in proto files (in mailbox-proto repository)
2. Generate Go code: `buf generate` (in mailbox-proto)
3. Create service implementation in `internal/service/v{version}{service}/`
4. Register service handler in `internal/bootstrap/server.go`
5. Add any new models to `internal/model/utils.go` GetAll() function
6. Run database migration if needed

### Database Models

- All models must have: id, created_at, updated_at, deleted_at fields
- Use UUID as primary key type (`uuid.UUID`)
- Column names use snake_case
- Floating point numbers must use `decimal.Decimal` type
- Implement soft deletes with unique constraints that include `where:deleted_at IS NULL`

#### UUID Fields Requirements
- **All UUID fields MUST include `type:uuid` tag** for optimal PostgreSQL performance
- UUID primary keys should use UUID v7 for better database ordering
- Use BeforeCreate hook to initialize UUID v7: `m.ID, err = uuid.NewV7()`
- Example: `ID uuid.UUID \`gorm:"column:id;primarykey;type:uuid"\``

#### String Fields Requirements  
- **All string fields that may be searched MUST include `size` tag** for performance
- Set appropriate sizes based on expected data length:
  - Phone numbers: `size:20`
  - Email addresses: `size:100`  
  - Line/Telegram IDs: `size:50`
  - IP addresses: `size:45` (IPv6 support)
  - Names/nicknames: `size:100`
- Example: `Phone sql.NullString \`gorm:"column:phone;size:20;index:idx_users_phone"\``

#### Index Requirements
- **Fields used in WHERE clauses MUST have indexes** for query performance
- Include index name for better maintainability: `index:idx_table_field`
- Common searchable fields requiring indexes:
  - Foreign key UUIDs (user_id, sender_id, recipient_id, etc.)
  - Message status fields
  - IP addresses and audit fields
  - Message type and priority fields
- Unique constraints should include soft delete condition: `where:deleted_at IS NULL`

### Redis Configuration

- **Use default hybrid persistence mode** in Redis 4.0+ (do not use `--appendonly yes`)
- Hybrid mode combines RDB snapshots with AOF for optimal performance and data safety
- For development: no password required, for production: use `--requirepass`
- Docker configuration should avoid explicit `--appendonly yes` parameter

### Configuration Priority

Configuration is loaded in this order (highest to lowest):
1. System environment variables
2. `.env` file
3. `config.[json|yaml|toml]` file

### Testing

- Tests are located alongside source files with `_test.go` suffix
- Current test coverage includes: config, logger, types (IP whitelist, permissions), validator, crypto, converter
- Integration tests can be run using the example client in `example/`

## Code Standards

- Method comments must start with the method name
- Public methods require comments
- Long comments: max 70 English chars or 40 Chinese chars per line
- Parameter documentation uses `\t` prefix with empty second line
- Enum values have inline comments (after the value)
- Error types should be in dedicated `error.go` files per package
- Chain calls exceeding 3 levels should be broken into multiple lines

## Security Standards

### Password Handling
- **Always use `crypto.HashPassword()`** for password encryption in services
- **Never store plain text passwords** in database
- **Hash passwords server-side** using SHA-256 (via crypto package)
- **Use `crypto.VerifyPassword()`** for password verification
- **Proto accepts plain text passwords** which are encrypted in service layer

Example usage:
```go
// In service layer
passwordHash := crypto.HashPassword(req.Password)
mailbox.PasswordSHA256 = passwordHash

// For verification
isValid := crypto.VerifyPassword(plainPassword, storedHash)
```

## API Testing

### Connect RPC Endpoints

All API endpoints use HTTP POST with JSON payload to: `http://localhost:8080/mailbox.v1.MailboxService/{MethodName}`

### curl Test Commands

#### Hello - 測試連接
```bash
curl -X POST http://localhost:8080/mailbox.v1.MailboxService/Hello \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test"
  }'
```

#### UseValidator - 測試驗證器
```bash
curl -X POST http://localhost:8080/mailbox.v1.MailboxService/UseValidator \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test",
    "age": 25
  }'
```

### Proto Enum Values

目前使用基本模板的proto定義，等待進一步的站內信功能規格說明。

## 專案狀態與近期更新

### 最新完成項目 (2025-11-06)

#### 核心功能建立
1. **專案模板複製**: 從template專案成功複製並重命名為mailbox
2. **Proto重新配置**: 更新所有proto路徑和服務名稱為mailbox相關
3. **UUID v7 實現**: 承襲account專案的UUID v7最佳實踐
4. **密碼加密工具**: 建立crypto工具包，支援SHA-256密碼處理
5. **資料轉換工具**: 建立converter工具包，處理proto到model的轉換
6. **測試覆蓋**: 為crypto和converter添加完整測試

#### 程式碼品質
- **模板清理**: 成功移除所有template相關引用
- **架構一致性**: 保持與account專案相同的架構模式
- **依賴管理**: 正確配置go.mod和replace指令

### Crypto 工具包

專案包含密碼處理工具包 (`internal/utils/crypto/`)：

#### 主要功能
- `HashPassword(password string) string`: 使用 SHA-256 對密碼進行雜湊
- `VerifyPassword(password, hash string) bool`: 驗證密碼是否與雜湊值匹配

### Converter 工具包

專案包含資料轉換工具包 (`internal/utils/converter/`)，提供 proto 和 model 之間的轉換功能：

#### 主要功能
- `ToNullString(*string) sql.NullString`: 字串指針轉換為 NullString
- `ToNullInt16(*int32) sql.NullInt16`: Int32 指針轉換為 NullInt16
- `ToNullUUID(*string) uuid.NullUUID`: UUID 字串轉換為 NullUUID
- `ToNullTimeFromString(*string) sql.NullTime`: 日期字串轉換為 NullTime
- `ToNullInt16FromEnum[T ~int32](*T) sql.NullInt16`: 枚舉轉換為 NullInt16
- `StringPtr(string) *string`: 字串轉換為指針

#### Crypto 使用方式
```go
import "git.elitepro.ltd/micro-services/mailbox/internal/utils/crypto"

// 在服務層加密密碼
passwordHash := crypto.HashPassword(req.Password)
mailbox.PasswordSHA256 = passwordHash

// 驗證密碼
isValid := crypto.VerifyPassword(plainPassword, storedHash)
```

#### Converter 使用方式
```go
import "git.elitepro.ltd/micro-services/mailbox/internal/utils/converter"

// 轉換 proto 欄位到 model
mailbox.Title = converter.ToNullString(req.Title)
mailbox.Content = converter.ToNullString(req.Content)
mailbox.SenderID = converter.ToNullUUID(req.SenderId)

// 建立字串指針
message := converter.StringPtr("訊息已發送")
```

#### 安全特性
- 所有密碼在服務端進行 SHA-256 雜湊處理
- proto 接收明文密碼，在服務層自動加密
- 支援密碼驗證和匹配檢查
- 完整的測試覆蓋，包括邊界情況

### 程式碼格式化

#### gofumpt 使用說明
```bash
# 安裝 gofumpt
GO111MODULE=on go install mvdan.cc/gofumpt@latest

# 格式化單個檔案
gofumpt -w filename.go

# 格式化整個專案
gofumpt -w .

# 檢查格式但不修改
gofumpt -d .
```

gofumpt 是 Go 官方 `go fmt` 的增強版本，提供更嚴格的格式化規則，確保程式碼風格一致性。

### 開發建議

#### 站內信功能開發準備
- 模板專案已準備就緒，等待具體站內信功能規格
- 建議參考 Redmine issue #16 的詳細需求
- Proto定義需要根據站內信功能需求重新設計
- 模型設計應考慮：發送者、接收者、訊息內容、狀態、優先級等欄位

#### 資料庫最佳實踐
1. **UUID 欄位必須包含 `type:uuid` 標籤** 以獲得最佳 PostgreSQL 效能
2. **可搜尋字串欄位必須包含 `size` 標籤** 以避免效能問題
3. **常用搜尋欄位必須建立索引** 以提升查詢效能
4. **使用 UUID v7** 而非 UUID v4 以獲得更好的資料庫排序

#### Redis 配置建議
- 使用 Redis 4.0+ 的預設混合持久化模式
- 避免使用 `--appendonly yes` 參數
- 混合模式結合 RDB 快照和 AOF 以獲得最佳效能和資料安全性

#### 下一步開發建議
1. 等待站內信功能詳細規格說明
2. 根據需求重新設計proto定義
3. 建立相應的資料庫模型
4. 實現核心業務邏輯
5. 添加適當的測試覆蓋