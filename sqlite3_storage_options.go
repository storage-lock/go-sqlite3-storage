package sqlite3_storage

import (
	"database/sql"
	"github.com/storage-lock/go-storage"
)

type Sqlite3StorageOptions struct {
	ConnectionManager storage.ConnectionManager[*sql.DB]
	TableName         string

	// TimeProvider 可选的外部时间源。
	//
	// 默认走 SQLite 的 STRFTIME('%s','now')，即数据库文件所在机器/进程的时间，
	// 秒级精度。以下场景应注入外部时间源（如 go-ntp-time-provider）：
	//   - 多个节点各自持有本地 sqlite 文件（单机多进程除外）时，需要统一时间口径
	//   - 需要亚秒精度（秒级时间在 LeaseExpireAfter 只有几秒时会明显抖动）
	TimeProvider storage.TimeProvider
}

func NewSqlite3StorageOptions() *Sqlite3StorageOptions {
	return &Sqlite3StorageOptions{
		TableName: storage.DefaultStorageTableName,
	}
}

func (x *Sqlite3StorageOptions) SetConnectionManager(connectionManager storage.ConnectionManager[*sql.DB]) *Sqlite3StorageOptions {
	x.ConnectionManager = connectionManager
	return x
}

func (x *Sqlite3StorageOptions) SetTableName(tableName string) *Sqlite3StorageOptions {
	x.TableName = tableName
	return x
}

// SetTimeProvider 注入外部时间源，见字段 TimeProvider 的说明。
// 传 nil 表示回退到 SQLite 自身时间。
func (x *Sqlite3StorageOptions) SetTimeProvider(timeProvider storage.TimeProvider) *Sqlite3StorageOptions {
	x.TimeProvider = timeProvider
	return x
}
