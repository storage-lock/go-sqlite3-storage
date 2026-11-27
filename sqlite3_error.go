package sqlite3_storage

// 主键冲突的识别**不能依赖具体驱动类型**。
//
// 这里刻意不 import mattn/go-sqlite3：
//   - 它需要 CGO，一旦 import 整个包就无法在 CGO_ENABLED=0 下编译，
//     发行版（goreleaser 交叉编译）会直接失败；
//   - 同一个库还要能配合纯 Go 驱动（modernc.org/sqlite）使用，
//     那套驱动返回的是自己的错误类型。
//
// 两条路都能识别的做法是接口断言：按**方法**而不是按类型判断。
// mattn/go-sqlite3 的 Error.Code 与 modernc 的错误都暴露 SQLite 扩展错误码，
// 而"主键冲突"对应的 SQLite 错误码是 1555（SQLITE_CONSTRAINT_PRIMARYKEY）
// 与 2067（SQLITE_CONSTRAINT_UNIQUE）。

import (
	"errors"
	"strings"
)

const (
	sqliteConstraintPrimaryKey = 1555
	sqliteConstraintUnique     = 2067
	sqlitePrimaryKeyErrCode    = 19 // SQLITE_CONSTRAINT（原始码，部分驱动只给这个）
)

// coder 是各家 SQLite 驱动错误类型共有的形状：给出扩展错误码。
//
// mattn/go-sqlite3 的 `Error` 有 `Code` 字段而不是方法，modernc 的
// `sqlite.Error` 同样有 Code() 方法。两者取交集做不到，所以这里
// 走"能取到错误码就判断，取不到再退回到文案判断"。
type coder interface {
	Code() int
}

// isConstraintViolation 判断错误是否为主键/唯一约束冲突。
//
// 这是分布式锁在 sqlite3 上的关键语义：并发创建时后到者撞主键，
// 必须映射成 ErrLockAlreadyExists（可重试），否则上层会把"锁已存在"
// 当成随机存储错误直接失败。
func isConstraintViolation(err error) bool {
	if err == nil {
		return false
	}
	// 1) 有 Code() 方法的驱动（modernc 等）
	var c coder
	if errors.As(err, &c) {
		switch c.Code() {
		case sqliteConstraintPrimaryKey, sqliteConstraintUnique, sqlitePrimaryKeyErrCode:
			return true
		}
	}
	// 2) 退回到文案匹配。覆盖 mattn（Error() 形如
	//    "UNIQUE constraint failed: ..." / "constraint failed"）
	//    以及被包装过的错误。
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unique constraint failed"),
		strings.Contains(msg, "primary key constraint failed"),
		strings.Contains(msg, "constraint failed"):
		return true
	}
	return false
}
