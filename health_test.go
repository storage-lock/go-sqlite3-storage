package sqlite3_storage

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/storage-lock/go-storage"
)

// Health 是 v0.4.0 新接线的能力（P1-4）：借一次连接做 SELECT 1。
func TestSqlite3Storage_Health(t *testing.T) {
	cm, err := NewSqlite3ConnectionManager(":memory:")
	if err != nil {
		t.Fatalf("创建连接管理器失败: %v", err)
	}
	s, err := NewSqlite3Storage(context.Background(), NewSqlite3StorageOptions().SetConnectionManager(cm))
	if err != nil {
		t.Fatalf("创建 sqlite3 storage 失败: %v", err)
	}
	if err := s.Health(context.Background()); err != nil {
		t.Fatalf("正常 sqlite3 的 Health 应返回 nil，实际 %v", err)
	}
}

func TestSqlite3Storage_Health_ClosedDB(t *testing.T) {
	cm, err := NewSqlite3ConnectionManager(":memory:")
	if err != nil {
		t.Fatalf("创建连接管理器失败: %v", err)
	}
	s, err := NewSqlite3Storage(context.Background(), NewSqlite3StorageOptions().SetConnectionManager(cm))
	if err != nil {
		t.Fatalf("创建 sqlite3 storage 失败: %v", err)
	}
	// 关掉底层连接后再探：Health 必须报错，让探针把实例摘掉。
	db, err := s.options.ConnectionManager.Take(context.Background())
	if err != nil {
		t.Fatalf("Take 失败: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("关闭 db 失败: %v", err)
	}
	if err := s.Health(context.Background()); err == nil {
		t.Fatal("底层连接已关闭时 Health 应返回错误")
	}
}

func TestSqlite3Storage_Health_NilDB(t *testing.T) {
	// 连接管理器交回 nil db 时必须返回错误而不是 panic。
	s := &Sqlite3Storage{options: &Sqlite3StorageOptions{ConnectionManager: &healthNilDBManager{}}}
	if err := s.Health(context.Background()); err == nil {
		t.Fatal("交回 nil db 时 Health 应返回错误而不是 panic")
	}
}

func TestSqlite3Storage_Health_TakeError(t *testing.T) {
	s := &Sqlite3Storage{options: &Sqlite3StorageOptions{ConnectionManager: &healthTakeErrManager{}}}
	if err := s.Health(context.Background()); err == nil {
		t.Fatal("Take 失败时 Health 应把错误透出")
	}
}

// healthTakeErrManager 每次 Take 都失败，用来验证 Health 的错误传播。
type healthTakeErrManager struct{}

func (m *healthTakeErrManager) Name() string { return "health-take-err-manager" }
func (m *healthTakeErrManager) Take(ctx context.Context) (*sql.DB, error) {
	return nil, errors.New("probe take failed")
}
func (m *healthTakeErrManager) Return(ctx context.Context, c *sql.DB) error { return nil }
func (m *healthTakeErrManager) Shutdown(ctx context.Context) error          { return nil }

var _ storage.ConnectionManager[*sql.DB] = &healthTakeErrManager{}

// healthNilDBManager 模拟违背契约的连接管理器：Take 成功但交回 nil。
type healthNilDBManager struct{}

func (m *healthNilDBManager) Name() string                          { return "health-nil-db-manager" }
func (m *healthNilDBManager) Take(context.Context) (*sql.DB, error) { return nil, nil }
func (m *healthNilDBManager) Return(context.Context, *sql.DB) error { return nil }
func (m *healthNilDBManager) Shutdown(context.Context) error        { return nil }

var _ storage.ConnectionManager[*sql.DB] = &healthNilDBManager{}
