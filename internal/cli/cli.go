// Package cli 定义工作台的命令行入口实现。
//
// 之所以单独抽出该包：Wails v2 的 CLI（wails build / wails dev）会以「项目根目录」
// 作为 Go 包路径进行编译与绑定生成，因此根目录必须存在一个 main 包。
// 根目录 main.go 与 cmd/baili-work/main.go 都只是本包 Main() 的薄封装，
// 真正的命令定义与依赖装配统一维护在这里，避免出现两份实现。
package cli

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"time"

	"github.com/spf13/cobra"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/ainews"
	"github.com/yezihack/baili-work/internal/app"
	"github.com/yezihack/baili-work/internal/autostart"
	"github.com/yezihack/baili-work/internal/backup"
	"github.com/yezihack/baili-work/internal/badge"
	"github.com/yezihack/baili-work/internal/checkin"
	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/countdown"
	"github.com/yezihack/baili-work/internal/favorites"
	"github.com/yezihack/baili-work/internal/game"
	"github.com/yezihack/baili-work/internal/gpu"
	"github.com/yezihack/baili-work/internal/health"
	"github.com/yezihack/baili-work/internal/investledger"
	"github.com/yezihack/baili-work/internal/logging"
	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/music/liked"
	"github.com/yezihack/baili-work/internal/music/netease"
	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/navigation"
	"github.com/yezihack/baili-work/internal/note"
	"github.com/yezihack/baili-work/internal/ports"
	"github.com/yezihack/baili-work/internal/processes"
	"github.com/yezihack/baili-work/internal/singleinstance"
	"github.com/yezihack/baili-work/internal/stockmarket"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/todo"
	"github.com/yezihack/baili-work/internal/traffic"
	"github.com/yezihack/baili-work/internal/tray"
	"github.com/yezihack/baili-work/internal/trendshift"
	"github.com/yezihack/baili-work/internal/trendstore"
	"github.com/yezihack/baili-work/internal/userdir"
	"github.com/yezihack/baili-work/internal/version"
	"github.com/yezihack/baili-work/internal/web"
	"github.com/yezihack/baili-work/internal/winui"
)

// appIcon 由根目录 main.go 通过 go:embed build/appicon.png 注入，
// 供 macOS 关于对话框与 Linux 窗口图标使用；未注入时安全降级为 nil。
var appIcon []byte

// SetAppIcon 注入桌面端图标 PNG 字节。
func SetAppIcon(icon []byte) {
	appIcon = icon
}

// shouldPreventClose 决定 OnBeforeClose 是否应拦截窗口关闭并改为隐藏到系统托盘。
// 仅在当前平台存在系统托盘（Windows）且用户未触发主动退出时拦截；
// macOS / Linux 无常驻托盘，点击关闭必须直接放行，否则窗口消失后无法唤回。
func shouldPreventClose(traySupported, forceQuit bool) bool {
	return traySupported && !forceQuit
}

// buildAppMenu 构建平台原生菜单栏。
// macOS 下 WKWebView 依赖原生 EditMenu 才能响应 Cmd+C / Cmd+V / Cmd+X / Cmd+A / Cmd+Z；
// Windows 与 Linux 不展示顶部原生菜单栏，返回 nil。
func buildAppMenu() *menu.Menu {
	if runtime.GOOS != "darwin" {
		return nil
	}
	m := menu.NewMenu()
	m.Append(menu.AppMenu())
	m.Append(menu.EditMenu())
	m.Append(menu.WindowMenu())
	return m
}

// flags 命令行参数。
type flags struct {
	configPath string
	debug      bool
}

func init() {
	// 桌面 GUI 应用必须关闭 cobra 默认的 Windows mousetrap。
	// 否则从资源管理器双击、右键打开或桌面快捷方式启动时（父进程为 explorer.exe），
	// cobra 会误判为纯命令行工具，向无效的 GUI stdout 打印提示、静默等待 5 秒后直接 os.Exit(1)，
	// 表现为「命令行能运行、双击毫无反应且无任何错误日志」。
	cobra.MousetrapHelpText = ""
}

// Main 程序入口。
func Main() {
	cobra.MousetrapHelpText = ""
	// 第一件事：落一行启动打点。双击启动失败时最常见的形态是「只有进程，没有任何
	// 日志」，有了这条记录才能区分「代码跑了但写不了日志」和「进程压根没进 Go 运行时」。
	logging.MarkStartup()

	// panic 兜底：GUI 子系统双击时 stderr 是无效句柄，panic 栈会彻底消失，
	// 用户看到的同样只是「双击没反应」。
	defer func() {
		if r := recover(); r != nil {
			panicErr := fmt.Errorf("panic: %v\n%s", r, debug.Stack())
			if path, logErr := logging.WriteCrashLog(panicErr); logErr == nil {
				fmt.Fprintf(os.Stderr, "崩溃日志: %s\n", path)
			}
			os.Exit(2)
		}
	}()

	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)

		// 兜底：GUI 子系统双击启动时 stderr 无人接收，错误会彻底消失，
		// 用户看到的现象只是「双击没反应」。这里额外落一份崩溃日志。
		// 放在最外层是因为此时日志系统可能根本没初始化成功（如配置解析失败）。
		if path, logErr := logging.WriteCrashLog(err); logErr == nil {
			fmt.Fprintf(os.Stderr, "崩溃日志: %s\n", path)
		}
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	f := &flags{}

	cmd := &cobra.Command{
		Use:           "baili-work",
		Short:         "百里觅码工作台桌面应用",
		Long:          "百里觅码工作台：基于 Go + Wails v2 + Vue3 的桌面工作台骨架。\n不带子命令直接运行即启动图形界面。",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd.Context(), f)
		},
	}

	cmd.PersistentFlags().StringVarP(&f.configPath, "config", "c", "", "配置文件路径（默认依次查找 ~/.bailiwork/config.yaml、./config.yaml、./configs/config.yaml）")
	cmd.PersistentFlags().BoolVar(&f.debug, "debug", false, "开启调试模式（日志级别降为 debug）")

	cmd.AddCommand(newVersionCmd())

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "打印版本信息",
		RunE: func(cmd *cobra.Command, _ []string) error {
			info := version.Get()
			cmd.Printf("baili-work %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuildTime)
			cmd.Printf("go: %s, platform: %s\n", info.GoVersion, info.Platform)
			return nil
		},
	}
}

// run 完成依赖装配并启动 Wails 应用。
func run(_ context.Context, f *flags) error {
	// 单实例保护：点 X 会隐藏到托盘而非退出，用户很容易忘记程序仍在后台，
	// 于是反复双击 exe。多个实例同开一个 baili-work.db 会争抢 SQLite 写锁
	// （实测日志出现 SQLITE_BUSY），新窗口初始化被拖慢，表现为「双击没反应」。
	// 这里在碰任何数据文件之前先检测：若已有实例，唤醒它的窗口并立即返回，
	// 本进程不加载配置、不迁移数据、不启动托盘，干净退出。
	// guard 持有命名 Mutex 直到本进程结束（defer Close 仅为显式释放）。
	// Wails 绑定生成模式（-tags bindings）下，临时 exe 只反射 App 的方法集，
	// 不参与单实例检测：桌面应用正在运行时也会执行 wails generate module，
	// 一旦被判为「第二实例」就会提前返回，绑定文件永远停留在旧版本。
	var instanceGuard *singleinstance.Guard
	if !bindingMode {
		guard, res, siErr := singleinstance.Acquire()
		if siErr != nil {
			// 系统级失败应降级为「允许多开」，绝不能因此阻断启动。
			logging.MarkStartupNote(fmt.Sprintf("singleinstance_unavailable err=%v", siErr))
			fmt.Fprintf(os.Stderr, "单实例检测不可用，已跳过: %v\n", siErr)
		} else if !res.IsFirst {
			if res.Activated {
				logging.MarkStartupNote(fmt.Sprintf("singleinstance_activated_existing waited=%s", res.Waited.Round(time.Millisecond)))
				return nil // 已有实例，窗口已被唤醒
			}
			// 互斥锁被占但系统中未发现任何工作台窗口（常见于旧进程异常僵死）：
			// 明确落日志并弹窗提示，避免表现为「双击毫无反应」。
			msg := fmt.Sprintf("检测到后台仍有残留的 bailiwork 进程占用单实例锁（等待 %s 仍未释放且未找到主窗口），请稍候重试或在任务管理器中结束残留进程后再启动。", res.Waited.Round(time.Millisecond))
			logging.MarkStartupNote("singleinstance_stuck_without_window " + msg)
			_, _ = logging.WriteCrashLog(fmt.Errorf("%s", msg))
			winui.ShowWarningBox("百里觅码工作台", msg)
			return nil
		} else if res.Waited > 0 {
			logging.MarkStartupNote(fmt.Sprintf("singleinstance_acquired_after_wait waited=%s", res.Waited.Round(time.Millisecond)))
		}
		if guard != nil {
			instanceGuard = guard
			defer instanceGuard.Close()
		}
	}

	// 首次启动先把旧 cwd / 旧日志目录的数据文件搬到 ~/.bailiwork。
	// 必须早于 config.Load：这样加载到的配置与随后打开的库都是新目录里的副本。
	// 迁移内部「目标已存在即跳过」，重复启动无副作用；失败只记日志不阻断启动。
	migReport := userdir.MigrateLegacy()

	// 若用户在上一次运行期间触发了「从备份恢复」，在加载配置与打开 SQLite 库前完成原子替换，
	// 避免 Windows 下文件锁冲突与旧 WAL 日志污染新库。
	restoreRep, restoreErr := backup.ApplyPendingRestore(
		userdir.RestoreStagingDir(),
		userdir.DBPath(),
		userdir.ConfigPath(),
		userdir.ProcessNamesPath(),
		userdir.NotesAssetsDir(),
	)

	cfg, err := config.Load(f.configPath)
	if err != nil {
		return err
	}
	if f.debug {
		cfg.EnableDebug()
	}

	logger, closeLog, err := logging.New(cfg.Log)
	if err != nil {
		return err
	}
	defer closeLog()

	// 记录旧数据迁移与内嵌默认配置初始化结果。
	if cfg.ConfigAutoCreated {
		logger.Info().Str("path", cfg.ConfigFilePath).Msg("已从内嵌模板自动生成默认配置文件")
	} else if cfg.ConfigInitErr != "" {
		logger.Warn().Str("error", cfg.ConfigInitErr).Msg("自动生成默认配置文件失败，已降级使用内置默认值")
	}
	if len(migReport.Copied) > 0 {
		logger.Info().Strs("files", migReport.Copied).Msg("旧数据已迁移到用户数据目录")
	}
	if len(migReport.Errors) > 0 {
		logger.Warn().Strs("errors", migReport.Errors).Msg("旧数据迁移存在失败项")
	}
	if restoreErr != nil {
		logger.Error().Err(restoreErr).Msg("启动期应用待恢复备份失败")
	} else if restoreRep != nil && restoreRep.Applied {
		logger.Info().
			Str("source", restoreRep.SourceZip).
			Strs("files", restoreRep.RestoredFile).
			Msg("已应用暂存备份并恢复工作台数据")
	}

	navSvc, err := navigation.New(navigation.DefaultTree())
	if err != nil {
		return fmt.Errorf("构建导航树失败: %w", err)
	}

	// ---------------------------------------------------------------------
	// 业务模块挂载点
	// ---------------------------------------------------------------------

	// 工作台库：settings / secrets / journal / todos / favorites / 投资 / 榜单
	// 全部落在同一个 ~/.bailiwork/baili-work.db，并由同一个 *sql.DB 连接服务，不再各自开独立文件。
	// 打开失败不阻断启动，降级为 nil：AI 配置回退只读 config.yaml，榜单功能显示明确错误。
	// 连接生命周期由 store 拥有，app.Shutdown 统一关闭。
	dbPath := cfg.ResolveSQLitePath()
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			logger.Warn().Str("dir", dir).Err(err).Msg("创建数据目录失败")
		}
	}
	st, err := store.Open(dbPath, store.DefaultKeyProvider)
	if err != nil {
		logger.Warn().
			Str("path", dbPath).
			Err(err).
			Msg("工作台库打开失败，AI 配置回退 config.yaml（TODO / 收藏 / 榜单功能不可用）")
		st = nil
	} else {
		logger.Info().Str("path", dbPath).Msg("工作台库已就绪")
	}

	// 模块开关决定本次启动初始化哪些后端服务。导航节点始终全量挂载，
	// 让设置页切换开关时可以即时显示/隐藏；被禁用模块的服务保持 nil，
	// 下次启动时也不会初始化，从而实现「即时隐藏 + 重启彻底卸载」。
	mods := modules.Load(st)

	// 工作台库（snapshots / repo_profiles）与业务表共用同一个 SQLite 库：
	// 在共享连接上初始化榜单表结构，使采集与读取都能落在该库。
	var trendSvc *trendshift.Service
	if mods.Enabled(modules.TrendShift) {
		var trendShared *sql.DB
		if st != nil {
			if err := trendstore.InitSchema(st.DB()); err != nil {
				logger.Warn().Err(err).Msg("初始化工作台库表结构失败，榜单功能将不可用")
			}
			trendShared = st.DB()
		}

		trendSvc = trendshift.New(trendShared)
		if err := trendSvc.Err(); err != nil {
			// 库已打开但暂无数据（如首次安装）不阻断启动，用户可点「更新数据」采集。
			logger.Warn().
				Err(err).
				Msg("TrendShift 榜单尚未加载，榜单页面将显示为空")
		} else {
			meta := trendSvc.Meta()
			logger.Info().
				Int("boards", len(meta.Boards)).
				Int("repos", meta.TotalRepos).
				Str("latest", meta.LatestDate).
				Msg("TrendShift 数据已就绪")
		}
	}
	// 本模块自带分组节点，挂到根（parentID 为空）；若只想挂到已有分组，
	// 把 parentID 换成目标分组 ID、并改为传 trendshift.PageNodes() 即可。
	// 导航节点始终挂载：运行时切换开关只过滤下发，不必重建整棵树。
	if err := navSvc.Mount("", trendshift.Nodes()...); err != nil {
		return fmt.Errorf("挂载 TrendShift 榜单模块失败: %w", err)
	}

	// AI 新闻模块：对接 AIHOT 公共 REST API，共享工作台库缓存响应。
	var aiNewsSvc *ainews.Service
	if mods.Enabled(modules.AINews) {
		var aiNewsDB *sql.DB
		if st != nil {
			aiNewsDB = st.DB()
		}
		var aiNewsErr error
		aiNewsSvc, aiNewsErr = ainews.New(aiNewsDB)
		if aiNewsErr != nil {
			logger.Warn().Err(aiNewsErr).Msg("初始化 AI 新闻模块失败，AI 新闻功能将不可用")
			aiNewsSvc = nil
		}
	}
	if err := navSvc.Mount("", ainews.Nodes()...); err != nil {
		return fmt.Errorf("挂载 AI 新闻模块失败: %w", err)
	}

	// 健康管理模块：导航节点始终挂载，后端排程服务仅在启用时初始化。
	var healthSvc *health.Service
	if mods.Enabled(modules.Health) {
		var healthErr error
		healthSvc, healthErr = health.NewWithStore(st, logger)
		if healthErr != nil {
			logger.Warn().Err(healthErr).Msg("初始化健康管理模块失败，健康提醒功能将不可用")
			healthSvc = nil
		}
	}
	if err := navSvc.Mount("", health.Nodes()...); err != nil {
		return fmt.Errorf("挂载健康管理模块失败: %w", err)
	}

	// 系统工具模块：自带分组节点始终挂到根，服务只在模块启用时初始化。
	var portSvc *ports.Service
	var gpuSvc *gpu.Service
	var procSvc *processes.Service
	var trafficSvc *traffic.Service
	if mods.Enabled(modules.Tools) {
		portSvc = ports.New()
		gpuSvc = gpu.New()
		procSvc = processes.New()
		trafficSvc = traffic.New()
	}
	if err := navSvc.Mount("", ports.Nodes()...); err != nil {
		return fmt.Errorf("挂载系统工具模块失败: %w", err)
	}

	// GPU 监控：本模块只提供页面节点，挂到「系统工具」分组下，
	// 所以 parentID 必须传分组 ID（父分组已由 ports 建好）。
	if err := navSvc.Mount(gpu.GroupID, gpu.Nodes()...); err != nil {
		return fmt.Errorf("挂载 GPU 监控模块失败: %w", err)
	}

	// 进程资源：按软件聚合 CPU / 内存 / 显存，复用 gpu 服务的按 PID 显存数据。
	if err := navSvc.Mount(processes.GroupID, processes.Nodes()...); err != nil {
		return fmt.Errorf("挂载进程资源模块失败: %w", err)
	}

	// 流量监听：实时监听网络下载/上传速率、网卡明细与活跃 TCP 连接。
	if err := navSvc.Mount(traffic.GroupID, traffic.Nodes()...); err != nil {
		return fmt.Errorf("挂载流量监听模块失败: %w", err)
	}

	// 将「系统管理」固定置底：业务模块（趋势榜、系统工具）通过 Mount 追加到末尾，
	// 这里在全部挂载完成后再把系统管理移到最末，保证它始终位于左侧导航最下方。
	navSvc.MoveToEnd("group.system")

	// TODO 与收藏复用同一个共享连接，只各自建表，不再打开 -todo / -favorites 独立文件。
	var todoSvc *todo.Service
	var favSvc *favorites.Service
	var gameSvc *game.Service
	var checkinSvc *checkin.Service
	var countdownSvc *countdown.Service
	var badgeSvc *badge.Service
	var ledgerSvc *investledger.Service
	var stockMarketSvc *stockmarket.Service
	var likedSvc *liked.Service
	var noteSvc *note.Service
	if st != nil {
		shared := st.DB()
		// 曲目红心本地存储：与其他业务共用同一 SQLite 连接，只建自己的表。
		if mods.Enabled(modules.Music) {
			var likedErr error
			likedSvc, likedErr = liked.NewWithDB(shared)
			if likedErr != nil {
				logger.Warn().Err(likedErr).Msg("初始化曲目红心表失败，我喜欢的音乐将不可用")
				likedSvc = nil
			}
		}

		// TODO 分组：任务 / 修行 / 打卡 / 徽章共用同一连接，整组开关统一装配。
		if mods.Enabled(modules.Todo) {
			var todoErr error
			todoSvc, todoErr = todo.NewWithDB(shared)
			if todoErr != nil {
				logger.Warn().Err(todoErr).Msg("初始化 TODO 表失败，TODO 功能将不可用")
				todoSvc = nil
			}

			// 修行服务与 TODO / 收藏共用同一连接：建表与预置奖励播种都在 NewWithDB 内幂等完成。
			var gameErr error
			gameSvc, gameErr = game.NewWithDB(shared)
			if gameErr != nil {
				logger.Warn().Err(gameErr).Msg("初始化修行表失败，修行功能将不可用")
				gameSvc = nil
			}

			// 独立打卡服务：只用自己的两张表，不依赖 TODO 任务。
			var checkinErr error
			checkinSvc, checkinErr = checkin.NewWithDB(shared)
			if checkinErr != nil {
				logger.Warn().Err(checkinErr).Msg("初始化打卡表失败，打卡功能将不可用")
				checkinSvc = nil
			}

			// 独立倒计时服务：只用自己的两张表，与任务、打卡及修行零耦合（ADR-0010）。
			var countdownErr error
			countdownSvc, countdownErr = countdown.NewWithDB(shared)
			if countdownErr != nil {
				logger.Warn().Err(countdownErr).Msg("初始化倒计时表失败，倒计时功能将不可用")
				countdownSvc = nil
			}

			// 徽章荣誉服务：只读任务/打卡/专注的现有数据，不写流水账。
			var badgeErr error
			badgeSvc, badgeErr = badge.NewWithDB(shared)
			if badgeErr != nil {
				logger.Warn().Err(badgeErr).Msg("初始化徽章表失败，徽章墙将不可用")
				badgeSvc = nil
			} else if todoSvc != nil {
				badgeSvc.SetStreakSource(func() (current int, best int) {
					stats, err := todoSvc.Stats()
					if err != nil {
						logger.Warn().Err(err).Msg("读取 TODO 连续完成数据失败")
						return 0, 0
					}
					return stats.CurrentStreak, stats.BestStreak
				})
			}
		}

		// 仓库收藏归属 GitHub 榜单模块。
		if mods.Enabled(modules.TrendShift) {
			var favErr error
			favSvc, favErr = favorites.NewWithDB(shared)
			if favErr != nil {
				logger.Warn().Err(favErr).Msg("初始化收藏表失败，收藏功能将不可用")
				favSvc = nil
			}
		}

		// 跨平台投资管理：持仓 / 历史快照 / 分析报告 + 股票市场全景情报与个股 AI 投研，共用同一 SQLite 连接。
		if mods.Enabled(modules.Invest) {
			var ledgerErr error
			ledgerSvc, ledgerErr = investledger.NewWithDB(shared)
			if ledgerErr != nil {
				logger.Warn().Err(ledgerErr).Msg("初始化投资管理失败，投资管理功能将不可用")
				ledgerSvc = nil
			}
			var smErr error
			stockMarketSvc, smErr = stockmarket.NewWithDB(shared)
			if smErr != nil {
				logger.Warn().Err(smErr).Msg("初始化股票市场情报服务失败，晴雨表/板块/快讯/个股研究台将不可用")
				stockMarketSvc = nil
			}
		}

		// 笔记：复用 journal 表，图片落在用户目录；与修行体系零耦合。
		if mods.Enabled(modules.Notes) {
			var noteErr error
			noteSvc, noteErr = note.NewWithDB(shared, userdir.NotesAssetsDir())
			if noteErr != nil {
				logger.Warn().Err(noteErr).Msg("初始化笔记服务失败，笔记功能将不可用")
				noteSvc = nil
			}
		}

		// 首次启动把旧版三个分散库的数据合并进工作台库（旧文件原地保留备份）。
		// 放在三套表都建好之后执行，确保 todos / favorites 目标表存在。
		rep, migErr := st.MigrateLegacy(store.LegacyPaths(dbPath))
		if migErr != nil {
			logger.Warn().Err(migErr).Msg("旧版分散库迁移失败")
		} else if len(rep.Migrated) > 0 {
			logger.Info().
				Strs("from", rep.Migrated).
				Int64("rows", rep.Copied).
				Msg("旧版分散库数据已合并进工作台库")
		}
		if len(rep.Warnings) > 0 {
			logger.Warn().Strs("warnings", rep.Warnings).Msg("迁移存在跳过项")
		}
	}

	// TODO 的状态变更与专注结算挂到修行账上；连续完成数据反向取自 TODO 统计。
	// 任一服务不可用时两边都保持各自独立，不让修行功能拖垮 TODO。
	if todoSvc != nil && gameSvc != nil {
		todoSvc.SetAwardSink(app.NewGameAwardSink(gameSvc, logger))
		gameSvc.SetStreakSource(func() (current int, best int) {
			stats, err := todoSvc.Stats()
			if err != nil {
				logger.Warn().Err(err).Msg("读取 TODO 连续完成数据失败")
				return 0, 0
			}
			return stats.CurrentStreak, stats.BestStreak
		})
	}

	// 打卡奖励挂到修行账上；Reset 在同一个事务里清空打卡历史。
	if checkinSvc != nil && gameSvc != nil {
		checkinSvc.SetAwardSink(app.NewGameCheckinSink(gameSvc, logger))
		gameSvc.SetCheckinReset(checkinSvc.ClearHistoryTx)
	}

	// 曲库服务适配器：第三方库的类型只留在 netease 包内，App 只拿到 music.Catalog
	// 接口。初始化失败不阻断工作台启动——音乐模块将给出明确提示，其余模块照常可用。
	// 音乐模块被禁用时完全不初始化曲库，也不启动音频转发端点。
	var musicCatalog music.Catalog
	if mods.Enabled(modules.Music) {
		var secretStore netease.SecretStore
		if st != nil {
			secretStore = st
		}
		musicAdapter, musicErr := netease.New(filepath.Dir(dbPath), secretStore)
		if musicErr != nil {
			logger.Warn().Err(musicErr).Msg("曲库服务初始化失败，音乐模块暂不可用")
		} else {
			musicCatalog = musicAdapter
			defer func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := musicAdapter.Close(ctx); err != nil {
					logger.Warn().Err(err).Msg("关闭曲库服务失败")
				}
			}()
		}
	}

	application := app.New(
		cfg, logger, navSvc, trendSvc, aiNewsSvc, portSvc, gpuSvc, procSvc, st,
		todoSvc, gameSvc, checkinSvc, countdownSvc, badgeSvc, favSvc, ledgerSvc, musicCatalog, likedSvc, noteSvc, mods,
		app.WithStockMarket(stockMarketSvc),
		app.WithTraffic(trafficSvc),
		app.WithHealth(healthSvc),
	)
	if instanceGuard != nil {
		// 工作台库在 Shutdown 内关闭后立即释放单实例互斥锁，避免退出尾部清理
		// （托盘注销 / 音频客户端关闭）阻塞用户紧接着再次双击启动。
		app.SetAfterShutdown(application, instanceGuard.Close)
	}

	logger.Info().
		Str("app", cfg.App.Name).
		Str("version", version.String()).
		Bool("debug", cfg.App.Debug).
		Msg("正在启动工作台")

	// 系统托盘：点窗口 X 时隐藏到托盘而不是退出，后台到点提醒仍能弹出。
	// systray 必须在 wails.Run 之前启动——它要占一个独立的消息循环线程，
	// 与 Wails 主线程并存；放在 Run 之后再启动会抢不到线程导致界面卡死。
	showMainWindow := func() {
		if ctx := application.Ctx(); ctx != nil {
			wailsruntime.WindowUnminimise(ctx)
			wailsruntime.WindowShow(ctx)
			winui.BringMainWindowToFront()
		}
	}
	tray.Start(tray.Options{
		AppTitle:           cfg.App.Title,
		Version:            version.Get().Version,
		AutoStartEnabled:   application.GetAutoStart(),
		AutoStartSupported: autostart.Supported(),
		Theme:              application.GetTheme(),
		EnabledModules:     app.ModuleEnabledMap(mods),
		OnShow:             showMainWindow,
		OnNavigate: func(viewKey string) {
			showMainWindow()
			if ctx := application.Ctx(); ctx != nil && viewKey != "" {
				wailsruntime.EventsEmit(ctx, "tray:navigate", viewKey)
			}
		},
		OnToggleAutoStart: func(target bool) bool {
			if err := application.SetAutoStart(target); err != nil {
				logger.Warn().Err(err).Bool("target", target).Msg("从托盘切换开机启动失败")
			}
			return application.GetAutoStart()
		},
		OnSetTheme: func(theme string) {
			if err := application.SetTheme(theme); err != nil {
				logger.Warn().Err(err).Str("theme", theme).Msg("从托盘切换主题失败")
				return
			}
			if ctx := application.Ctx(); ctx != nil {
				wailsruntime.EventsEmit(ctx, "tray:theme", application.GetTheme())
			}
		},
		OnOpenDataDir: func() {
			_ = userdir.Ensure()
			if err := winui.RevealInExplorer(userdir.Dir()); err != nil {
				logger.Warn().Err(err).Msg("从托盘打开数据目录失败")
			}
		},
		OnOpenLogFile: func() {
			_ = userdir.Ensure()
			if err := application.OpenAppPath(app.AppPathLog); err != nil {
				logger.Warn().Err(err).Msg("从托盘查看运行日志失败")
			}
		},
		OnQuit: func() {
			if ctx := application.Ctx(); ctx != nil {
				wailsruntime.Quit(ctx)
			}
		},
	})
	defer tray.Stop()

	// 笔记图片与健康锁屏背景图的本地路由：均由 Wails 资产服务器安全白名单中间件提供，其余透传。
	var assetMiddleware assetserver.Middleware = func(next http.Handler) http.Handler { return next }
	if noteSvc != nil {
		prev := assetMiddleware
		assetMiddleware = func(next http.Handler) http.Handler {
			return prev(noteSvc.AssetMiddleware(next))
		}
	}
	if healthSvc != nil {
		prev := assetMiddleware
		assetMiddleware = func(next http.Handler) http.Handler {
			return prev(healthSvc.AssetMiddleware(next))
		}
	}

	return wails.Run(&options.App{
		Title:     cfg.App.Title,
		Width:     cfg.App.Width,
		Height:    cfg.App.Height,
		MinWidth:  cfg.App.MinWidth,
		MinHeight: cfg.App.MinHeight,
		Menu:      buildAppMenu(),
		AssetServer: &assetserver.Options{
			Assets:     web.Assets,
			Middleware: assetMiddleware,
		},
		BackgroundColour:         &options.RGBA{R: 15, G: 23, B: 42, A: 1},
		EnableDefaultContextMenu: false,
		OnStartup:                application.Startup,
		OnShutdown:               application.Shutdown,
		OnBeforeClose: func(ctx context.Context) bool {
			// 健康锁屏休息期间阻止关闭或隐藏窗口，防止通过任务栏关闭或系统消息绕过强制休息。
			if application.IsHealthLockActive() && !tray.IsForceQuit() {
				return true
			}
			// 有系统托盘（Windows）且非主动退出时隐藏到托盘，后台提醒继续跑；
			// macOS / Linux 无托盘时放行关闭，正常退出应用。
			if !shouldPreventClose(tray.Supported(), tray.IsForceQuit()) {
				return false
			}
			wailsruntime.WindowHide(ctx)
			return true
		},
		Bind: []interface{}{
			application,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableFramelessWindowDecorations: false,
		},
		Mac: &mac.Options{
			TitleBar:                     mac.TitleBarDefault(),
			WebviewIsTransparent:         false,
			WindowIsTranslucent:          false,
			DisableEscapeExitsFullscreen: true,
			About: &mac.AboutInfo{
				Title:   cfg.App.Title,
				Message: fmt.Sprintf("版本 %s\n本地优先桌面工作台", version.Get().Version),
				Icon:    appIcon,
			},
		},
		Linux: &linux.Options{
			Icon:                appIcon,
			ProgramName:         "bailiwork",
			WindowIsTranslucent: false,
			WebviewGpuPolicy:    linux.WebviewGpuPolicyOnDemand,
		},
	})
}
