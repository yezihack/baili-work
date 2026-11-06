// Package config 基于 viper 提供配置加载能力。
//
// 配置查找顺序（后者覆盖前者）：
//  1. 内置默认值
//  2. 配置文件（显式 --config 指定，或依次在 .、./configs 下查找 config.yaml/toml/json）
//  3. 环境变量（前缀 WORKBENCH_，层级用下划线连接，如 WORKBENCH_APP_WIDTH）
//  4. 命令行传入的覆盖项（由调用方通过 Apply* 方法显式设置）
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// App 应用窗口与外观配置。
type App struct {
	Name      string `mapstructure:"name"`
	Title     string `mapstructure:"title"`
	Width     int    `mapstructure:"width"`
	Height    int    `mapstructure:"height"`
	MinWidth  int    `mapstructure:"minWidth"`
	MinHeight int    `mapstructure:"minHeight"`
	Debug     bool   `mapstructure:"debug"`
}

// Log 日志配置。
type Log struct {
	// Level 可选：trace/debug/info/warn/error/fatal
	Level string `mapstructure:"level"`
	// Format 可选：console（开发）/ json（生产）
	Format string `mapstructure:"format"`
	// File 日志文件路径，为空则输出到标准输出
	File string `mapstructure:"file"`
}

// UI 界面偏好配置，供前端读取。
type UI struct {
	// SidebarWidth 左侧导航默认宽度（像素）
	SidebarWidth int `mapstructure:"sidebarWidth"`
	// SidebarCollapsed 启动时是否折叠左侧导航
	SidebarCollapsed bool `mapstructure:"sidebarCollapsed"`
	// HomeViewKey 首页选项卡对应的视图键
	HomeViewKey string `mapstructure:"homeViewKey"`
}

// TrendShift 榜单数据源配置。
//
// 数据由应用内置的 Go 采集器（internal/collector）抓取，写入 DuckDB；
// 桌面应用优先直读 DuckDB，JSON 快照仅作兼容兜底。
//
// 原有的 pythonBin / runScript（外部 Python 采集脚本）已随 P3 的 Go 采集器
// 落地而移除——采集不再依赖外部进程。旧配置文件里的这两个键会被静默忽略
// （viper 未启用 ErrorUnused），不影响加载；P5 统一清理 config.yaml 时
// 会从示例文件中移除相关说明。
type TrendShift struct {
	// SnapshotPath 快照 JSON 的绝对路径；为空则用内置默认路径。
	// 仅作 DuckDB 不可用时的兜底读取路径。
	SnapshotPath string `mapstructure:"snapshotPath"`
	// AutoRefreshMinutes 自动采集间隔（分钟）；<=0 表示关闭自动更新
	AutoRefreshMinutes int `mapstructure:"autoRefreshMinutes"`
	// DuckDBPath 分析/榜单库（DuckDB）路径 —— spec D4 约定的配置键。
	//
	// 与 DB.DuckDBPath 是同一个东西的两种写法，此处为兼容 spec D4 / ticket 03
	// 而保留的别名：ResolveDuckDBPath 按「db.duckdbPath > trendshift.duckdbPath > 默认」
	// 取值，两者只配其一即可（db 段优先）。
	DuckDBPath string `mapstructure:"duckdbPath"`
}

// DB 本地数据库配置（统一库层）。
//
//   - SQLitePath：统一 SQLite 库（纯 Go，modernc.org/sqlite，无 CGO），
//     承载配置 / 密钥 / 日记本 / TODO / 收藏全部业务表。
//   - DuckDBPath：榜单 / 分析库（CGO 绑定），引擎不同，单独文件。
//
// 两者路径都写在 config.yaml 的 db 段；为空时各自回退到 ./data 下的默认路径。
type DB struct {
	// SQLitePath 统一 SQLite 库路径；为空用默认 ./data/workbench.db
	SQLitePath string `mapstructure:"sqlitePath"`
	// DuckDBPath 分析/榜单库路径；为空用默认 ./data/trendshift.duckdb
	DuckDBPath string `mapstructure:"duckdbPath"`
}

// AI 大模型接入配置。
//
// 支持多协议（protocol）：
//   - openai    OpenAI /v1/chat/completions 兼容协议（覆盖 OpenAI 及 DeepSeek、通义千问、智谱、Kimi 等国内厂商）
//   - anthropic Anthropic /v1/messages 协议（Claude）
//   - gemini    Google Gemini generateContent 协议
//
// BaseURL 为空时按协议使用官方默认地址；APIKey 等敏感字段仅保存在本地配置文件中。
type AI struct {
	// Enabled 是否启用 AI 能力（前端「AI 解读」等功能的开关）
	Enabled bool `mapstructure:"enabled"`
	// Protocol 协议类型：openai / anthropic / gemini
	Protocol string `mapstructure:"protocol"`
	// BaseURL 接口基址；为空时使用协议默认官方地址
	BaseURL string `mapstructure:"baseURL"`
	// APIKey 鉴权密钥（仅存本地）
	APIKey string `mapstructure:"apiKey"`
	// Model 模型标识；为空时使用协议默认模型
	Model string `mapstructure:"model"`
	// TimeoutSec 单次请求超时（秒）
	TimeoutSec int `mapstructure:"timeoutSec"`
}

// Config 配置根节点。
type Config struct {
	App        App        `mapstructure:"app"`
	Log        Log        `mapstructure:"log"`
	UI         UI         `mapstructure:"ui"`
	TrendShift TrendShift `mapstructure:"trendshift"`
	DB         DB         `mapstructure:"db"`
	AI         AI         `mapstructure:"ai"`
	// ConfigFilePath 本次加载所用的配置文件路径（用于 Save 写回）；不来自配置文件本身
	ConfigFilePath string `mapstructure:"-"`
}

const envPrefix = "WORKBENCH"

// Default 返回内置默认配置。
func Default() *Config {
	return &Config{
		App: App{
			Name:      "workbench",
			Title:     "百里觅码工作台",
			Width:     1360,
			Height:    860,
			MinWidth:  1080,
			MinHeight: 680,
			Debug:     false,
		},
		Log: Log{
			Level:  "info",
			Format: "console",
		},
		UI: UI{
			SidebarWidth:     248,
			SidebarCollapsed: false,
			HomeViewKey:      "home",
		},
		TrendShift: TrendShift{
			AutoRefreshMinutes: 0,
			DuckDBPath:         "",
		},
		DB: DB{
			SQLitePath: "",
			DuckDBPath: "",
		},
		AI: AI{
			Enabled:    false,
			Protocol:   "openai",
			BaseURL:    "",
			APIKey:     "",
			Model:      "",
			TimeoutSec: 60,
		},
	}
}

// 各协议的默认接口地址与默认模型（BaseURL / Model 为空时回退到此）。
const (
	DefaultOpenAIBaseURL    = "https://api.openai.com/v1"
	DefaultOpenAIModel      = "gpt-4o-mini"
	DefaultAnthropicBaseURL = "https://api.anthropic.com"
	DefaultAnthropicModel   = "claude-3-5-haiku-latest"
	DefaultGeminiBaseURL    = "https://generativelanguage.googleapis.com"
	DefaultGeminiModel      = "gemini-1.5-flash"
)

// Protocol 常量。
const (
	ProtocolOpenAI    = "openai"
	ProtocolAnthropic = "anthropic"
	ProtocolGemini    = "gemini"
)

// 统一数据库默认路径（config.yaml 中 db.sqlitePath / db.duckdbPath 为空时回退）。
//
// 所有数据库文件统一放在 ./data 目录下：SQLite 单库承载 settings / secrets /
// journal / todos / favorites 全部业务表；DuckDB 引擎不同，单独一个文件。
// 默认相对路径以「当前工作目录」为基准，应用启动时会自动创建 data/ 目录。
// 桌面应用双击启动时 cwd 为 exe 所在目录（build/bin），因此默认库文件会落在
// exe 旁边的 data/ 下；若需固定位置，请在 config.yaml 显式配置。
const (
	DefaultSQLiteDBPath = "./data/workbench.db"
	DefaultDuckDBPath   = "./data/trendshift.duckdb"
)

// ResolveSQLitePath 返回配置库（SQLite）文件的实际路径。
//
// viper 在 Load 阶段已将配置文件与环境变量（WORKBENCH_DB_SQLITEPATH）按
// 「环境变量 > 配置文件 > 默认值」合并进结构体字段，因此本方法只需在字段为空时
// 回退到内置默认路径（./data/workbench.db）。
func (c *Config) ResolveSQLitePath() string {
	return resolveDBPath(c.DB.SQLitePath, DefaultSQLiteDBPath)
}

// ResolveDuckDBPath 返回分析/榜单库（DuckDB）文件的实际路径。
//
// 优先级：db.duckdbPath > trendshift.duckdbPath（spec D4 的原始写法）> 默认。
//
// 两个配置键都可用，且各自都能被环境变量覆盖：
//
//	db.duckdbPath           ← WORKBENCH_DB_DUCKDBPATH
//	trendshift.duckdbPath   ← WORKBENCH_TRENDSHIFT_DUCKDB
//
// viper 的 AutomaticEnv 只认「键路径 → 下划线」这一种映射，对 trendshift.duckdbPath
// 会去找 WORKBENCH_TRENDSHIFT_DUCKDBPATH 而非 spec 写的 WORKBENCH_TRENDSHIFT_DUCKDB，
// 故在此显式 BindEnv 两个名字，两个环境变量都能生效。
func (c *Config) ResolveDuckDBPath() string {
	if c.DB.DuckDBPath != "" {
		return c.DB.DuckDBPath
	}
	if c.TrendShift.DuckDBPath != "" {
		return c.TrendShift.DuckDBPath
	}
	return DefaultDuckDBPath
}

// resolveDBPath 在字段为空时回退到内置默认路径，否则原样返回。
func resolveDBPath(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

// Load 加载配置。path 为空时按默认查找顺序搜索配置文件；文件不存在不算错误。
func Load(path string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	// 1. 默认值
	def := Default()
	v.SetDefault("app.name", def.App.Name)
	v.SetDefault("app.title", def.App.Title)
	v.SetDefault("app.width", def.App.Width)
	v.SetDefault("app.height", def.App.Height)
	v.SetDefault("app.minWidth", def.App.MinWidth)
	v.SetDefault("app.minHeight", def.App.MinHeight)
	v.SetDefault("app.debug", def.App.Debug)
	v.SetDefault("log.level", def.Log.Level)
	v.SetDefault("log.format", def.Log.Format)
	v.SetDefault("log.file", def.Log.File)
	v.SetDefault("ui.sidebarWidth", def.UI.SidebarWidth)
	v.SetDefault("ui.sidebarCollapsed", def.UI.SidebarCollapsed)
	v.SetDefault("ui.homeViewKey", def.UI.HomeViewKey)
	v.SetDefault("trendshift.snapshotPath", def.TrendShift.SnapshotPath)
	v.SetDefault("trendshift.autoRefreshMinutes", def.TrendShift.AutoRefreshMinutes)
	v.SetDefault("trendshift.duckdbPath", def.TrendShift.DuckDBPath)
	v.SetDefault("db.sqlitePath", def.DB.SQLitePath)
	v.SetDefault("db.duckdbPath", def.DB.DuckDBPath)
	v.SetDefault("ai.enabled", def.AI.Enabled)
	v.SetDefault("ai.protocol", def.AI.Protocol)
	v.SetDefault("ai.baseURL", def.AI.BaseURL)
	v.SetDefault("ai.apiKey", def.AI.APIKey)
	v.SetDefault("ai.model", def.AI.Model)
	v.SetDefault("ai.timeoutSec", def.AI.TimeoutSec)

	// 2. 配置文件
	if path != "" {
		v.SetConfigFile(path)
	} else {
		v.SetConfigName("config")
		v.AddConfigPath(".")
		v.AddConfigPath("./configs")
		v.AddConfigPath("$HOME/.workbench")
	}

	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if path != "" {
			return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
		}
		if !isNotFound(err, &notFound) {
			return nil, fmt.Errorf("解析配置文件失败: %w", err)
		}
		// 未找到配置文件时静默降级为默认值
	}

	// 3. 环境变量
	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	// spec D4 约定 trendshift.duckdbPath 的环境变量名是 WORKBENCH_TRENDSHIFT_DUCKDB，
	// 而 AutomaticEnv 的键路径映射会去找 WORKBENCH_TRENDSHIFT_DUCKDBPATH。
	// 这里把两个名字都绑上，两个写法都能生效。
	_ = v.BindEnv("trendshift.duckdbPath", "WORKBENCH_TRENDSHIFT_DUCKDB")
	_ = v.BindEnv("db.duckdbPath", "WORKBENCH_DB_DUCKDBPATH")

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("反序列化配置失败: %w", err)
	}

	// 记录本次实际使用的配置文件路径，供 Save() 写回；
	// 若未找到任何文件（纯默认值 / 仅环境变量），则默认回落到 ./configs/config.yaml。
	if used := v.ConfigFileUsed(); used != "" {
		cfg.ConfigFilePath = used
	} else {
		cfg.ConfigFilePath = "./configs/config.yaml"
	}

	cfg.normalize()
	return &cfg, nil
}

func isNotFound(err error, target *viper.ConfigFileNotFoundError) bool {
	if _, ok := err.(viper.ConfigFileNotFoundError); ok {
		return true
	}
	_ = target
	return strings.Contains(err.Error(), "Config File \"config\" Not Found")
}

// yamlMarshal 对 yaml.v3 的薄封装，集中在一处便于以后替换序列化实现。
func yamlMarshal(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

// normalize 修正非法或缺失的关键字段。
func (c *Config) normalize() {
	if c.App.Name == "" {
		c.App.Name = "workbench"
	}
	if c.App.Title == "" {
		c.App.Title = "百里觅码工作台"
	}
	if c.App.Width <= 0 {
		c.App.Width = 1360
	}
	if c.App.Height <= 0 {
		c.App.Height = 860
	}
	if c.App.MinWidth <= 0 {
		c.App.MinWidth = 1080
	}
	if c.App.MinHeight <= 0 {
		c.App.MinHeight = 680
	}
	if c.Log.Level == "" {
		c.Log.Level = "info"
	}
	if c.Log.Format == "" {
		c.Log.Format = "console"
	}
	if c.UI.SidebarWidth <= 0 || c.UI.SidebarWidth > 600 {
		c.UI.SidebarWidth = 248
	}
	if c.UI.HomeViewKey == "" {
		c.UI.HomeViewKey = "home"
	}
	if c.TrendShift.AutoRefreshMinutes < 0 {
		c.TrendShift.AutoRefreshMinutes = 0
	}
	switch c.AI.Protocol {
	case ProtocolOpenAI, ProtocolAnthropic, ProtocolGemini:
		// 合法协议，保持
	default:
		c.AI.Protocol = ProtocolOpenAI
	}
	if c.AI.TimeoutSec <= 0 {
		c.AI.TimeoutSec = 60
	}
	if c.App.MinWidth > c.App.Width {
		c.App.MinWidth = c.App.Width
	}
	if c.App.MinHeight > c.App.Height {
		c.App.MinHeight = c.App.Height
	}
}

// Normalize 对配置做修正（导出方法，供其他包调用）。
func (c *Config) Normalize() {
	c.normalize()
}

// Save 将当前配置中「用户可编辑」的部分写回 ConfigFilePath（YAML 格式）。
//
// 仅持久化 trendshift 全量字段 + db 段：AI 配置（含 API Key）自 P1 起改存本地 SQLite
// （data/workbench.db），密钥以 AES-GCM 密文落库，明文不再写入本文件，因此此处不再写 ai 段。
// db 段必须一起写回：桌面应用双击启动时库文件默认落在 exe 旁边，用户通常会显式
// 配置绝对路径，若这里漏写，用户在设置页保存一次就会把路径配置抹掉。
// 其余字段继续走默认值/环境变量，由 Load 的「文件覆盖默认值」机制自动合并，
// 避免整结构体序列化带来的键名（camelCase）与 mapstructure 不一致问题。
func (c *Config) Save() error {
	if c.ConfigFilePath == "" {
		return fmt.Errorf("未确定配置文件路径，无法保存")
	}
	doc := map[string]any{
		"trendshift": map[string]any{
			"snapshotPath":       c.TrendShift.SnapshotPath,
			"autoRefreshMinutes": c.TrendShift.AutoRefreshMinutes,
			"duckdbPath":         c.TrendShift.DuckDBPath,
		},
		"db": map[string]any{
			"sqlitePath": c.DB.SQLitePath,
			"duckdbPath": c.DB.DuckDBPath,
		},
	}
	data, err := yamlMarshal(doc)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	dir := filepath.Dir(c.ConfigFilePath)
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("创建配置目录失败: %w", err)
		}
	}
	if err := os.WriteFile(c.ConfigFilePath, data, 0o644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	return nil
}

// EnableDebug 开启调试模式（命令行覆盖项）。
func (c *Config) EnableDebug() {
	c.App.Debug = true
	if c.Log.Level == "info" {
		c.Log.Level = "debug"
	}
	if c.Log.Format == "json" {
		c.Log.Format = "console"
	}
}
