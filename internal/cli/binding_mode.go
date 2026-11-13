//go:build !bindings

package cli

// bindingMode 为 false 表示这是用户正常启动应用：DuckDB 不可用必须终止，
// 不能带着一个没有榜单数据的界面继续运行。
const bindingMode = false
