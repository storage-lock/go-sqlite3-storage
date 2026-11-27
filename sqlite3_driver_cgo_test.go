//go:build cgo

package sqlite3_storage

// 测试用驱动：mattn/go-sqlite3 需要 CGO，因此单独放一个带 build tag 的文件。
// CGO_ENABLED=0 环境下不编译本文件，构建仍然通过（对应发行二进制场景）。
import _ "github.com/mattn/go-sqlite3"
