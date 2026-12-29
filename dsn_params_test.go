package sqlite3_storage

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWithDSNParams 覆盖 DSN 参数拼接：路径/内存库都要带上并发参数，
// 调用方已有的键不能被覆盖，重复调用不能重复追加。
func TestWithDSNParams(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: "", want: ""},
		{in: "test.db", want: "test.db?" + dsnParams},
		{in: ":memory:", want: ":memory:?" + dsnParams},
		{in: "file:/tmp/a db.db", want: "file:/tmp/a db.db?" + dsnParams},
		{in: "test.db?_busy_timeout=20000", want: "test.db?_busy_timeout=20000&_journal_mode=WAL&_synchronous=FULL&_txlock=immediate"},
		{in: "test.db?" + dsnParams, want: "test.db?" + dsnParams},
		{in: "test.db?mode=rwc", want: "test.db?mode=rwc&" + dsnParams},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, withDSNParams(c.in), "dsn %q", c.in)
		assert.Equal(t, c.want, withDSNParams(c.want), "第二次调用应幂等，dsn %q", c.in)
	}
}

// TestConnectionManagerAppliesBusyTimeout 用真实连接断言默认参数确实生效：
// 只拼字符串不够，驱动不认参就会静默忽略（这正是之前 sqlite3 本地后端
// 在 modernc 纯 Go 驱动下整片 "database is locked" 的原因）。
func TestConnectionManagerAppliesBusyTimeout(t *testing.T) {
	if !hasUsableDriver() {
		t.Skip("no sqlite3 driver registered (needs mattn with CGO or modernc)")
	}
	dir := t.TempDir()
	cm, err := NewSqlite3ConnectionManager(dir + "/busy.db3")
	require.NoError(t, err)
	defer func() { _ = cm.Shutdown(context.Background()) }()
	db, err := cm.Take(context.Background())
	require.NoError(t, err)

	var busy, journal string
	require.NoError(t, db.QueryRow("PRAGMA busy_timeout").Scan(&busy))
	require.NoError(t, db.QueryRow("PRAGMA journal_mode").Scan(&journal))
	assert.Equal(t, "5000", busy, "busy_timeout 必须由 DSN 设为 5000")
	assert.Equal(t, "wal", journal, "journal_mode 必须是 wal")
}

// TestConnectionManagerKeepsExplicitBusyTimeout 钉住"不覆盖调用方显式配置"。
func TestConnectionManagerKeepsExplicitBusyTimeout(t *testing.T) {
	if !hasUsableDriver() {
		t.Skip("no sqlite3 driver registered")
	}
	dir := t.TempDir()
	cm, err := NewSqlite3ConnectionManager(dir + "/explicit.db3?_busy_timeout=20000")
	require.NoError(t, err)
	defer func() { _ = cm.Shutdown(context.Background()) }()
	db, err := cm.Take(context.Background())
	require.NoError(t, err)
	var busy string
	require.NoError(t, db.QueryRow("PRAGMA busy_timeout").Scan(&busy))
	assert.Equal(t, "20000", busy)
}

// hasUsableDriver 判断 "sqlite3" 驱动是否已注册（mattn 带 CGO、或测试里注册的 modernc）。
func hasUsableDriver() bool {
	for _, name := range sql.Drivers() {
		if name == DriverName {
			return true
		}
	}
	return false
}
