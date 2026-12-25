package sqlite3_storage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// fixedTimeProvider 固定时间源，记录调用次数。
type zzT4FixedTimeProvider struct {
	value time.Time
	calls int
}

func (p *zzT4FixedTimeProvider) GetTime(ctx context.Context) (time.Time, error) {
	p.calls++
	return p.value, nil
}

// T4 回归：SQLite 与 SQL 基类一样默认只有秒级的数据库时间，且此前没有注入点，
// 无法在多机部署或需要亚秒精度时换用外部时间源。这里验证注入生效且不再查库。
func TestT4_Sqlite3Storage_TimeProviderPassthrough(t *testing.T) {
	injected := time.Date(2026, 12, 25, 10, 20, 30, 123456789, time.UTC)
	provider := &zzT4FixedTimeProvider{value: injected}

	connManager, err := NewSqlite3ConnectionManager(":memory:")
	assert.NoError(t, err)
	options := NewSqlite3StorageOptions().
		SetConnectionManager(connManager).
		SetTimeProvider(provider)

	s, err := NewSqlite3Storage(context.Background(), options)
	assert.NoError(t, err)
	defer func() { assert.NoError(t, s.Close(context.Background())) }()

	got, err := s.GetTime(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, provider.calls, "TimeProvider 未被调用：options 透传断了")
	assert.True(t, injected.Equal(got), "GetTime 应返回注入的固定时间，实际 %v", got)
}

// 未注入时仍回退到 SQLite 自身时间（STRFTIME），且误差在 2s 内。
func TestT4_Sqlite3Storage_TimeProviderNilFallsBackToDatabase(t *testing.T) {
	connManager, err := NewSqlite3ConnectionManager(":memory:")
	assert.NoError(t, err)
	s, err := NewSqlite3Storage(context.Background(), NewSqlite3StorageOptions().SetConnectionManager(connManager))
	assert.NoError(t, err)
	defer func() { assert.NoError(t, s.Close(context.Background())) }()

	got, err := s.GetTime(context.Background())
	assert.NoError(t, err)
	assert.WithinDuration(t, time.Now(), got, 2*time.Second)
}
