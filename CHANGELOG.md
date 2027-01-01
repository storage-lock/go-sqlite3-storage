# Changelog

## v0.2.5
_发布日期：2027-01-01_

- docs: `GetTime` 的"时区"疑问落成决策说明（`STRFTIME('%s')` 是绝对 Unix 秒，与位置无关；秒级粒度用 `SetTimeProvider` 规避）。

## v0.2.4
_发布日期：2027-01-01_

- feat: 实现可选接口 `storage.HealthCheckable`（`Health(ctx) error`），供 HTTP 服务的
  `/health` 做真实存储级探活（P1-4）。借一次连接执行 `SELECT 1` 验证文件数据库可读；连接管理器交回 nil 时返回错误而不是 panic。

## v0.2.3
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.2.2
_发布日期：2026-12-30_

### 修复

- **modernc（纯 Go）驱动下并发写入整片 `database is locked (SQLITE_BUSY)`**：
  连接管理器以前原样把 `dbPath` 交给驱动。mattn/go-sqlite3 默认 `busy_timeout=5000`，
  而 modernc.org/sqlite 默认 `0`——CLI 与发行二进制（`CGO_ENABLED=0`）走的正是
  modernc，于是多协程抢锁时的写入直接失败。
  现在 `NewSqlite3ConnectionManager` 自动在 DSN 上补齐并发必需参数
  （`_journal_mode=WAL`、`_busy_timeout=5000`、`_synchronous=FULL`、`_txlock=immediate`），
  已有同名参数一律保留不覆盖（大小写不敏感，重复调用幂等）。
  回归测试：`dsn_params_test.go`（字符串拼接单测 + 真实连接断言
  `PRAGMA busy_timeout=5000`、`PRAGMA journal_mode=wal` + 显式 20000 不被覆盖）。


## v0.2.0

### 修复

- **CGO_ENABLED=0 下无法编译**：`sqlite3_storage.go` 直接引用 `mattn/go-sqlite3`
  的 `sqlite3.Error`/`ErrConstraint` 判断主键冲突，导致任何不开启 CGO 的构建
  （发行版交叉编译、纯 Go 部署）直接编译失败。
  现在改为驱动无关的判定：优先看错误码接口，再退回 UNIQUE/PRIMARY KEY 文案匹配。
  主键冲突 → `ErrLockAlreadyExists` 的语义保持不变（这是 sqlite3 上
  "后来者等待/重试"的基础）。
- `NewSqlite3ConnectionManager` 不再忽略 `sql.Open` 的错误。无驱动时以前会构造出
  一个"看起来正常、一用就失败"的存储；现在在构造阶段就报错，并说明需要
  import mattn（需 CGO）或 modernc（纯 Go）。
- 测试与示例补上驱动导入（带 `//go:build cgo`），此前依赖了隐式注册。

## v0.0.3
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.2
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace
- 更新 go-sqlite3-storage
- feat: 实现 Capabilities() 方法

## v0.0.1
_发布日期：2023-08-08_

- 调整测试数据库路径
