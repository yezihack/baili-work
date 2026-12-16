// Package logging 基于 zerolog 提供结构化日志能力。
//
// 为什么日志必须落盘（重要）：
// wails build 产出的是 Windows GUI 子系统程序，双击启动时 os.Stdout / os.Stderr
// 均为无效句柄，控制台日志会全部丢失。一旦启动阶段出错，用户看到的现象就是
// 「双击没反应」——没有任何窗口、没有任何报错、没有任何线索。
//
// 因此本包把日志默认同时写入用户数据目录下的固定文件，控制台输出降级为「附加副本」。
// 排查启动类问题的入口固定为：
//
//	~/.bailiwork/logs/baili-work.log   —— 常规日志
//	~/.bailiwork/logs/crash.log       —— 启动阶段致命错误
//
// （Windows 下 ~ 为 %USERPROFILE%，即 %USERPROFILE%\.bailiwork\logs）。
package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/userdir"
)

// Logger 别名，方便上层引用。
type Logger = zerolog.Logger

const (
	logFileName = "baili-work.log"
	crashName   = "crash.log"
	startupName = "startup.log"
)

// DefaultLogDir 返回默认日志目录：~/.bailiwork/logs。
//
// 该目录对当前用户始终可写，且与数据库、配置同处一个用户目录，
// 不污染程序所在目录（安装目录通常只读，构建目录可能被 clean 清空）。
func DefaultLogDir() string {
	return userdir.LogDir()
}

// DefaultLogFile 返回默认日志文件路径。
func DefaultLogFile() string {
	return filepath.Join(DefaultLogDir(), logFileName)
}

// CrashLogPath 返回启动阶段致命错误的兜底日志路径。
func CrashLogPath() string {
	return filepath.Join(DefaultLogDir(), crashName)
}

// fanoutWriter 把日志同时分发给多个目标，单个目标失败不影响其余目标。
//
// 为什么不直接用 io.MultiWriter：它在第一个 writer 出错时立即 return，
// 而 GUI 双击场景下 os.Stdout 正是那个必然出错的 writer——照搬会导致
// 日志文件也一起写不进去，问题被完美掩盖。
type fanoutWriter struct {
	targets []io.Writer
}

func (w *fanoutWriter) Write(p []byte) (int, error) {
	var lastErr error
	anyOK := false
	for _, t := range w.targets {
		if _, err := t.Write(p); err != nil {
			lastErr = err
			continue
		}
		anyOK = true
	}
	if anyOK {
		return len(p), nil
	}
	return len(p), lastErr
}

// New 根据配置创建日志实例，同时返回用于释放资源的清理函数。
//
// 行为约定：
//   - 日志文件始终尝试写入：cfg.File 为空时用 DefaultLogFile()；
//   - 控制台保留一份输出，便于开发期与命令行模式直接查看（写失败会被忽略）；
//   - 默认路径写不进去只降级为「仅控制台」，不阻断启动——
//     GUI 双击时因为写不了日志而拒绝启动，比没有日志更糟；
//   - 用户显式配置的路径写不进去视为配置错误，直接返回错误。
func New(cfg config.Log) (zerolog.Logger, func(), error) {
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	zerolog.TimeFieldFormat = time.RFC3339

	path := cfg.File
	explicit := path != ""
	if !explicit {
		path = DefaultLogFile()
	}

	// 文件优先：即使控制台句柄无效，文件这一路也必须成功。
	writer := &fanoutWriter{}
	closer := func() {}

	if f, ferr := openLogFile(path); ferr != nil {
		if explicit {
			return zerolog.Nop(), closer, ferr
		}
	} else {
		writer.targets = append(writer.targets, f)
		closer = func() { _ = f.Close() }
	}

	// 控制台副本。GUI 双击时该目标写入必然失败，由 fanoutWriter 兜住。
	writer.targets = append(writer.targets, os.Stdout)

	var out io.Writer = writer
	if len(writer.targets) == 1 {
		out = writer.targets[0]
	}

	// 标准库 log 也必须接到同一个输出上（重要）。
	//
	// Wails 内部大量使用 log.Fatal 处理致命错误（最典型的是 WebView2 环境创建失败），
	// 而 GUI 子系统双击启动时 stderr 是无效句柄——于是「双击没反应」的现场只剩这一条
	// 线索，却被直接丢进了黑洞：磁盘上既没有日志也没有崩溃记录。
	// 这里复用同一个文件句柄（而不是另开一个），避免两个句柄各自维护偏移互相覆盖。
	log.SetOutput(out)
	log.SetFlags(log.LstdFlags)

	// console 便于本地开发阅读；json 便于生产环境采集
	if cfg.Format == "json" {
		return zerolog.New(out).With().Timestamp().Logger(), closer, nil
	}

	console := zerolog.ConsoleWriter{
		Out:        out,
		TimeFormat: "15:04:05",
		NoColor:    false,
	}
	return zerolog.New(console).With().Timestamp().Logger(), closer, nil
}

// MarkStartup 在进程最早期追加一行「启动打点」，返回写入路径（失败时为空串）。
//
// 存在的意义：双击启动失败的典型现场是「进程出现几秒就消失，日志一个字都没写」，
// 此时完全无法区分是「Go 代码跑了但写不了日志」还是「进程根本没进 Go 运行时」
// （缺 DLL、被安全软件拦截、exe 被占用等）。本函数不依赖任何配置、日志实例或
// 业务初始化，只做一次追加写，因此只要它留下了记录，就说明 Go 代码确实跑到了 main。
func MarkStartup() string {
	dir := DefaultLogDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return ""
	}
	path := filepath.Join(dir, startupName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	wd, _ := os.Getwd()
	line := fmt.Sprintf("%s\tpid=%d\tcwd=%s\targs=%s\n",
		time.Now().Format("2006-01-02 15:04:05"), os.Getpid(), wd, strings.Join(os.Args, " "))
	if _, err := f.WriteString(line); err != nil {
		return ""
	}
	return path
}

// MarkStartupNote 在 startup.log 追加一条启动阶段诊断附注（如单实例唤醒、等待重试或超时），
// 避免早期返回时只留一行启动打点、无从判断原因。
func MarkStartupNote(note string) {
	if strings.TrimSpace(note) == "" {
		return
	}
	dir := DefaultLogDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	path := filepath.Join(dir, startupName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	line := fmt.Sprintf("%s\tpid=%d\tnote=%s\n",
		time.Now().Format("2006-01-02 15:04:05"), os.Getpid(), note)
	_, _ = f.WriteString(line)
}

// WriteCrashLog 把启动阶段的致命错误追加写入崩溃日志，返回写入路径。
//
// 存在的意义：日志系统本身可能尚未初始化（例如配置文件解析失败），此时
// stderr 在双击场景下无人接收，错误信息会彻底消失。这里提供一条不依赖
// 任何配置、任何前置初始化的兜底通道。
func WriteCrashLog(err error) (string, error) {
	if err == nil {
		return "", nil
	}
	dir := DefaultLogDir()
	if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
		return "", mkErr
	}
	path := filepath.Join(dir, crashName)
	f, openErr := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if openErr != nil {
		return "", openErr
	}
	defer func() { _ = f.Close() }()

	_, wErr := fmt.Fprintf(f, "%s\t%s\n", time.Now().Format("2006-01-02 15:04:05"), err.Error())
	if wErr != nil {
		return path, wErr
	}
	return path, nil
}

// openLogFile 打开（并按需创建父目录）日志文件。
func openLogFile(path string) (*os.File, error) {
	if !filepath.IsAbs(path) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("解析日志路径失败: %w", err)
		}
		path = abs
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件失败: %w", err)
	}
	return f, nil
}
