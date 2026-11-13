//go:build bindings

package cli

// Wails 的 `wails generate module` 会用 -tags bindings 编译并运行一个临时 exe，
// 只为反射 App 的方法集生成 TypeScript 绑定，并不启动界面、也不需要榜单数据。
// 此时跳过启动期的 DuckDB 强制检查：库可能正被开发实例独占，否则绑定生成会失败。
const bindingMode = true
