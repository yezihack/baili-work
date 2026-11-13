// Package cli 定义工作台的命令行入口实现。
//
// 之所以单独抽出该包：Wails v2 的 CLI（wails build / wails dev）会以「项目根目录」
// 作为 Go 包路径进行编译与绑定生成，因此根目录必须存在一个 main 包。
// 根目录 main.go 与 cmd/workbench/main.go 都只是本包 Main() 的薄封装，
// 真正的命令定义与依赖装配统一维护在这里，避免出现两份实现。
package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"workbench/internal/app"
	"workbench/internal/config"
	"workbench/internal/duckdb"
	"workbench/internal/favorites"
	"workbench/internal/gpu"
	"workbench/internal/logging"
	"workbench/internal/navigation"
	"workbench/internal/ports"
	"workbench/internal/processes"
	"workbench/internal/store"
	"workbench/internal/todo"
	"workbench/internal/trendshift"
	"workbench/internal/version"
	"workbench/internal/web"
)

// flags 命令行参数。
type flags struct {
	configPath string
	debug      bool
}

// Main 程序入口。
func Main() {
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
		Use:           "workbench",
		Short:         "百里觅码工作台桌面应用",
		Long:          "百里觅码工作台：基于 Go + Wails v2 + Vue3 的桌面工作台骨架。\n不带子命令直接运行即启动图形界面。",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd.Context(), f)
		},
	}

	cmd.PersistentFlags().StringVarP(&f.configPath, "config", "c", "", "配置文件路径（默认依次查找 ./config.yaml、./configs/config.yaml）")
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
			cmd.Printf("workbench %s (commit %s, built %s)\n", info.Version, info.Commit, info.BuildTime)
			cmd.Printf("go: %s, platform: %s\n", info.GoVersion, info.Platform)
			return nil
		},
	}
}

// run 完成依赖装配并启动 Wails 应用。
func run(_ context.Context, f *flags) error {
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

	navSvc, err := navigation.New(navigation.DefaultTree())
	if err != nil {
		return fmt.Errorf("构建导航树失败: %w", err)
	}

	// ---------------------------------------------------------------------
	// 业务模块挂载点
	// ---------------------------------------------------------------------

	// 统一数据目录：SQLite 与 DuckDB 默认都落在 ./data，先确保存在
	// （两者都不会自动创建父目录；显式配置的绝对路径目录也一并兜底）。
	for _, p := range []string{cfg.ResolveSQLitePath(), cfg.ResolveDuckDBPath()} {
		if dir := filepath.Dir(p); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				logger.Warn().Str("dir", dir).Err(err).Msg("创建数据目录失败")
			}
		}
	}

	// DuckDB 分析/榜单库（P2 新增，P3 起为采集写入目标）：
	// 打开（必要时创建）配置指向的库文件，采集器把抓到的数据写进去。
	// 打开失败（未启用 CGO 构建 / 路径不可写 / 文件损坏）仅告警，
	// 传 nil 让 Service 回退 JSON 快照读取（只读场景仍可用）。
	duckDBPath := cfg.ResolveDuckDBPath()
	var duckDB *duckdb.DB
	if db, openErr := duckdb.Open(duckDBPath); openErr != nil {
		logger.Warn().Str("path", duckDBPath).Err(openErr).
			Msg("DuckDB 打开失败，榜单读取回退 JSON 快照（采集更新将不可用）")
	} else {
		duckDB = db
		logger.Info().Str("path", duckDBPath).Msg("DuckDB 库已就绪")
	}

	trendSvc := trendshift.New(cfg.TrendShift.SnapshotPath, duckDB)
	if status := trendSvc.InterpMigrationStatus(); status != "" {
		logger.Info().Msg("中文解读存储迁移：" + status)
	}
	// 本模块自带分组节点，挂到根（parentID 为空）；若只想挂到已有分组，
	// 把 parentID 换成目标分组 ID、并改为传 trendshift.PageNodes() 即可。
	if err := navSvc.Mount("", trendshift.Nodes()...); err != nil {
		return fmt.Errorf("挂载 TrendShift 榜单模块失败: %w", err)
	}
	if err := trendSvc.Err(); err != nil {
		// 快照缺失不阻断启动：界面仍可打开，由前端提示数据未就绪
		logger.Warn().
			Str("path", trendSvc.SnapshotPath()).
			Err(err).
			Msg("TrendShift 快照未加载，榜单页面将显示为空")
	} else {
		meta := trendSvc.Meta()
		logger.Info().
			Int("boards", len(meta.Boards)).
			Int("repos", meta.TotalRepos).
			Str("latest", meta.LatestDate).
			Msg("TrendShift 数据已就绪")
	}

	// 系统工具模块：同样自带分组节点，挂到根。
	portSvc := ports.New()
	if err := navSvc.Mount("", ports.Nodes()...); err != nil {
		return fmt.Errorf("挂载系统工具模块失败: %w", err)
	}

	// GPU 监控：本模块只提供页面节点，挂到「系统工具」分组下，
	// 所以 parentID 必须传分组 ID（父分组已由 ports 建好）。
	gpuSvc := gpu.New()
	if err := navSvc.Mount(gpu.GroupID, gpu.Nodes()...); err != nil {
		return fmt.Errorf("挂载 GPU 监控模块失败: %w", err)
	}

	// 进程资源：按软件聚合 CPU / 内存 / 显存，复用 gpu 服务的按 PID 显存数据。
	procSvc := processes.New()
	if err := navSvc.Mount(processes.GroupID, processes.Nodes()...); err != nil {
		return fmt.Errorf("挂载进程资源模块失败: %w", err)
	}

	// 将「系统管理」固定置底：业务模块（趋势榜、系统工具）通过 Mount 追加到末尾，
	// 这里在全部挂载完成后再把系统管理移到最末，保证它始终位于左侧导航最下方。
	navSvc.MoveToEnd("group.system")

	// 统一 SQLite 库：settings / secrets / journal / todos / favorites 全部落在
	// 同一个 data/workbench.db，并由同一个 *sql.DB 连接服务，不再各自开独立文件。
	// 打开失败不阻断启动，降级为 nil：AI 配置回退只读 config.yaml。
	// 连接生命周期由 store 拥有，app.Shutdown 统一关闭。
	dbPath := cfg.ResolveSQLitePath()
	st, err := store.Open(dbPath, store.DefaultKeyProvider)
	if err != nil {
		logger.Warn().
			Str("path", dbPath).
			Err(err).
			Msg("统一 SQLite 库打开失败，AI 配置回退 config.yaml（TODO / 收藏功能不可用）")
		st = nil
	} else {
		logger.Info().Str("path", dbPath).Msg("统一 SQLite 库已就绪")
	}

	// TODO 与收藏复用同一个共享连接，只各自建表，不再打开 -todo / -favorites 独立文件。
	var todoSvc *todo.Service
	var favSvc *favorites.Service
	if st != nil {
		shared := st.DB()
		var todoErr error
		todoSvc, todoErr = todo.NewWithDB(shared)
		if todoErr != nil {
			logger.Warn().Err(todoErr).Msg("初始化 TODO 表失败，TODO 功能将不可用")
			todoSvc = nil
		}
		var favErr error
		favSvc, favErr = favorites.NewWithDB(shared)
		if favErr != nil {
			logger.Warn().Err(favErr).Msg("初始化收藏表失败，收藏功能将不可用")
			favSvc = nil
		}

		// 首次启动把旧版三个分散库的数据合并进统一库（旧文件原地保留备份）。
		// 放在三套表都建好之后执行，确保 todos / favorites 目标表存在。
		rep, migErr := st.MigrateLegacy(store.LegacyPaths(dbPath))
		if migErr != nil {
			logger.Warn().Err(migErr).Msg("旧版分散库迁移失败")
		} else if len(rep.Migrated) > 0 {
			logger.Info().
				Strs("from", rep.Migrated).
				Int64("rows", rep.Copied).
				Msg("旧版分散库数据已合并进统一库")
		}
		if len(rep.Warnings) > 0 {
			logger.Warn().Strs("warnings", rep.Warnings).Msg("迁移存在跳过项")
		}
	}

	application := app.New(cfg, logger, navSvc, trendSvc, portSvc, gpuSvc, procSvc, st, todoSvc, favSvc)

	logger.Info().
		Str("app", cfg.App.Name).
		Str("version", version.String()).
		Bool("debug", cfg.App.Debug).
		Msg("正在启动工作台")

	return wails.Run(&options.App{
		Title:     cfg.App.Title,
		Width:     cfg.App.Width,
		Height:    cfg.App.Height,
		MinWidth:  cfg.App.MinWidth,
		MinHeight: cfg.App.MinHeight,
		AssetServer: &assetserver.Options{
			Assets: web.Assets,
		},
		BackgroundColour:         &options.RGBA{R: 15, G: 23, B: 42, A: 1},
		EnableDefaultContextMenu: false,
		OnStartup:                application.Startup,
		OnShutdown:               application.Shutdown,
		Bind: []interface{}{
			application,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableFramelessWindowDecorations: false,
		},
	})
}
