package sqlite3_storage

import (
	"database/sql"
	"fmt"
	"github.com/storage-lock/go-storage"
)

// Sqlite3ConnectionManager 用于连接到sqlite3的数据库
type Sqlite3ConnectionManager struct {
	*storage.FixedSqlDBConnectionManager
}

var _ storage.ConnectionManager[*sql.DB] = &Sqlite3ConnectionManager{}

// DriverName 是本包默认使用的 SQLite 驱动名。
//
// 选 "sqlite3" 而不是更具体名字是为了兼容既有调用方：mattn/go-sqlite3
// 注册的就是这个名字，而现代替代品（modernc.org/sqlite）用同一名字注册，
// 两者可以互换，调用方的 DSN 不用改。
const DriverName = "sqlite3"

func NewSqlite3ConnectionManager(dbPath string) (*Sqlite3ConnectionManager, error) {
	// sql.Open 只校验驱动是否已注册并分配句柄（懒连接），不会真正打开文件。
	//
	// 这里**不能**忽略错误：用 CGO_ENABLED=0 构建发行的二进制里没有注册
	// 任何 "sqlite3" 驱动（mattn/go-sqlite3 需要 CGO），此前忽略错误会让
	// 用户拿到一个"看起来正常、一到真用就失败"的存储。现在把它提前到
	// 构造阶段，且错误文案直接告诉你缺什么。
	//
	// CLI 通过 `_ "modernc.org/sqlite"` 提供纯 Go 驱动；库使用者也可以
	// 自行 import 任一驱动。
	db, err := sql.Open(DriverName, dbPath)
	if err != nil {
		return nil, fmt.Errorf(
			"sqlite3: no usable driver registered for %q (%w); "+
				"import github.com/mattn/go-sqlite3 (needs CGO) or modernc.org/sqlite (pure Go)",
			DriverName, err)
	}

	return &Sqlite3ConnectionManager{
		FixedSqlDBConnectionManager: storage.NewFixedSqlDBConnectionManager(db),
	}, nil
}

const SqliteConnectionManagerName = "sqlite-connection-manager"

func (x *Sqlite3ConnectionManager) Name() string {
	return SqliteConnectionManagerName
}
