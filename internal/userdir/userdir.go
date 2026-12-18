// Package userdir 定义工作台「用户数据目录」的单一真相源。
//
// 设计背景：Wails 打包后的 GUI 程序双击启动时，os.Getwd() 是安装目录
// （典型为 C:\Program Files\...），普通用户对该目录没有写权限。因此数据库、
// 配置、进程名缓存、日志等所有可变数据都必须落在当前用户自己的目录下，
// 统一放在 ~/.bailiwork（Windows 下为 %USERPROFILE%\.bailiwork）。
//
// 本包只负责「路径是什么」与「目录是否存在」，不读写业务数据；
// 具体加载/保存由 config、logging、app 等包各自负责，避免职责交叉。
package userdir

import (
	"os"
	"path/filepath"
)

// DirName 用户数据目录名（位于当前用户主目录下）。
const DirName = ".bailiwork"

// homeDir 返回当前用户主目录。Windows 下 os.UserHomeDir 读 %USERPROFILE%，
// 该值对所有用户始终存在且可写；极端缺失时回退到临时目录，保证路径永不为空。
func homeDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Dir(local)
	}
	return os.TempDir()
}

// Dir 返回用户数据目录的绝对路径：~/.bailiwork。
func Dir() string {
	return filepath.Join(homeDir(), DirName)
}

// DBPath 返回统一工作台库路径：~/.bailiwork/baili-work.db。
func DBPath() string {
	return filepath.Join(Dir(), "baili-work.db")
}

// ConfigPath 返回配置文件路径：~/.bailiwork/config.yaml。
func ConfigPath() string {
	return filepath.Join(Dir(), "config.yaml")
}

// ProcessNamesPath 返回进程中文名缓存路径：~/.bailiwork/process-names.zh.json。
func ProcessNamesPath() string {
	return filepath.Join(Dir(), "process-names.zh.json")
}

// NotesAssetsDir 返回笔记图片资源目录：~/.bailiwork/notes/assets。
// 图片与笔记正文（工作台库）分离存放，备份时需一并保留。
func NotesAssetsDir() string {
	return filepath.Join(Dir(), "notes", "assets")
}

// BackupsDir 返回本地自动安全快照目录：~/.bailiwork/backups。
// 执行恢复前会自动在此保存一份当前状态快照，避免误操作无法回退。
func BackupsDir() string {
	return filepath.Join(Dir(), "backups")
}

// RestoreStagingDir 返回恢复暂存目录：~/.bailiwork/.restore-staging。
// 恢复包在运行期校验并解包至此，下次启动在打开工作台库前完成原子替换。
func RestoreStagingDir() string {
	return filepath.Join(Dir(), ".restore-staging")
}

// UpdatesDir 返回应用更新下载与解压目录：~/.bailiwork/updates。
// 安装包、DMG 与 Linux 归档都先落到这里校验，绝不写入程序安装目录。
func UpdatesDir() string {
	return filepath.Join(Dir(), "updates")
}

// LogDir 返回日志目录：~/.bailiwork/logs。
func LogDir() string {
	return filepath.Join(Dir(), "logs")
}

// LogFile 返回常规日志路径：~/.bailiwork/logs/baili-work.log。
func LogFile() string {
	return filepath.Join(LogDir(), "baili-work.log")
}

// CrashLogFile 返回启动崩溃日志路径：~/.bailiwork/logs/crash.log。
func CrashLogFile() string {
	return filepath.Join(LogDir(), "crash.log")
}

// Ensure 创建用户数据目录与日志目录（幂等）。
func Ensure() error {
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(LogDir(), 0o755); err != nil {
		return err
	}
	return os.MkdirAll(UpdatesDir(), 0o755)
}
