// Command baili-work 是百里觅码工作台桌面应用的 Wails 构建入口。
//
// 该文件保持极薄：Wails v2 的 CLI 以项目根目录作为编译目标，
// 因此根目录必须存在 main 包；命令实现统一放在 internal/cli。
package main

import (
	_ "embed"

	"github.com/yezihack/baili-work/internal/cli"
)

//go:embed build/appicon.png
var appIcon []byte

func main() {
	cli.SetAppIcon(appIcon)
	cli.Main()
}
