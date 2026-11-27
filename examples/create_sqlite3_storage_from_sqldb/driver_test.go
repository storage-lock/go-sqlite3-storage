//go:build cgo

package main

// 示例需要 SQLite 驱动才能跑起来；mattn/go-sqlite3 依赖 CGO，
// 因此单独放一个带 build tag 的文件，CGO_ENABLED=0 时不参与编译。
import _ "github.com/mattn/go-sqlite3"
