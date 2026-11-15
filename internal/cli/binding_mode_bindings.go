//go:build bindings

package cli

// Wails 的 `wails generate module` 会用 -tags bindings 编译并运行一个临时 exe，
// 只为反射 App 的方法集生成 TypeScript 绑定，并不启动界面、也不需要数据。
const bindingMode = true
