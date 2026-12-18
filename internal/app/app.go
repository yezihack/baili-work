// Package app 是 Wails 与前端之间的绑定层。
//
// 约定：
//   - 本包内的 App 结构体方法即为前端可调用的 API（首字母大写的导出方法）；
//   - 方法入参/返回值必须是 JSON 可序列化类型，不使用 channel/函数等；
//   - 业务逻辑放在 internal/ 下的领域包中，本层只做编排与协议转换。
package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/ai"
	"github.com/yezihack/baili-work/internal/ainews"
	"github.com/yezihack/baili-work/internal/autostart"
	"github.com/yezihack/baili-work/internal/badge"
	"github.com/yezihack/baili-work/internal/checkin"
	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/countdown"
	"github.com/yezihack/baili-work/internal/favorites"
	"github.com/yezihack/baili-work/internal/game"
	"github.com/yezihack/baili-work/internal/gpu"
	"github.com/yezihack/baili-work/internal/health"
	"github.com/yezihack/baili-work/internal/investledger"
	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/music/dlna"
	"github.com/yezihack/baili-work/internal/music/liked"
	"github.com/yezihack/baili-work/internal/music/streamproxy"
	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/navigation"
	"github.com/yezihack/baili-work/internal/note"
	"github.com/yezihack/baili-work/internal/ports"
	"github.com/yezihack/baili-work/internal/poetry"
	"github.com/yezihack/baili-work/internal/processes"
	"github.com/yezihack/baili-work/internal/selfupdate"
	"github.com/yezihack/baili-work/internal/stockmarket"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/themeauto"
	"github.com/yezihack/baili-work/internal/todo"
	"github.com/yezihack/baili-work/internal/traffic"
	"github.com/yezihack/baili-work/internal/tray"
	"github.com/yezihack/baili-work/internal/trendshift"
	"github.com/yezihack/baili-work/internal/trendstore"
	"github.com/yezihack/baili-work/internal/version"
	"github.com/yezihack/baili-work/internal/winui"
)

// App 工作台应用实例。
type App struct {
	ctx   context.Context
	cfg   *config.Config
	log   zerolog.Logger
	nav    *navigation.Service
	ts     *trendshift.Service
	aiNews *ainews.Service
	ports  *ports.Service
	gpu   *gpu.Service
	// procs 进程资源采集服务：CPU / 内存由它自己采，显存来自 gpu 的按 PID 数据，
	// 在 GetProcessSnapshot 里按 PID 合并成软件视图。
	procs *processes.Service
	// traffic 实时网络流量监听服务：网卡 64 位计数差值算速率、活跃 TCP 连接与状态栏/任务栏流量读数。
	traffic *traffic.Service
	// names 进程中文标注解析器：内置字典 + 本地缓存 + 后台 AI 批量补全。
	// 与 procs 解耦，AI 请求失败不会影响进程占用采集。
	names *processNameResolver
	// store 工作台库的拥有者（配置/密钥/笔记 + TODO + 收藏共用同一连接）。
	// 为 nil 时 AI 配置降级为只读配置文件，TODO / 收藏同样不可用。
	store *store.Store
	// todo 个人 TODO 服务，复用 store 的共享连接。为 nil 时 TODO 功能不可用。
	todo *todo.Service
	// game 修行服务（灵石/修为流水、奖励兑换），复用 store 的共享连接。
	// 为 nil 时修行功能不可用；AwardSink 适配器负责把 TODO 事件记到账上。
	game *game.Service
	// checkin 独立打卡服务（不关联 TODO 任务），复用工作台库共享连接。
	checkin *checkin.Service
	// countdown 独立倒计时服务（不关联 TODO 任务与修行体系），复用工作台库共享连接。
	countdown *countdown.Service
	// badge 任务与打卡的荣誉服务，复用工作台库共享连接；与修行账本平行，不写流水。
	badge *badge.Service
	// fav 仓库收藏服务，复用 store 的共享连接。为 nil 时收藏功能不可用。
	fav *favorites.Service
	// ledger 跨平台投资管理服务（持仓 / 快照 / 报告），复用 store 的共享连接。
	ledger *investledger.Service
	// stockMarket 股票市场全景情报与个股 AI 投研服务，复用 store 的共享连接；
	// 与 ledger 同受 modules.Invest 开关控制，为 nil 时相关接口返回明确降级提示。
	stockMarket *stockmarket.Service
	// noteSvc 笔记服务（journal 表 + 本地图片资源），复用 store 的共享连接。
	// 为 nil 时笔记功能不可用；不参与灵石/修为/徽章体系。
	noteSvc *note.Service
	// healthSvc 健康管理服务（定时排程 + 多屏强制锁屏 + 键盘屏蔽 + 媒体处理 + 提示音），
	// 复用 store 的共享连接；模块被禁用时保持 nil，不启动后台定时器与系统锁屏监听。
	healthSvc *health.Service
	// ledgerStop 控制投资管理后台刷新 goroutine，退出时先停再关库。
	ledgerStop chan struct{}
	// musicCatalog 曲库服务的可注入边界。由装配层传入适配器，测试传入替身；
	// 为 nil 时音乐模块返回明确提示，不影响其他模块。
	musicCatalog music.Catalog
	// musicLiked 曲目红心的本地存储（工作台库共享连接），为 nil 时红心功能不可用。
	musicLiked *liked.Service
	// musicStreamProxy 进程内音频转发端点：前端 <audio> 指向它，由 Go 带
	// Referer 转发上游音频流；随应用退出关闭。为 nil 时播放不可用但其余模块照常。
	musicStreamProxy *streamproxy.Proxy
	// musicDLNA 投屏控制器：发现局域网 DLNA 渲染设备（小爱音箱等），
	// 把 musicStreamProxy 的局域网地址推给设备并遥控播放。
	musicDLNA *dlna.Renderer

	// poetryClient 随机诗词抓取（仪表盘诗词卡片），无状态、不依赖工作台库；
	// 与 GetDashboard 的 10 秒轮询解耦，只在进页与手动「换一首」时调用。
	poetryClient poetrySource
	// modules 可插拔模块开关：导航树下发前按它过滤，设置页可即时改写；
	// 后端服务的真正启停由装配层在启动时读取同一配置决定，需重启才完全卸载。
	modulesMu sync.RWMutex
	modules   modules.Config
	// autoRefreshTimer 是「启动后延迟一次」的自动采集定时器；nil 表示未启用或已触发。
	// 每次保存设置会 Stop 旧定时器并按新间隔重新安排；触发后不再重复。
	autoRefreshTimer *time.Timer
	// trendUpdateMu 串行化手动「更新数据」与后台自动采集，避免两个采集同时写工作台库。
	trendUpdateMu sync.Mutex
	// afterShutdown 在工作台库关闭后执行的可选收尾回调（如提前释放单实例互斥锁）。
	afterShutdown func()

	// TODO 到点提醒调度：stop/done 控制后台 goroutine 生命周期，
	// reminded 记录本进程已提醒过的任务 ID，避免 30 秒一轮重复弹通知；
	// focusNotified 记录已发过「计划时间到」的进行中会话（ID + 开始时刻）。
	todoRemindStop chan struct{}
	todoRemindDone chan struct{}
	remindMu       sync.Mutex
	reminded       map[int64]bool
	focusNotified  map[string]bool

	// 系统通知统一初始化标记（TODO 提醒与 AI 额度重置通知共用，避免相互遗漏或重复清理）。
	notifyInitOnce sync.Once
	notifyInited   bool

	// AI 新闻额度重置后台轮询生命周期。
	aiNewsNotifyMu   sync.Mutex
	aiNewsNotifyStop chan struct{}
	aiNewsNotifyDone chan struct{}

	// startedAt 记录 Wails 启动回调的时刻，供仪表盘计算运行时长。
	// Startup 之前为零值，此时 GetDashboard 会把 uptime 留空而不是显示 0。
	startedAt time.Time

	// aiRouter 缓存按当前 AI 配置构建的多模型轮询客户端。
	// 配置指纹不变时复用同一实例，让限速冷却状态跨请求保留（批量补全尤其需要）；
	// 用户在设置页改动任一候选（含密钥）后指纹变化，会重建并清空冷却。
	aiRouterMu sync.Mutex
	aiRouter   *ai.Router
	aiRouterFP string

	// aiTestBackoff 记录设置页「测试连接」失败后的指数退避冻结状态，
	// 按候选下标统计连续失败次数；与限速冷却一起决定候选是否可用。
	// aiProbeMeta 记录各候选最近一次真实探测的时间与耗时，供界面区分「已验证」与「待检测」。
	// 两者均只在进程内存中保留，重启应用自动清空。
	aiTestBackoffMu sync.Mutex
	aiTestBackoff   map[int]candidateTestBackoff
	aiProbeMeta     map[int]candidateProbeMeta

	// 后台 AI 模型可用性自动检查调度（启动后自动探测 + 按配置定时复检）。
	aiHealthMu      sync.Mutex
	aiHealthStop    chan struct{}
	aiHealthDone    chan struct{}
	aiHealthRunning atomic.Bool

	// 状态栏 / 任务栏 / 托盘：一份 2 秒采样缓存供全局共用，避免多页面重复枚举进程。
	resourceBarMu   sync.RWMutex
	resourceBar     ResourceBarSettings
	resourceCacheMu sync.RWMutex
	resourceCache   DashboardResources
	resourceStop    chan struct{}
	resourceDone    chan struct{}
	taskbarMu       sync.Mutex
	taskbar         *winui.Taskbar
	// windowTitle 记录最近一次写进窗口标题的字符串：任务栏按钮在不合并模式下
	// 直接显示窗口标题，2 秒刷新一次时只有内容真的变了才调 SetWindowText，
	// 否则会让任务栏按钮无谓重绘。
	titleMu           sync.Mutex
	windowTitle       string
	windowTitleSuffix string

	// 当前生效的界面语言（"zh-CN" / "en" / "ja"），用于原生窗口标题、托盘菜单与系统通知。
	localeMu       sync.RWMutex
	resolvedLocale string

	// 自动主题的经纬度缓存：命中后不再重复请求 IP 定位服务；首次定位异步进行，
	// 不阻塞首屏。mu 保护缓存与「正在定位」标志，跨进程复用 store 的缓存。
	themeAutoMu       sync.Mutex
	themeAutoLoc      themeauto.Location
	themeAutoFetching bool

	// 开机启动设置：默认开启；持久化在 SQLite settings 表，并同步到系统启动项与托盘菜单。
	autoStartMu      sync.RWMutex
	autoStartEnabled bool
	autoStartLoaded  bool
	autoStartMgr     autostart.Manager

	// 应用自更新：启动后检查一次，此后每 6 小时检查一次。
	// updateOpMu 串行化检查/下载/安装；updateStateMu 保护状态、定时器与最近发现的版本。
	updateOpMu            sync.Mutex
	updateStateMu         sync.RWMutex
	updateTimer           *time.Timer
	updateStopping        bool
	updateState           UpdateStatus
	updateRelease         *selfupdate.Release
	updateNotifiedVersion string
}

// Option 是 New 的可选装配项，用于按需注入扩展领域服务而不破坏既有调用签名。
// 定义为包级类型与函数，避免被 Wails 绑定生成器导出到前端。
type Option func(*App)

// WithStockMarket 注入股票市场全景情报与个股 AI 投研服务。
func WithStockMarket(svc *stockmarket.Service) Option {
	return func(a *App) {
		a.stockMarket = svc
	}
}

// WithTraffic 注入实时流量监听服务。
func WithTraffic(svc *traffic.Service) Option {
	return func(a *App) {
		a.traffic = svc
	}
}

// WithHealth 注入健康管理排程与多屏锁屏服务。
func WithHealth(svc *health.Service) Option {
	return func(a *App) {
		a.healthSvc = svc
	}
}

// New 创建应用实例。
func New(
	cfg *config.Config,
	log zerolog.Logger,
	nav *navigation.Service,
	ts *trendshift.Service,
	aiNewsSvc *ainews.Service,
	portSvc *ports.Service,
	gpuSvc *gpu.Service,
	procSvc *processes.Service,
	st *store.Store,
	todoSvc *todo.Service,
	gameSvc *game.Service,
	checkinSvc *checkin.Service,
	countdownSvc *countdown.Service,
	badgeSvc *badge.Service,
	favSvc *favorites.Service,
	ledgerSvc *investledger.Service,
	catalog music.Catalog,
	likedSvc *liked.Service,
	noteService *note.Service,
	mods modules.Config,
	opts ...Option,
) *App {
	a := &App{
		cfg:          cfg,
		log:          log,
		nav:          nav,
		ts:           ts,
		aiNews:       aiNewsSvc,
		ports:        portSvc,
		gpu:          gpuSvc,
		procs:        procSvc,
		store:        st,
		todo:         todoSvc,
		game:         gameSvc,
		checkin:      checkinSvc,
		countdown:    countdownSvc,
		badge:        badgeSvc,
		fav:          favSvc,
		ledger:       ledgerSvc,
		noteSvc:      noteService,
		musicCatalog: catalog,
		musicLiked:   likedSvc,
		musicDLNA:    dlna.NewRenderer(log),
		poetryClient: poetry.New(),
		modules:      mods,
		autoStartMgr: autostart.Default(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(a)
		}
	}
	a.initAutoStartState()
	// 名称解析器需要回调 App 读取最新 AI 配置（含解密密钥），故在 a 构造完后创建。
	// 属于「系统工具」模块的后台能力，模块禁用时不启动。
	if mods.Enabled(modules.Tools) {
		a.names = newProcessNameResolver(a.log, DefaultProcessNamesCachePath(), a.aiClient, a.aiTimeout)
	}
	// 音频转发端点同样需要回调 App 读取解密后的音乐凭证，故在 a 构造完后启动。
	// 启动失败只影响音乐播放，不阻断工作台其余模块；音乐模块禁用时不启动。
	if mods.Enabled(modules.Music) && catalog != nil {
		proxy, err := streamproxy.New(catalog, a.loadMusicCredential, log)
		if err != nil {
			log.Warn().Err(err).Msg("启动音频转发端点失败，音乐播放将不可用")
		} else {
			a.musicStreamProxy = proxy
		}
	}
	return a
}

// currentModules 返回当前模块开关的快照（读锁保护，供导航过滤与页面守卫使用）。
func (a *App) currentModules() modules.Config {
	a.modulesMu.RLock()
	defer a.modulesMu.RUnlock()
	return a.modules
}

// visibleTree 返回按模块开关过滤后的导航树快照。
// 禁用父项时其整棵子树都不会下发给前端，侧栏、快捷入口与 tab 打开链路因此同时失效。
func (a *App) visibleTree() []*navigation.Node {
	if a.nav == nil {
		return nil
	}
	return a.currentModules().FilterTree(a.nav.Tree())
}

// Ctx 返回 Wails 启动时保存的上下文，供启动链路里的系统托盘回调使用。
func (a *App) Ctx() context.Context {
	return a.ctx
}

// Startup Wails 启动回调，保存 context 以便调用 runtime 能力。
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.startedAt = time.Now()
	a.log.Info().
		Str("app", a.cfg.App.Name).
		Str("version", version.String()).
		Msg("工作台已启动")

	// 从 SQLite 装载已保存的 AI 配置（含解密后的 API Key），使内存配置即时生效；
	// 若 store 未就绪（打开失败）则沿用 config.yaml 回退值。
	// 首次运行且 config.yaml 已有 AI 配置时，先做一次迁移将其加密写入 SQLite。
	a.migrateAIFromConfig()
	a.loadAIFromStoreIntoConfig()

	// 模块开关决定哪些后台任务参与启动；被禁用模块的服务在装配层已置 nil，
	// 这里再次按开关门控，避免误触已卸载模块的后台逻辑。
	mods := a.currentModules()

	// 徽章补扫：覆盖迁移前已有的任务/打卡历史，以及上次退出前漏掉的事件。
	// 判定幂等，已获得的徽章不会被覆盖。
	if mods.Enabled(modules.Todo) {
		a.evaluateBadges()
	}

	if mods.Enabled(modules.TrendShift) {
		// 若配置了自动采集间隔，启动后台定时更新榜单
		a.startAutoRefresh()

		// 当天已经采集过时定时器会跳过；开启「抓取后一次补全」时启动后补跑一次，
		// 避免本次抓取遗留的解读缺口一直留到明天。
		if a.cfg.TrendShift.AutoInterpretOnFetch && a.trendUpdatedToday() {
			go func() {
				interpret := a.autoFillInterpretations()
				if interpret == nil || interpret.Succeeded == 0 || a.ctx == nil {
					return
				}
				wailsruntime.EventsEmit(a.ctx, "trend:updated", TrendUpdatedEvent{
					Meta:          a.ts.Meta(),
					AutoInterpret: interpret,
				})
			}()
		}
	}

	// 投资管理：启动后补一次昨日收益，此后每 6 小时检查一次。
	if mods.Enabled(modules.Invest) {
		a.startLedgerAutoRefresh()
	}

	// 待办到点提醒：窗口隐藏到托盘后后台 goroutine 仍在跑
	if mods.Enabled(modules.Todo) {
		a.startTodoReminder()
	}

	// AI 额度重置桌面通知：按设置页开关与间隔温和轮询，默认关闭。
	if mods.Enabled(modules.AINews) {
		a.startAINewsNotify()
	}

	// 健康管理模块：1 秒精度后台排程 + Windows 系统锁屏监听 + 多屏强制休息。
	if mods.Enabled(modules.Health) {
		a.startHealthService()
	}

	// 状态栏实时数值 + 任务栏进度条 + 托盘提示：统一由 Go 侧后台采样驱动，
	// 窗口隐藏到托盘后 WebView 定时器被节流也不会断档。
	a.startResourceBar()

	// 开机启动：默认开启，按持久化偏好幂等同步到系统启动项并更新托盘菜单状态。
	a.syncAutoStartOnStartup()

	// 应用自更新：默认开启，启动约 10 秒后检查 GitHub 最新稳定版，之后每 6 小时一次。
	a.startUpdateCheck()

	// AI 模型可用性后台自动检查：开启后在启动约 10 秒自动探测各模型真实连通性，
	// 避免重启后未探测却误显示「全部可用」。
	a.startAIHealthCheck(aiHealthStartupDelay)

	// 应用已持久化的界面语言（原生窗口标题/托盘菜单）与主题（含原生窗口标题栏/边框明暗）；
	// 窗口创建后由 Wails 调用本回调，此时 FindMainWindow 可定位到主窗口。前端 init 会再次调用以兜底窗口就绪时序。
	a.applyLocale(a.GetLocale())
	a.SetTheme(a.GetTheme())
}

// Shutdown Wails 退出回调。
func (a *App) Shutdown(ctx context.Context) {
	if a.autoRefreshTimer != nil {
		a.autoRefreshTimer.Stop()
		a.autoRefreshTimer = nil
	}
	// 自更新定时器会访问 SQLite 并可能广播事件，必须在 store.Close 之前停掉。
	a.stopUpdateCheck()
	if a.ledgerStop != nil {
		close(a.ledgerStop)
		a.ledgerStop = nil
	}
	// 到点提醒会查 SQLite 且会发系统通知，必须在 store.Close 之前停掉并等 goroutine 退出
	a.stopTodoReminder()
	// AI 额度重置通知轮询会读写 SQLite 去重基线与发系统通知，同样在 store.Close 之前停掉
	a.stopAINewsNotify()
	// AI 模型可用性自动检查会读 SQLite 密钥并可能持有网络探测请求，须在 store.Close 之前停掉
	a.stopAIHealthCheck()
	// 健康管理后台计时器与底层键盘钩子必须在 store.Close 之前先停掉并无条件释放
	a.stopHealthService()
	a.cleanupNotifications()
	// 资源采样会读进程与 GPU 计数器，必须在 procs/gpu 释放之前停掉
	a.stopResourceBar()
	// 后台 AI 补全会读 SQLite 里的密钥，必须在 store.Close 之前先停掉
	if a.names != nil {
		a.names.Close()
	}
	// 后台监听会持续调用 GPU 计数器，必须在释放 PDH 句柄之前先停掉
	if a.procs != nil {
		a.procs.StopMonitor()
	}
	// 释放 PDH 查询句柄（系统工具模块被禁用时服务为 nil）
	if a.gpu != nil {
		if err := a.gpu.Close(); err != nil {
			a.log.Warn().Err(err).Msg("释放 GPU 采集资源失败")
		}
	}
	// 进程采集不持有常驻句柄，走一遍保持接口一致
	if a.procs != nil {
		if err := a.procs.Close(); err != nil {
			a.log.Warn().Err(err).Msg("释放进程采集资源失败")
		}
	}
	if a.traffic != nil {
		if err := a.traffic.Close(); err != nil {
			a.log.Warn().Err(err).Msg("释放流量监听资源失败")
		}
	}
	// TODO / 收藏复用 store 的共享连接，其 Close 为空操作；先走一遍保持接口一致，
	// 真正的底层连接由 store.Close 最后统一关闭。
	if a.todo != nil {
		if err := a.todo.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭 TODO 服务失败")
		}
	}
	if a.countdown != nil {
		if err := a.countdown.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭倒计时服务失败")
		}
	}
	if a.fav != nil {
		if err := a.fav.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭收藏服务失败")
		}
	}
	// 停止音频转发端点：它持有曲库服务引用并按需读取凭证，须在曲库与 store 关闭前停掉。
	if a.musicStreamProxy != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		if err := a.musicStreamProxy.Close(ctx); err != nil {
			a.log.Warn().Err(err).Msg("关闭音频转发端点失败")
		}
		cancel()
	}
	// 关闭曲库客户端：须在 store.Close 之前执行，以便把已登录会话加密落库并清理临时文件。
	if closer, ok := a.musicCatalog.(interface{ Close(context.Context) error }); ok {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		if err := closer.Close(ctx); err != nil {
			a.log.Warn().Err(err).Msg("关闭曲库服务失败")
		}
		cancel()
	}
	if a.aiNews != nil {
		if err := a.aiNews.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭 AI 新闻服务失败")
		}
	}
	// 关闭工作台库（共享连接的唯一拥有者，必须最后关）
	if a.store != nil {
		if err := a.store.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭工作台库失败")
		}
	}
	// 关闭工作台库连接（Service.Close 为空操作；实际连接由工作台库 store 拥有）
	if a.ts != nil {
		if err := a.ts.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭工作台库连接失败")
		}
	}
	a.log.Info().Msg("工作台正在退出")
	if a.afterShutdown != nil {
		a.afterShutdown()
	}
}

// SetAfterShutdown 注册在 Shutdown 关闭工作台库之后立即执行的收尾回调。
// 定义为包级函数而非 *App 方法，避免被 Wails 导出到前端 JS 绑定。
func SetAfterShutdown(a *App, fn func()) {
	if a != nil {
		a.afterShutdown = fn
	}
}

// ---------------------------------------------------------------------------
// 以下为暴露给前端的 API
// ---------------------------------------------------------------------------

// RuntimeInfo 应用运行信息，用于状态栏展示。
type RuntimeInfo struct {
	AppName  string `json:"appName"`
	AppTitle string `json:"appTitle"`
	Version  string `json:"version"`
	Commit   string `json:"commit"`
	Go       string `json:"go"`
	Platform string `json:"platform"`
	Debug    bool   `json:"debug"`
}

// UIPreferences 前端界面偏好，来源于配置文件。
type UIPreferences struct {
	SidebarWidth     int    `json:"sidebarWidth"`
	SidebarCollapsed bool   `json:"sidebarCollapsed"`
	HomeViewKey      string `json:"homeViewKey"`
	Theme            string `json:"theme"`
	Locale           string `json:"locale"`
	SystemLocale     string `json:"systemLocale"`
}

// Bootstrap 启动引导数据，一次性返回前端初始化所需的全部内容。
type Bootstrap struct {
	Runtime     RuntimeInfo        `json:"runtime"`
	Preferences UIPreferences      `json:"preferences"`
	Menu        []*navigation.Node `json:"menu"`
}

// GetBootstrap 返回应用启动所需的引导数据。
func (a *App) GetBootstrap() Bootstrap {
	info := version.Get()
	return Bootstrap{
		Runtime: RuntimeInfo{
			AppName:  a.cfg.App.Name,
			AppTitle: a.cfg.App.Title,
			Version:  info.Version,
			Commit:   info.Commit,
			Go:       info.GoVersion,
			Platform: info.Platform,
			Debug:    a.cfg.App.Debug,
		},
		Preferences: UIPreferences{
			SidebarWidth:     a.cfg.UI.SidebarWidth,
			SidebarCollapsed: a.cfg.UI.SidebarCollapsed,
			HomeViewKey:      a.cfg.UI.HomeViewKey,
			Theme:            a.GetTheme(),
			Locale:           a.GetLocale(),
			SystemLocale:     a.GetSystemLocale(),
		},
		Menu: a.visibleTree(),
	}
}

// GetTheme 返回当前持久化的界面主题模式（"dark" / "light" / "auto"）。
//
// 优先读 SQLite settings 表；库未就绪或尚未设置时回退到配置文件默认值（auto）。
// 旧版持久化的 "system" 读取时映射为 "auto"，并由 SetTheme 落库完成迁移。
func (a *App) GetTheme() string {
	if a.store != nil {
		if v, ok, err := a.store.GetSetting(store.SettingTheme); err == nil && ok && v != "" {
			return normalizeThemeMode(v)
		}
	}
	return normalizeThemeMode(a.cfg.UI.Theme)
}

// normalizeThemeMode 把历史 "system" 值收敛到 "auto"，非法值按 auto 处理。
func normalizeThemeMode(v string) string {
	switch v {
	case "dark", "light", "auto":
		return v
	default:
		return "auto"
	}
}

// SetTheme 切换界面主题模式并持久化，同时令原生窗口（标题栏/边框）跟随。
//
// theme 接受 "dark" / "light" / "auto"；旧值 "system" 与其它非法值均按 auto 处理。
// auto 模式的实际明暗来自当天日出/日落（见 GetAutoTheme），而非系统偏好。
func (a *App) SetTheme(theme string) error {
	theme = normalizeThemeMode(theme)
	if a.store != nil {
		if err := a.store.PutSetting(store.SettingTheme, theme); err != nil {
			a.log.Warn().Err(err).Msg("持久化主题模式失败")
		}
	}

	dark := false
	switch theme {
	case "dark":
		dark = true
	case "light":
		dark = false
	case "auto":
		dark = a.GetAutoTheme().Dark
	}
	if err := winui.SetWindowThemeMode(dark); err != nil {
		a.log.Warn().Bool("dark", dark).Err(err).Msg("应用原生窗口主题失败")
	}
	tray.SetTheme(theme)
	return nil
}

// LogMessage 接收前端日志并写入统一日志流，便于排查问题。
func (a *App) LogMessage(level string, message string) {
	l := a.log.With().Str("source", "frontend").Logger()

	var event *zerolog.Event
	switch level {
	case "debug":
		event = l.Debug()
	case "warn":
		event = l.Warn()
	case "error":
		event = l.Error()
	default:
		event = l.Info()
	}
	event.Msg(message)
}

// ---------------------------------------------------------------------------
// TrendShift 榜单 API
// ---------------------------------------------------------------------------

// GetTrendShiftMeta 返回 TrendShift 数据元信息（数据日期、时效性、榜单清单）。
func (a *App) GetTrendShiftMeta() trendshift.Meta {
	return a.ts.Meta()
}

// GetTrendAtlas 返回工作台库中全部仓库的主题星图数据。
//
// 与按榜单查询不同：这里跨六个榜单、跨全部快照按仓库名去重，
// 每个仓库取最近一次快照的状态，并按标签/描述归入主题。
func (a *App) GetTrendAtlas() (trendshift.Atlas, error) {
	atlas, err := a.ts.Atlas()
	if err != nil {
		a.log.Warn().Err(err).Msg("查询仓库星图失败")
		return trendshift.Atlas{}, err
	}
	return *atlas, nil
}

// ListTrendRepos 按条件查询某个榜单的仓库列表。
//
// source 取值：daily / weekly / monthly / yearly / live-mentions / github-trending
// date   取值：YYYY-MM-DD，空串表示最新一天；历史日期需工作台库支持
// sortBy 取值：rank / repo / stars / stars_gained / score / language / times_listed
// order  取值：asc / desc
func (a *App) ListTrendRepos(source string, date string, keyword string, sortBy string, order string, onlyNew bool) (*trendshift.ListResult, error) {
	res, err := a.ts.List(trendshift.ListOptions{
		Source:  source,
		Date:    date,
		Keyword: keyword,
		SortBy:  sortBy,
		Order:   order,
		OnlyNew: onlyNew,
	})
	if err != nil {
		a.log.Warn().
			Str("source", source).
			Str("date", date).
			Str("keyword", keyword).
			Err(err).
			Msg("查询榜单数据失败")
		return nil, err
	}
	return res, nil
}

// GetTrendCalendar 返回某榜每天是否有快照及当天条数（升序），供前端日历高亮。
//
// 日期与条数全部来自工作台库的 snapshots 表。
func (a *App) GetTrendCalendar(source string) ([]trendshift.CalendarDay, error) {
	days, err := a.ts.CalendarDays(source)
	if err != nil {
		a.log.Warn().Str("source", source).Err(err).Msg("查询榜单日历失败")
		return nil, err
	}
	return days, nil
}

// GetTrendRepoDetail 返回某个仓库的跨榜单详情。
func (a *App) GetTrendRepoDetail(repo string) (*trendshift.RepoDetail, error) {
	detail, err := a.ts.Detail(repo)
	if err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("查询仓库详情失败")
		return nil, err
	}
	return detail, nil
}

// RefreshTrendData 从工作台库重新加载本地数据。
//
// 注意：这里只重读本地数据，不触发网络抓取——抓取由 UpdateTrendData 负责。
func (a *App) RefreshTrendData() (trendshift.Meta, error) {
	if err := a.ts.Refresh(); err != nil {
		a.log.Warn().Err(err).Msg("重新加载 TrendShift 榜单失败")
		return a.ts.Meta(), err
	}
	a.log.Info().Msg("TrendShift 榜单已从工作台库重新加载")
	return a.ts.Meta(), nil
}

// UpdateTrendData 重新采集榜单数据并写入工作台库，然后重新加载。
//
// 这是「点击更新 / 自动更新」的核心：Go 直接抓取 trendshift.io 的六个榜、
// 写入工作台库、刷新内存模型。全程不依赖外部 Python 进程，也不再写 JSON 快照。
// 返回采集摘要与最新元信息供前端展示。
func (a *App) UpdateTrendData() (trendshift.UpdateResult, error) {
	// 与后台自动采集串行：两者共用一次成功的「当天记忆」，不允许并发写库
	a.trendUpdateMu.Lock()
	defer a.trendUpdateMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	a.log.Info().Msg("开始更新 TrendShift 榜单数据")

	// 逐行向前端推送采集日志，供「更新数据」期间展示实时进度
	onLine := func(line string) {
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "trend:update:log", line)
		}
	}
	res := a.ts.UpdateWithProgress(ctx, onLine)
	if a.ctx != nil {
		// 结束标记：前端据此收起进度条（空行视为结束信号，失败时附带原因）
		final := "更新完成"
		if !res.Success {
			final = "更新失败：" + res.Error
		}
		wailsruntime.EventsEmit(a.ctx, "trend:update:log", final)
	}
	if res.Success {
		// 手动更新也算「今天已运行」：与自动更新共享同一个当天记忆，
		// 这样同一自然日只采集一次，后台定时器触发时会跳过。
		a.markTrendUpdatedToday()
		a.log.Info().Msg("TrendShift 数据更新完成")
	} else {
		a.log.Warn().Str("error", res.Error).Msg("TrendShift 数据更新失败")
	}
	return res, nil
}

// ---------------------------------------------------------------------------
// 仓库收藏 API
// ---------------------------------------------------------------------------

// ListFavorites 返回全部收藏（按收藏时间倒序）。
//
// 顺带做一次「解读补齐」：早期版本收藏抓拍丢了中文解读字段，或用户先收藏、
// 之后才生成解读，这类记录在收藏页只剩英文原文。这里按 repo 从工作台库的
// repo_profiles（唯一真相源）把空列补上并回写收藏表（只补空列），
// 下次读取即可直接命中，无需重新收藏。
// 补齐失败只记日志，不影响收藏列表本身。
func (a *App) ListFavorites() ([]favorites.Favorite, error) {
	if a.fav == nil {
		return nil, fmt.Errorf("收藏库未就绪，收藏功能不可用（请检查 SQLite 库路径权限）")
	}
	list, err := a.fav.List()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取收藏列表失败")
		return nil, err
	}
	if a.ts != nil {
		for i := range list {
			f := &list[i]
			if f.DescriptionZh != "" && f.ProblemSolvedZh != "" {
				continue
			}
			c, ok := a.ts.Interpretation(f.Repo)
			if !ok {
				continue
			}
			if f.DescriptionZh == "" {
				f.DescriptionZh = c.DescriptionZh
			}
			if f.ProblemSolvedZh == "" {
				f.ProblemSolvedZh = c.ProblemSolvedZh
			}
			if err := a.fav.FillInterpretation(f.Repo, c.DescriptionZh, c.ProblemSolvedZh); err != nil {
				a.log.Warn().Str("repo", f.Repo).Err(err).Msg("回填收藏的中文解读失败")
			}
		}
	}
	return list, nil
}

// AddFavorite 新增或更新一条收藏（幂等）。入参为榜单条目的抓拍快照。
func (a *App) AddFavorite(in favorites.Input) error {
	if a.fav == nil {
		return fmt.Errorf("收藏库未就绪，收藏功能不可用（请检查 SQLite 库路径权限）")
	}
	if err := a.fav.Add(in); err != nil {
		a.log.Warn().Str("repo", in.Repo).Err(err).Msg("添加收藏失败")
		return err
	}
	a.log.Info().Str("repo", in.Repo).Str("source", in.Source).Msg("已收藏仓库")
	return nil
}

// RemoveFavorite 移除一条收藏（幂等）。
func (a *App) RemoveFavorite(repo string) error {
	if a.fav == nil {
		return fmt.Errorf("收藏库未就绪，收藏功能不可用（请检查 SQLite 库路径权限）")
	}
	if err := a.fav.Remove(repo); err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("移除收藏失败")
		return err
	}
	a.log.Info().Str("repo", repo).Msg("已移除收藏")
	return nil
}

// SetFavoriteNote 更新某收藏的用户备注（不影响展示快照）。
func (a *App) SetFavoriteNote(repo, note string) error {
	if a.fav == nil {
		return fmt.Errorf("收藏库未就绪，收藏功能不可用（请检查 SQLite 库路径权限）")
	}
	if err := a.fav.SetNote(repo, note); err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("更新收藏备注失败")
		return err
	}
	return nil
}

// syncFavoriteInterpretation 把新生成的中文解读同步给已收藏的同一仓库（best-effort）。
//
// 收藏库未就绪、或该仓库压根没被收藏都是正常情况，静默跳过；
// 只补空的解读列，不覆盖收藏记录里已有的内容，也不动备注与其它快照字段。
func (a *App) syncFavoriteInterpretation(repo, descriptionZh, problemSolvedZh string) {
	if a.fav == nil || strings.TrimSpace(repo) == "" {
		return
	}
	if strings.TrimSpace(descriptionZh) == "" && strings.TrimSpace(problemSolvedZh) == "" {
		return
	}
	if err := a.fav.FillInterpretation(repo, descriptionZh, problemSolvedZh); err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("同步中文解读到收藏失败")
	}
}

// ---------------------------------------------------------------------------
// AI 大模型接入 API
// ---------------------------------------------------------------------------

// AICandidate 一档完整的模型接入配置。
//
// 用户可配置多个候选，按列表顺序优先使用；遇到 429 等限速错误时自动切换到
// 下一个，并按服务端给出的重置时间把当前模型（或整个账号组）临时下线。
// APIKey 不写入 settings 表，统一加密存 secrets 表。
type AICandidate struct {
	// Name 仅用于设置页与状态标注，留空时回退显示模型 ID
	Name string `json:"name"`
	// Protocol openai / anthropic / gemini
	Protocol string `json:"protocol"`
	// BaseURL 接口基址，留空用协议默认值
	BaseURL string `json:"baseURL"`
	// APIKey 明文只在内存与前端表单里出现，落库前剥离并加密
	APIKey string `json:"apiKey"`
	// Model 模型标识
	Model string `json:"model"`
}

// AISettings 设置页使用的 AI 配置视图模型。
//
// 旧版是单档（protocol / baseURL / apiKey / model 直接挂在 ai 上），现改为
// 候选列表。读取 SQLite 时会自动把旧记录迁移成只含一个候选的列表，
// 用户无需手动重新配置。
type AISettings struct {
	Enabled              bool          `json:"enabled"`
	TimeoutSec           int           `json:"timeoutSec"`
	AutoCheckEnabled     bool          `json:"autoCheckEnabled"`
	AutoCheckIntervalMin int           `json:"autoCheckIntervalMin"`
	Candidates           []AICandidate `json:"candidates"`
}

// AppSettings 设置页所需的全部配置。
type AppSettings struct {
	AI                   AISettings           `json:"ai"`
	AutoRefreshMinutes   int                  `json:"autoRefreshMinutes"`
	AutoInterpretOnFetch bool                 `json:"autoInterpretOnFetch"`
	AutoStart            bool                 `json:"autoStart"`
	AutoStartSupported   bool                 `json:"autoStartSupported"`
	AutoUpdate           AutoUpdateSettings   `json:"autoUpdate"`
	ResourceBar          ResourceBarSettings  `json:"resourceBar"`
	Modules              modules.Config       `json:"modules"`
	AINewsNotify         AINewsNotifySettings `json:"aiNewsNotify"`
}

// GetSettings 返回当前设置（AI 配置 + 榜单自动更新 + 路径信息）。
//
// AI 配置优先从 SQLite 读取（含解密后的 API Key）；若 store 未就绪则回退到
// config.yaml。榜单相关字段始终来自 config.yaml。
func (a *App) GetSettings() AppSettings {
	return AppSettings{
		AI:                   a.getAISettings(),
		AutoRefreshMinutes:   a.cfg.TrendShift.AutoRefreshMinutes,
		AutoInterpretOnFetch: a.cfg.TrendShift.AutoInterpretOnFetch,
		AutoStart:            a.GetAutoStart(),
		AutoStartSupported:   a.autoStartSupported(),
		AutoUpdate:           AutoUpdateSettings{Enabled: a.autoUpdateEnabled()},
		ResourceBar:          a.getResourceBarSettings(),
		Modules:              a.currentModules(),
		AINewsNotify:         a.getAINewsNotifySettings(),
	}
}

// SaveSettings 持久化设置。
//
// AI 配置（含 API Key 加密）写入 SQLite；榜单自动更新间隔仍写入 config.yaml。
// 保存后 AI 配置即时生效（内存 cfg.AI 同步更新），自动更新间隔变化会重启后台定时器。
func (a *App) SaveSettings(s AppSettings) error {
	// 1) AI 配置 → SQLite（apiKey 加密落库，明文不落盘）。store 不可用时降级：
	//    仅记录告警，不阻断后面的「榜单自动更新间隔 → config.yaml」等设置。
	prevAI := a.getAISettings()
	prevFP := aiFingerprint(prevAI, a.aiEndpoints(prevAI))
	s.AI.AutoCheckIntervalMin = normalizeAIAutoCheckInterval(s.AI.AutoCheckIntervalMin)
	if err := a.saveAIToStore(s.AI); err != nil {
		a.log.Warn().Err(err).Msg("保存 AI 配置失败（已跳过，不影响其他设置）")
	}
	newFP := aiFingerprint(s.AI, a.aiEndpoints(s.AI))
	if newFP != prevFP {
		a.resetAIProbeState()
	}
	// 内存配置即时生效（旧版单档镜像），供 config.yaml 回退路径与超时计算使用。
	// 真正的请求入口每次仍从 SQLite 重读完整候选列表。
	applyAIToConfig(a.cfg, s.AI)

	// 2) 资源显示偏好 → SQLite（失败只告警，不阻断后面的设置）。
	//    先写内存再落库并立即应用到任务栏，用户点「保存」当轮就能看到变化。
	a.setResourceBarSettings(s.ResourceBar)
	if err := a.saveResourceBarSettings(s.ResourceBar); err != nil {
		a.log.Warn().Err(err).Msg("保存资源显示设置失败（已跳过，不影响其他设置）")
	}
	a.applyResourceBarSettings(s.ResourceBar)

	// 3) 榜单自动更新间隔 + 抓取后一次补全开关 → config.yaml
	a.cfg.TrendShift.AutoRefreshMinutes = s.AutoRefreshMinutes
	a.cfg.TrendShift.AutoInterpretOnFetch = s.AutoInterpretOnFetch
	a.cfg.Normalize()
	if err := a.cfg.Save(); err != nil {
		a.log.Warn().Err(err).Msg("保存配置失败")
		return err
	}

	// 4) 模块开关 → SQLite，同时更新内存快照让导航树即时按新开关过滤。
	//    后端服务与后台任务的启停在下次启动时按同一配置决定，因此彻底卸载需要重启。
	a.modulesMu.Lock()
	a.modules = modules.Normalize(s.Modules)
	snapshot := a.modules
	a.modulesMu.Unlock()
	if err := modules.Save(a.store, snapshot); err != nil {
		a.log.Warn().Err(err).Msg("保存模块开关失败（已跳过，不影响其他设置）")
	}
	tray.SetEnabledModules(ModuleEnabledMap(snapshot))

	// 5) 开机启动开关 → 系统启动项 + SQLite + 托盘菜单。
	if err := a.saveAutoStartFromSettings(s.AutoStart); err != nil {
		return err
	}

	// 5.5) 自动检查新版本开关 → SQLite，保存后立即重排后台检查。
	if err := a.saveAutoUpdateEnabled(s.AutoUpdate.Enabled); err != nil {
		a.log.Warn().Err(err).Msg("保存自动更新开关失败（已跳过，不影响其他设置）")
	}
	a.startUpdateCheck()

	// 6) AI 额度重置通知设置 → SQLite，并按新配置重启后台轮询（若 AI 新闻模块已加载）。
	if err := a.saveAINewsNotifySettings(s.AINewsNotify); err != nil {
		a.log.Warn().Err(err).Msg("保存 AI 新闻通知设置失败（已跳过，不影响其他设置）")
	}
	if snapshot.Enabled(modules.AINews) {
		a.restartAINewsNotify()
	} else {
		a.stopAINewsNotify()
	}

	// 自动更新间隔变化：重启后台定时器
	a.startAutoRefresh()

	// AI 自动检查配置变化或模型配置变化：同步重启/停止后台健康检查调度
	a.restartAIHealthCheck(newFP != prevFP || (!prevAI.AutoCheckEnabled && s.AI.AutoCheckEnabled))

	a.log.Info().Msg("设置已保存")
	return nil
}

// aiCandidateStored 是单个候选落库时的非密字段（API Key 一律剥离）。
type aiCandidateStored struct {
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	BaseURL  string `json:"baseURL"`
	Model    string `json:"model"`
}

// aiSettingsStored 写入 SQLite settings 表的 AI 非密字段结构。
//
// Protocol / BaseURL / Model 三个顶层字段是旧版单档配置留下的痕迹，
// 仅用于读取旧记录时迁移成 Candidates[0]；写入时不再产生这些字段。
type aiSettingsStored struct {
	Enabled              bool                `json:"enabled"`
	TimeoutSec           int                 `json:"timeoutSec"`
	AutoCheckEnabled     *bool               `json:"autoCheckEnabled,omitempty"`
	AutoCheckIntervalMin *int                `json:"autoCheckIntervalMin,omitempty"`
	Candidates           []aiCandidateStored `json:"candidates"`
	Protocol             string              `json:"protocol,omitempty"`
	BaseURL              string              `json:"baseURL,omitempty"`
	Model                string              `json:"model,omitempty"`
}

// aiToStored 把视图模型映射为可落库结构（剔除所有 API Key）。
func aiToStored(s AISettings) aiSettingsStored {
	autoCheck := s.AutoCheckEnabled
	interval := normalizeAIAutoCheckInterval(s.AutoCheckIntervalMin)
	out := aiSettingsStored{
		Enabled:              s.Enabled,
		TimeoutSec:           s.TimeoutSec,
		AutoCheckEnabled:     &autoCheck,
		AutoCheckIntervalMin: &interval,
		Candidates:           make([]aiCandidateStored, 0, len(s.Candidates)),
	}
	for _, c := range s.Candidates {
		out.Candidates = append(out.Candidates, aiCandidateStored{
			Name: c.Name, Protocol: c.Protocol, BaseURL: c.BaseURL, Model: c.Model,
		})
	}
	return out
}

// storedToAI 还原视图模型（API Key 由 secrets 表另行填充）。
// 旧记录没有 candidates 字段时，按单档配置合成一个候选，实现无感升级。
// 旧记录尚未写入 autoCheckEnabled 时默认开启自动检查（每 60 分钟，启动后探测一次）。
func storedToAI(s aiSettingsStored) AISettings {
	autoCheck := true
	if s.AutoCheckEnabled != nil {
		autoCheck = *s.AutoCheckEnabled
	}
	interval := defaultAIAutoCheckIntervalMin
	if s.AutoCheckIntervalMin != nil {
		interval = normalizeAIAutoCheckInterval(*s.AutoCheckIntervalMin)
	}
	out := AISettings{
		Enabled:              s.Enabled,
		TimeoutSec:           s.TimeoutSec,
		AutoCheckEnabled:     autoCheck,
		AutoCheckIntervalMin: interval,
	}
	if len(s.Candidates) == 0 {
		out.Candidates = []AICandidate{{Protocol: s.Protocol, BaseURL: s.BaseURL, Model: s.Model}}
		return out
	}
	out.Candidates = make([]AICandidate, 0, len(s.Candidates))
	for _, c := range s.Candidates {
		out.Candidates = append(out.Candidates, AICandidate{
			Name: c.Name, Protocol: c.Protocol, BaseURL: c.BaseURL, Model: c.Model,
		})
	}
	return out
}

// applyAIToConfig 把候选列表的首项镜像回 config.AI，供 config.yaml 回退路径、
// 超时计算与旧调用点使用。真相源始终是 SQLite 里的完整候选列表。
func applyAIToConfig(cfg *config.Config, s AISettings) {
	cfg.AI = config.AI{Enabled: s.Enabled, TimeoutSec: s.TimeoutSec}
	if len(s.Candidates) > 0 {
		c := s.Candidates[0]
		cfg.AI.Protocol = c.Protocol
		cfg.AI.BaseURL = c.BaseURL
		cfg.AI.APIKey = c.APIKey
		cfg.AI.Model = c.Model
	}
}

// getAISettings 从 SQLite 读取 AI 配置；store 未就绪或尚无记录时回退到 config.yaml。
//
// 非密字段来自 settings 表；所有候选的密钥来自 secrets 表中的加密 JSON 数组
// （SecretAIKeys），旧版单密钥（SecretAIKey）作为兼容来源。明文密钥不落盘。
func (a *App) getAISettings() AISettings {
	base := AISettings{
		Enabled:              a.cfg.AI.Enabled,
		TimeoutSec:           a.cfg.AI.TimeoutSec,
		AutoCheckEnabled:     true,
		AutoCheckIntervalMin: defaultAIAutoCheckIntervalMin,
		Candidates: []AICandidate{{
			Protocol: a.cfg.AI.Protocol,
			BaseURL:  a.cfg.AI.BaseURL,
			APIKey:   a.cfg.AI.APIKey,
			Model:    a.cfg.AI.Model,
		}},
	}
	if a.store == nil {
		return base
	}
	if blob, ok, err := a.store.GetSetting(store.SettingAI); err != nil {
		a.log.Warn().Err(err).Msg("读取 AI 设置失败，回退 config.yaml")
	} else if ok {
		var saved aiSettingsStored
		if jsonErr := json.Unmarshal([]byte(blob), &saved); jsonErr == nil {
			base = storedToAI(saved)
		} else {
			a.log.Warn().Err(jsonErr).Msg("解析 AI 设置失败，回退 config.yaml")
		}
	}
	if keysBlob, ok, err := a.store.GetSecret(store.SecretAIKeys); err != nil {
		a.log.Warn().Err(err).Msg("读取 AI 密钥失败，回退旧密钥")
	} else if ok {
		var keys []string
		if e := json.Unmarshal([]byte(keysBlob), &keys); e == nil {
			for i := range base.Candidates {
				if i < len(keys) {
					base.Candidates[i].APIKey = keys[i]
				}
			}
		} else if len(base.Candidates) > 0 {
			// 兼容早期把单串直接写进多档键的情况
			base.Candidates[0].APIKey = keysBlob
		}
	} else if key, ok, err := a.store.GetSecret(store.SecretAIKey); err != nil {
		a.log.Warn().Err(err).Msg("读取旧版 AI 密钥失败")
	} else if ok && len(base.Candidates) > 0 {
		base.Candidates[0].APIKey = key // 旧版单档密钥
	}
	return base
}

// saveAIToStore 把 AI 配置写入 SQLite：非密字段存 settings 表，
// 所有候选的 API Key 组成一个 JSON 数组整体加密存 secrets 表。
//
// 全部密钥为空时删除密文记录（用户清空），并顺带删除旧版单密钥，
// 避免回退读取逻辑拿到过期值。
func (a *App) saveAIToStore(s AISettings) error {
	if a.store == nil {
		return fmt.Errorf("本地数据库未就绪，无法保存 AI 配置（请检查 SQLite 库路径权限）")
	}
	blob, err := json.Marshal(aiToStored(s))
	if err != nil {
		return fmt.Errorf("序列化 AI 配置失败: %w", err)
	}
	if err := a.store.PutSetting(store.SettingAI, string(blob)); err != nil {
		return err
	}
	keys := make([]string, len(s.Candidates))
	anyKey := false
	for i, c := range s.Candidates {
		keys[i] = c.APIKey
		if strings.TrimSpace(c.APIKey) != "" {
			anyKey = true
		}
	}
	if anyKey {
		kb, err := json.Marshal(keys)
		if err != nil {
			return fmt.Errorf("序列化 AI 密钥失败: %w", err)
		}
		if err := a.store.PutSecret(store.SecretAIKeys, string(kb)); err != nil {
			return err
		}
	} else if err := a.store.DeleteSecret(store.SecretAIKeys); err != nil {
		return err
	}
	return a.store.DeleteSecret(store.SecretAIKey)
}

// migrateAIFromConfig 在 store 可用且 SQLite 尚无 AI 记录时，把 config.yaml 中的
// AI 配置（含 apiKey）一次性迁入 SQLite 并加密落库；之后以 SQLite 为准。
// 这样用户升级后无需手动点一次「保存」，旧明文 config.yaml 密钥即被加密接管。
func (a *App) migrateAIFromConfig() {
	if a.store == nil {
		return
	}
	if _, ok, err := a.store.GetSetting(store.SettingAI); err == nil && ok {
		return // 已迁移过，跳过
	}
	c := a.cfg.AI
	// 仅当 config.yaml 里确有用户配置（开关已开或填了密钥）才迁移，避免写入全空记录
	if !c.Enabled && c.APIKey == "" {
		return
	}
	if err := a.saveAIToStore(AISettings{
		Enabled:    c.Enabled,
		TimeoutSec: c.TimeoutSec,
		Candidates: []AICandidate{{
			Protocol: c.Protocol,
			BaseURL:  c.BaseURL,
			APIKey:   c.APIKey,
			Model:    c.Model,
		}},
	}); err != nil {
		a.log.Warn().Err(err).Msg("首次迁移 AI 配置到 SQLite 失败，回退为读取 config.yaml")
	} else {
		a.log.Info().Msg("已将 config.yaml 中的 AI 配置迁移至本机 SQLite（加密）")
	}
}

// loadAIFromStoreIntoConfig 在启动时把 SQLite 中的 AI 配置载入内存（a.cfg.AI），
// 使 aiClient 等直接使用已保存值；store 未就绪时保持 config.yaml 回退值。
func (a *App) loadAIFromStoreIntoConfig() {
	if a.store == nil {
		return
	}
	applyAIToConfig(a.cfg, a.getAISettings())
}

// currentAIConfig 返回当前生效的 AI 配置（候选列表首项的镜像）。
//
// AI 配置的真相源是本地 SQLite（GetSettings / SaveSettings 都走这里）。
// 早期实现只在 Startup 时把配置载入 a.cfg.AI，此后再保存设置只有「保存动作
// 所在进程」的内存会更新：多开窗口/多开 dev 实例时，其它窗口仍按旧地址请求。
// 因此每次发起 AI 请求前都重新读一次库，保证配置即时生效且跨窗口一致。
func (a *App) currentAIConfig() config.AI {
	if a.store == nil {
		return a.cfg.AI // store 不可用时沿用 config.yaml 回退值
	}
	tmp := *a.cfg
	applyAIToConfig(&tmp, a.getAISettings())
	return tmp.AI
}

// aiTimeout 返回单次 AI 请求的超时。
//
// TimeoutSec <= 0 时回退 60s，与 ai.timeout() 的默认值保持一致；
// 否则 context.WithTimeout(0) 会让请求在发出前就 deadline exceeded。
func (a *App) aiTimeout() time.Duration {
	sec := a.currentAIConfig().TimeoutSec
	if sec <= 0 {
		sec = 60
	}
	return time.Duration(sec) * time.Second
}

// aiEndpoints 把候选列表展开为轮询客户端所需的端点，跳过完全空白的行。
// Index 保留原始下标，供冷却状态准确对回设置页的对应行。
func (a *App) aiEndpoints(s AISettings) []ai.Endpoint {
	out := make([]ai.Endpoint, 0, len(s.Candidates))
	for i, c := range s.Candidates {
		if strings.TrimSpace(c.Model) == "" &&
			strings.TrimSpace(c.BaseURL) == "" &&
			strings.TrimSpace(c.APIKey) == "" {
			continue
		}
		name := strings.TrimSpace(c.Name)
		if name == "" {
			name = fmt.Sprintf("模型 %d", i+1)
		}
		out = append(out, ai.Endpoint{
			Name:  name,
			Index: i,
			Config: config.AI{
				Enabled:    true,
				Protocol:   c.Protocol,
				BaseURL:    c.BaseURL,
				APIKey:     c.APIKey,
				Model:      c.Model,
				TimeoutSec: s.TimeoutSec,
			},
		})
	}
	return out
}

// aiFingerprint 用于判断配置是否变化；变化即重建 Router 并清空冷却，
// 这样用户在设置页改完保存后可以立刻重试刚被限速的模型。
func aiFingerprint(s AISettings, eps []ai.Endpoint) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%t|%d|", s.Enabled, s.TimeoutSec)
	for _, e := range eps {
		fmt.Fprintf(&b, "%s|%s|%s|%s|%s|", e.Name, e.Config.Protocol,
			e.Config.BaseURL, e.Config.APIKey, e.Config.Model)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}

// candidateTestBackoff 是设置页「测试连接」失败后的退避冻结状态。
type candidateTestBackoff struct {
	failures int       // 连续失败次数
	until    time.Time // 本次冻结截止时刻
	reason   string    // 展示在设置页的冻结原因
}

// candidateProbeMeta 记录单个候选最近一次真实连通性探测的元信息。
type candidateProbeMeta struct {
	checkedAt time.Time
	latencyMs int64
	ok        bool
}

// aiTestBackoffMinutes 返回第 failures 次连续失败后的冻结分钟数：
// 1→2、2→4、3→8、4→16、5→32，之后保持 32 分钟。
func aiTestBackoffMinutes(failures int) int {
	if failures < 1 {
		return 0
	}
	minutes := 2
	for i := 1; i < failures && minutes < 32; i++ {
		minutes *= 2
	}
	return minutes
}

func shortAITestMessage(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > 120 {
		return string(r[:120]) + "…"
	}
	return s
}

// noteAITestResult 把一次单候选连通性测试结果记入退避状态：
// 成功即清零解冻；失败按 2/4/8/16/32 分钟逐次加长冻结，并同步到 Router，
// 使批量补全等实际调用立即跳过该候选、改用其它可用模型。
// 所有异常（网络、超时、404、429、鉴权等）一视同仁。
func (a *App) noteAITestResult(index int, ok bool, message string) {
	a.noteAITestResultWithLatency(index, ok, message, 0)
}

func (a *App) noteAITestResultWithLatency(index int, ok bool, message string, latencyMs int64) {
	if index < 0 {
		return
	}
	var until time.Time
	var reason string
	now := time.Now()
	a.aiTestBackoffMu.Lock()
	if a.aiTestBackoff == nil {
		a.aiTestBackoff = map[int]candidateTestBackoff{}
	}
	if a.aiProbeMeta == nil {
		a.aiProbeMeta = map[int]candidateProbeMeta{}
	}
	a.aiProbeMeta[index] = candidateProbeMeta{
		checkedAt: now,
		latencyMs: latencyMs,
		ok:        ok,
	}
	if ok {
		delete(a.aiTestBackoff, index)
	} else {
		cur := a.aiTestBackoff[index]
		cur.failures++
		minutes := aiTestBackoffMinutes(cur.failures)
		cur.until = now.Add(time.Duration(minutes) * time.Minute)
		cur.reason = fmt.Sprintf("测试连接失败（连续 %d 次），冻结 %d 分钟：%s",
			cur.failures, minutes, shortAITestMessage(message))
		a.aiTestBackoff[index] = cur
		until, reason = cur.until, cur.reason
	}
	a.aiTestBackoffMu.Unlock()

	a.aiRouterMu.Lock()
	r := a.aiRouter
	a.aiRouterMu.Unlock()
	if r == nil {
		return // Router 尚未构建时由 ensureAIRouter 兜底注入
	}
	if ok {
		r.Unfreeze(index)
	} else {
		r.Freeze(index, until, reason)
	}
}

func (a *App) resetAIProbeState() {
	a.aiTestBackoffMu.Lock()
	a.aiTestBackoff = map[int]candidateTestBackoff{}
	a.aiProbeMeta = map[int]candidateProbeMeta{}
	a.aiTestBackoffMu.Unlock()
}

// applyAITestBackoffLocked 把仍有效的测试冻结重新注入新建的 Router。
// 调用方需持有 aiRouterMu；本函数自行读取退避表，不与之交叉持锁。
func (a *App) applyAITestBackoffLocked(r *ai.Router) {
	a.aiTestBackoffMu.Lock()
	snapshot := make(map[int]candidateTestBackoff, len(a.aiTestBackoff))
	for k, v := range a.aiTestBackoff {
		snapshot[k] = v
	}
	a.aiTestBackoffMu.Unlock()
	now := time.Now()
	for index, v := range snapshot {
		if v.until.After(now) {
			r.Freeze(index, v.until, v.reason)
		}
	}
}

// ensureAIRouter 返回按当前配置构建的多模型轮询客户端。
// 配置不变时复用同一实例，使限速冷却状态在多次请求之间保留。
func (a *App) ensureAIRouter() (*ai.Router, error) {
	s := a.getAISettings()
	eps := a.aiEndpoints(s)
	fp := aiFingerprint(s, eps)

	a.aiRouterMu.Lock()
	defer a.aiRouterMu.Unlock()
	if a.aiRouter != nil && a.aiRouterFP == fp {
		return a.aiRouter, nil
	}
	if len(eps) == 0 {
		return nil, fmt.Errorf("未配置任何 AI 模型，请在「系统管理 → 设置」中添加至少一个候选")
	}
	r, err := ai.NewRouter(eps)
	if err != nil {
		return nil, err
	}
	a.aiRouter, a.aiRouterFP = r, fp
	a.applyAITestBackoffLocked(r)
	return r, nil
}

// aiClient 按当前配置构造 AI 客户端（多模型轮询 + 限速冷却）。
//
// 返回的是缓存的 *ai.Router（实现 ai.Client），因此 AIInterpretRepo /
// FillPendingInterpretations 等业务入口无需任何改动即可获得失败转移能力。
func (a *App) aiClient() (ai.Client, error) {
	s := a.getAISettings()
	if !s.Enabled {
		return nil, fmt.Errorf("AI 功能未启用，请在「系统管理 → 设置」中开启")
	}
	hasKey := false
	for _, c := range s.Candidates {
		if strings.TrimSpace(c.APIKey) != "" {
			hasKey = true
			break
		}
	}
	if !hasKey {
		return nil, fmt.Errorf("未配置 AI API Key，请在「系统管理 → 设置」中填写")
	}
	return a.ensureAIRouter()
}

// AIInterpretResult 单仓库 AI 解读结果。
type AIInterpretResult struct {
	// Text 模型原始输出（弹窗全文展示）
	Text string `json:"text"`
	// DescriptionZh 解析出的中文简介（写入榜单卡片）
	DescriptionZh string `json:"description_zh"`
	// ProblemSolvedZh 解析出的「解决了什么」（写入榜单卡片）
	ProblemSolvedZh string `json:"problem_solved_zh"`
}

// AIInterpretRepo 对榜单中的某个仓库生成中文解读。
//
// 生成成功后写入两处：
//   - 工作台库的 repo_profiles 表（唯一真相源，与仓库名同一行；写入失败即报错）；
//   - 若该仓库已被收藏，把解读补进收藏记录（best-effort，只补空列）。
//
// 工作台库不可用时无法持久化解读，这里在调用模型之前就明确报错，
// 不再静默写任何 JSON 文件、也不假装成功。
//
// 模型原始全文只在返回的 Text 里给弹窗展示，不落盘、不入库。
func (a *App) AIInterpretRepo(repo, language, description string, stars int64) (AIInterpretResult, error) {
	if a.ts == nil || !a.ts.ProfileZHReady() {
		return AIInterpretResult{}, fmt.Errorf("榜单数据不可用，中文解读无法保存（请检查工作台库路径是否可写）")
	}
	client, err := a.aiClient()
	if err != nil {
		return AIInterpretResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), a.aiTimeout())
	defer cancel()

	interp, err := ai.InterpretRepo(ctx, client, repo, language, description, stars)
	if err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("AI 解读失败")
		return AIInterpretResult{}, err
	}

	if err := a.ts.SetProfileZH(repo, interp.DescriptionZh, interp.ProblemSolvedZh); err != nil {
		a.log.Warn().Str("repo", repo).Err(err).Msg("写入工作台库画像失败")
		return AIInterpretResult{}, fmt.Errorf("保存中文解读到 repo_profiles 失败：%w", err)
	}
	a.syncFavoriteInterpretation(repo, interp.DescriptionZh, interp.ProblemSolvedZh)
	a.log.Info().Str("repo", repo).Msg("AI 解读已生成并写入 repo_profiles")
	return AIInterpretResult{
		Text:            interp.Text,
		DescriptionZh:   interp.DescriptionZh,
		ProblemSolvedZh: interp.ProblemSolvedZh,
	}, nil
}

// FillInterpretResult 批量补全中文解读的结果。
type FillInterpretResult struct {
	// Total 本次处理的仓库数。
	Total int `json:"total"`
	// Succeeded 成功写入解读的仓库数。
	Succeeded int `json:"succeeded"`
	// Failed 失败的仓库数。
	Failed int `json:"failed"`
	// Skipped 因 AI 未启用或缺少原文而跳过的仓库数。
	Skipped int `json:"skipped"`
	// Errors 各仓库的失败原因（repo -> 错误）。
	Errors map[string]string `json:"errors"`
}

// FillPendingInterpretations 为待补写解读的仓库批量生成中文解读。
//
// limit 为本次最多处理的仓库数（<=0 时按默认 20 条）。
// 单个仓库失败不影响其余仓库，失败原因记入 Errors。
//
// 解读只持久化在工作台库的 repo_profiles；写入失败即计入 Failed，
// 不再有 JSON 文件可兜底。已收藏的同一仓库会顺带补空列，
// 让「先收藏后解读」也能显示中文解读。
func (a *App) FillPendingInterpretations(limit int) (FillInterpretResult, error) {
	res := FillInterpretResult{Errors: map[string]string{}}
	if limit <= 0 {
		limit = 20
	}
	if a.ts == nil || !a.ts.ProfileZHReady() {
		return res, fmt.Errorf("榜单数据不可用，中文解读无法保存（请检查工作台库路径是否可写）")
	}
	pending, err := a.ts.PendingProfiles(limit)
	if err != nil {
		return res, err
	}
	return a.fillProfiles(pending)
}

// fillLatestSnapshotInterpretations 一次补完本次抓取快照中所有缺中文解读的仓库。
//
// 与手动批量补全的区别：没有条数上限，且范围严格限定在最新快照日期的仓库，
// 不扫全库历史队列，避免用户刚设置的「一次补全」被更早的无关仓库占满额度。
func (a *App) fillLatestSnapshotInterpretations() (FillInterpretResult, error) {
	res := FillInterpretResult{Errors: map[string]string{}}
	if a.ts == nil || !a.ts.ProfileZHReady() {
		return res, fmt.Errorf("榜单数据不可用，中文解读无法保存（请检查工作台库路径是否可写）")
	}
	date := strings.TrimSpace(a.ts.Meta().LatestDate)
	if date == "" {
		return res, fmt.Errorf("尚无榜单快照，无法执行自动补全")
	}
	pending, err := a.ts.PendingProfilesForDate(date)
	if err != nil {
		return res, err
	}
	return a.fillProfiles(pending)
}

// fillProfiles 按给定待补列表逐条生成解读并写库，供手动批量与抓取后一次补全共用。
func (a *App) fillProfiles(pending []trendstore.PendingProfile) (FillInterpretResult, error) {
	res := FillInterpretResult{Errors: map[string]string{}}
	client, err := a.aiClient()
	if err != nil {
		return res, err
	}
	aiTimeout := a.aiTimeout()

	res.Total = len(pending)
	if len(pending) == 0 {
		return res, nil
	}

	for _, p := range pending {
		// 没有英文原文时模型无从判断，跳过而不是硬编。
		if strings.TrimSpace(p.RawDescription) == "" {
			res.Skipped++
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), aiTimeout)
		interp, err := ai.InterpretRepo(ctx, client, p.Repo, "", p.RawDescription, 0)
		cancel()
		if err != nil {
			res.Failed++
			res.Errors[p.Repo] = err.Error()
			a.log.Warn().Str("repo", p.Repo).Err(err).Msg("批量 AI 解读失败")
			continue
		}
		// repo_profiles 是唯一持久化位置，写不进去就不能算成功。
		if err := a.ts.SetProfileZH(p.Repo, interp.DescriptionZh, interp.ProblemSolvedZh); err != nil {
			res.Failed++
			res.Errors[p.Repo] = "保存解读失败：" + err.Error()
			a.log.Warn().Str("repo", p.Repo).Err(err).Msg("写入工作台库画像失败")
			continue
		}
		a.syncFavoriteInterpretation(p.Repo, interp.DescriptionZh, interp.ProblemSolvedZh)
		res.Succeeded++
	}

	a.log.Info().
		Int("total", res.Total).
		Int("succeeded", res.Succeeded).
		Int("failed", res.Failed).
		Int("skipped", res.Skipped).
		Msg("补全中文解读完成")
	return res, nil
}

// TestAICandidate 用当前表单的候选配置测试单个模型连通性（不依赖是否已保存）。
//
// index 为候选在表单列表中的下标；用户可在「保存设置」之前单独验证某一档
// 密钥与地址是否正确，测试结果通过 noteAITestResult 同步到候选健康状态。
func (a *App) TestAICandidate(index int, s AppSettings) (AITestResult, error) {
	res := AITestResult{Index: index}
	if index < 0 || index >= len(s.AI.Candidates) {
		res.Message = "候选下标越界"
		return res, nil
	}
	c := s.AI.Candidates[index]
	name := strings.TrimSpace(c.Name)
	if name == "" {
		name = strings.TrimSpace(c.Model)
	}
	if name == "" {
		name = fmt.Sprintf("模型 %d", index+1)
	}
	ep := ai.Endpoint{
		Name:  name,
		Index: index,
		Config: config.AI{
			Enabled:    true,
			Protocol:   c.Protocol,
			BaseURL:    c.BaseURL,
			APIKey:     c.APIKey,
			Model:      c.Model,
			TimeoutSec: s.AI.TimeoutSec,
		},
	}
	res = a.testSingleEndpoint(ep, s.AI.TimeoutSec)
	a.noteAITestResultWithLatency(index, res.OK, res.Message, res.LatencyMs)
	a.broadcastAIHealth(false)
	return res, nil
}

// TestAllAICandidates 并行测试所有已配置候选的连通性，逐条返回结果。
//
// 空行（model / baseURL / apiKey 全空）由 aiEndpoints 跳过，不计入结果；
// 各候选独立上下文与超时，互不阻塞，整体耗时约等于最慢的一档而非累加。
func (a *App) TestAllAICandidates(s AppSettings) ([]AITestResult, error) {
	eps := a.aiEndpoints(s.AI)
	if len(eps) == 0 {
		return nil, fmt.Errorf("请至少配置一个模型")
	}
	results := make([]AITestResult, len(eps))
	var wg sync.WaitGroup
	for pos, ep := range eps {
		wg.Add(1)
		go func(pos int, ep ai.Endpoint) {
			defer wg.Done()
			results[pos] = a.testSingleEndpoint(ep, s.AI.TimeoutSec)
			a.noteAITestResultWithLatency(ep.Index, results[pos].OK, results[pos].Message, results[pos].LatencyMs)
		}(pos, ep)
	}
	wg.Wait()
	a.broadcastAIHealth(false)
	return results, nil
}

// AIModelStatus 设置页展示的候选模型状态。
type AIModelStatus struct {
	Index         int    `json:"index"`
	Name          string `json:"name"`
	Model         string `json:"model"`
	Available     bool   `json:"available"`
	Checked       bool   `json:"checked"`
	LastCheckedAt string `json:"lastCheckedAt"`
	LastLatencyMs int64  `json:"lastLatencyMs"`
	CooldownUntil string `json:"cooldownUntil"`
	Reason        string `json:"reason"`
}

// AITestResult 单个候选的连通性测试结果。
//
// 设置页「每个候选旁测试」与「一键测试所有模型」共用：ok 为 true 表示连通正常，
// 失败原因放在 Message 中（不通过 error 返回），便于批量测试时逐条展示各自结果，
// 而不是被第一条失败中断。
type AITestResult struct {
	Index     int    `json:"index"`
	Name      string `json:"name"`
	Model     string `json:"model"`
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
	LatencyMs int64  `json:"latencyMs"`
}

// testSingleEndpoint 用临时客户端测试单个端点连通性。
//
// 自身不碰主 Router 的冷却表；冻结由调用方通过 noteAITestResult 统一处理
// （一键测试会并行调用，集中记录避免重复计数）。
// 返回结构里带上候选名与耗时，便于前端逐条回显。
func (a *App) testSingleEndpoint(ep ai.Endpoint, timeoutSec int) AITestResult {
	return a.testSingleEndpointCtx(context.Background(), ep, timeoutSec)
}

func (a *App) testSingleEndpointCtx(parent context.Context, ep ai.Endpoint, timeoutSec int) AITestResult {
	start := time.Now()
	res := AITestResult{Index: ep.Index, Name: ep.Name, Model: ep.Config.Model}
	client, err := ai.New(ep.Config)
	if err != nil {
		res.Message = err.Error()
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	sec := timeoutSec
	if sec <= 0 {
		sec = 60 // 与 ai.timeout() 默认值一致，避免 0 秒超时
	}
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, time.Duration(sec)*time.Second)
	defer cancel()
	reply, err := client.Chat(ctx, []ai.Message{
		{Role: "user", Content: "请只回复「连接正常」四个字，不要多余内容。"},
	})
	res.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		res.Message = err.Error()
		return res
	}
	res.OK = true
	res.Message = reply
	return res
}

// GetAIModelStatus 返回每个候选当前的可用 / 冷却状态与最近探测元信息。
//
// 冷却包括限速与「测试连接失败」的退避冻结，均为进程内存状态，
// 重启应用后自动清空；配置尚未就绪时返回「全部可用（未探测）」而不是报错，
// 避免 AI 未启用时设置页整体加载失败。
func (a *App) GetAIModelStatus() []AIModelStatus {
	s := a.getAISettings()
	out := make([]AIModelStatus, len(s.Candidates))
	for i, c := range s.Candidates {
		name := strings.TrimSpace(c.Name)
		if name == "" {
			name = strings.TrimSpace(c.Model)
		}
		if name == "" {
			name = fmt.Sprintf("模型 %d", i+1)
		}
		out[i] = AIModelStatus{Index: i, Name: name, Model: c.Model, Available: true}
	}
	if r, err := a.ensureAIRouter(); err == nil {
		for _, st := range r.Status() {
			if st.Index < 0 || st.Index >= len(out) {
				continue
			}
			out[st.Index].Available = st.Available
			out[st.Index].CooldownUntil = st.CooldownUntil
			out[st.Index].Reason = st.Reason
		}
	}
	// 测试失败冻结与最近探测记录是最终真相源：Router 尚未初始化或重建失败时也能如实反映。
	a.aiTestBackoffMu.Lock()
	now := time.Now()
	for index, m := range a.aiProbeMeta {
		if index < 0 || index >= len(out) {
			continue
		}
		out[index].Checked = true
		out[index].LastCheckedAt = m.checkedAt.Format(time.RFC3339)
		out[index].LastLatencyMs = m.latencyMs
	}
	for index, b := range a.aiTestBackoff {
		if index < 0 || index >= len(out) || !b.until.After(now) {
			continue
		}
		out[index].Available = false
		out[index].CooldownUntil = b.until.Format(time.RFC3339)
		out[index].Reason = b.reason
	}
	a.aiTestBackoffMu.Unlock()
	return out
}

// ClearAICooldowns 手动解除所有模型的限速冷却（设置页「清除冷却」按钮）。
func (a *App) ClearAICooldowns() {
	a.aiRouterMu.Lock()
	a.aiTestBackoffMu.Lock()
	a.aiTestBackoff = map[int]candidateTestBackoff{}
	// 仅清理失败探测记录，使刚解冻的候选回到「待检测」；已验证正常的候选保留其探测记录。
	for idx, m := range a.aiProbeMeta {
		if !m.ok {
			delete(a.aiProbeMeta, idx)
		}
	}
	a.aiTestBackoffMu.Unlock()
	if a.aiRouter != nil {
		a.aiRouter.Clear()
	}
	a.aiRouterMu.Unlock()
	a.broadcastAIHealth(false)
}

// ---------------------------------------------------------------------------
// 后台自动采集的实现见 trend_auto_update.go
// ---------------------------------------------------------------------------

// OpenExternalLink 用系统默认浏览器打开外部链接。
//
// 前端点击仓库地址时调用，替代 window.open（Wails 内嵌 WebView 中行为不可控）。
func (a *App) OpenExternalLink(url string) error {
	if a.ctx == nil {
		return fmt.Errorf("应用尚未启动完成")
	}
	if err := validateExternalURL(url); err != nil {
		return err
	}
	a.log.Info().Str("url", url).Msg("打开外部链接")
	wailsruntime.BrowserOpenURL(a.ctx, url)
	return nil
}

// validateExternalURL 只允许 http/https，避免非预期协议被交给系统处理。
func validateExternalURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("链接为空")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("链接格式不正确: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("不支持的协议 %q，仅允许 http/https", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("链接缺少主机名")
	}
	return nil
}

// ---------------------------------------------------------------------------
// 监听端口 API
// ---------------------------------------------------------------------------

// ListListeningPorts 采集本机当前所有监听端口。
//
// 每次调用都实时采集，不缓存：端口状态变化频繁，缓存只会带来过期数据。
// 返回结果包含记录列表与本轮汇总统计。
func (a *App) ListListeningPorts() (ports.Snapshot, error) {
	snap, err := a.ports.List()
	if err != nil {
		a.log.Warn().Err(err).Msg("采集监听端口失败")
		return snap, err
	}
	a.log.Debug().
		Int("total", snap.Summary.Total).
		Int("exposed", snap.Summary.Exposed).
		Int64("elapsedMs", snap.Summary.ElapsedMS).
		Msg("监听端口采集完成")
	return snap, nil
}

// ---------------------------------------------------------------------------
// GPU 监控 API
// ---------------------------------------------------------------------------

// GetGpuSnapshot 采集一次 GPU 指标与进程占用。
//
// 前端按 1 秒轮询调用。服务端带 800ms 节流：间隔内的重复调用直接返回缓存，
// 不会重复读性能计数器。返回的 history 是最近若干采样点（含断档前数据），
// 前端按每个点的 time 映射到 windowSec 秒的窗口上绘制，断档会自然留白。
func (a *App) GetGpuSnapshot() (gpu.Snapshot, error) {
	snap, err := a.gpu.Snapshot()
	if err != nil {
		// GPU 采集失败不影响应用可用性：把原因透给前端展示
		a.log.Warn().Err(err).Msg("采集 GPU 指标失败")
		return snap, err
	}
	return snap, nil
}

// KillGpuProcess 结束占用 GPU 的指定进程。
//
// 用户在 GPU 监控页点击「关闭进程」时调用。返回结构化结果（成功/失败/被拒绝），
// 不抛异常，便于前端直接展示文案；后端已对系统关键进程与工作台自身做防护。
func (a *App) KillGpuProcess(pid int) (gpu.KillResult, error) {
	res, err := a.gpu.KillProcess(pid)
	if err != nil {
		a.log.Warn().Int("pid", pid).Err(err).Msg("结束 GPU 进程失败")
	}
	return res, err
}

// ---------------------------------------------------------------------------
// GPU 进程监控 API（GPU 监控页「占用 GPU 的程序」操作列）
// ---------------------------------------------------------------------------

// SetGpuMonitor 启动或重新配置某个进程的 GPU 监控。
//
// 采样在 Go 侧后台 goroutine 里跑，切走选项卡 / 隐藏窗口时曲线不断档；
// 同一 PID 重复调用（改采样间隔或有效区间）保留已采到的历史，换 PID 则归档
// 旧会话。intervalMS 默认 1000（下限 1000、上限 60000），
// windowSec 默认 900（下限 60、上限 86400）。
func (a *App) SetGpuMonitor(pid int, intervalMS int, windowSec int) gpu.MonitorState {
	if a.gpu == nil {
		return gpu.MonitorState{Message: "GPU 服务未初始化"}
	}
	return a.gpu.StartGPUMonitor(pid, intervalMS, windowSec, a.gpuMonitorDeps())
}

// GetGpuMonitor 增量拉取 GPU 监控数据：只返回 since（Unix 毫秒）之后的采样点。
func (a *App) GetGpuMonitor(since int64) gpu.MonitorData {
	if a.gpu == nil {
		return gpu.MonitorData{
			State:  gpu.MonitorState{Message: "GPU 服务未初始化"},
			Points: []gpu.MonitorPoint{},
		}
	}
	return a.gpu.GPUMonitorData(since)
}

// StopGpuMonitor 暂停后台采样（关闭监控抽屉时调用），历史不清零。
func (a *App) StopGpuMonitor() gpu.MonitorState {
	if a.gpu == nil {
		return gpu.MonitorState{Message: "GPU 服务未初始化"}
	}
	return a.gpu.StopGPUMonitor()
}

// ResetGpuMonitor 清空指定进程已采到的历史（前端「重新采样」）。
func (a *App) ResetGpuMonitor(pid int) gpu.MonitorState {
	if a.gpu == nil {
		return gpu.MonitorState{Message: "GPU 服务未初始化"}
	}
	return a.gpu.ResetGPUMonitor(pid)
}

// gpuMonitorDeps 组装 GPU 监控所需的进程侧读数。
//
// 目标进程的 CPU / 内存来自 internal/processes 的聚合快照，与进程资源页共用
// 同一份 CPU 差值基线；gpu 包本身不依赖进程包，因此以回调注入。
// 顺带取一次物理内存总量与逻辑核数，作为仪表盘占比的分母。
func (a *App) gpuMonitorDeps() gpu.MonitorDeps {
	deps := gpu.MonitorDeps{}
	if a.procs == nil {
		return deps
	}
	snap := a.procs.Snapshot(a.processGPUContext())
	deps.TotalMemoryBytes = snap.Host.TotalMemoryBytes
	deps.LogicalCPUs = snap.Host.LogicalCPUs
	deps.Proc = func(pid int) gpu.MonitorProc {
		cur := a.procs.Snapshot(a.processGPUContext())
		for i := range cur.Apps {
			for _, d := range cur.Apps[i].Processes {
				if d.PID == pid {
					return gpu.MonitorProc{
						Name:        cur.Apps[i].Name,
						CPUPercent:  d.CPUPercent,
						MemoryBytes: d.MemoryBytes,
						Present:     true,
					}
				}
			}
		}
		// 进程已退出：前端据此把进程级折线断开并归零
		return gpu.MonitorProc{}
	}
	return deps
}
