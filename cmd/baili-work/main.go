// Command baili-work 是百里觅码工作台桌面应用的命令行入口。
//
// 说明：Wails v2 的 CLI 要求项目根目录存在 main 包（见根目录 main.go），
// 此处按 golang-standards/project-layout 约定再提供一个等价入口，
// 两者都只是 internal/cli.Main() 的薄封装，实际实现只有一份。
package main

import "github.com/yezihack/baili-work/internal/cli"

func main() {
	cli.Main()
}
