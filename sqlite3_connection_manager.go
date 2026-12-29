package sqlite3_storage

import (
	"database/sql"
	"fmt"
	"strings"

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

// dsnParams 是并发相关的默认参数，追加到调用方给的路径上。
//
//   - _journal_mode=WAL：允许读写并发，是 SQLite 被多进程/多协程同时用的前提；
//   - _busy_timeout=5000：写锁竞争时等待而不是立刻返回 SQLITE_BUSY。
//     这一条**必须**有：mattn/go-sqlite3 默认给 5000，而 modernc.org/sqlite
//     默认是 0，同一个 DSN 换驱动就从"排队等"退化成"立刻失败"——本地后端
//     语义用例在 modernc 下整片报 "database is locked (5)" 就是这么来的。
//     CLI/发行二进制走的正是 modernc（CGO_ENABLED=0），所以这不是测试问题；
//   - _synchronous=FULL：崩溃后已提交的事务不丢，锁记录比性能重要；
//   - _txlock=immediate：BEGIN 立即取写锁，避免"读升级写"死锁。
//
// 全部参数都是两个驱动都认的写法。分隔符必须是 "&"：写成 "("（sqlite3 原生
// URI 语法，同时驱动并不解析）会让参数被静默忽略，表现为高并发下随机
// "database is locked"。
const dsnParams = "_journal_mode=WAL&_busy_timeout=5000&_synchronous=FULL&_txlock=immediate"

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
	db, err := sql.Open(DriverName, withDSNParams(dbPath))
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

// withDSNParams 把并发参数追加到 dbPath 上。
//
// 调用方已经写了自己想要的参数时原样保留、只补充缺失的键，避免覆盖用户
// 显式配置（例如把 busy_timeout 调长）。空路径、":memory:" 与普通文件路径
// 都按 "路径?参数" 拼接，两个驱动都能正确解析；路径里已经有 '?' 时用 '&' 追加。
func withDSNParams(dbPath string) string {
	if dbPath == "" {
		return dbPath
	}
	pos := strings.IndexRune(dbPath, '?')
	if pos >= 0 {
		query := dbPath[pos+1:]
		missing := make([]string, 0, 4)
		for _, kv := range strings.Split(dsnParams, "&") {
			key := kv[:strings.IndexRune(kv, '=')]
			if !hasQueryKey(query, key) {
				missing = append(missing, kv)
			}
		}
		if len(missing) == 0 {
			return dbPath
		}
		return dbPath + "&" + strings.Join(missing, "&")
	}
	return dbPath + "?" + dsnParams
}

// hasQueryKey 判断查询串里是否已经出现该键（只看 "&key=" 与开头 "key="）。
func hasQueryKey(query, key string) bool {
	for _, kv := range strings.Split(query, "&") {
		if i := strings.IndexRune(kv, '='); i >= 0 && strings.EqualFold(kv[:i], key) {
			return true
		}
	}
	return false
}

const SqliteConnectionManagerName = "sqlite-connection-manager"

func (x *Sqlite3ConnectionManager) Name() string {
	return SqliteConnectionManagerName
}
