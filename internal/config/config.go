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
// 数据由 Agent 侧采集脚本（trendshift-data/scripts/run_sync.py）生成，
// 桌面应用既可以直接读取导出的 JSON 快照（RefreshTrendData），
// 也可以通过 UpdateTrendData 反向驱动该脚本重新采集。
type TrendShift struct {
	// SnapshotPath 快照 JSON 的绝对路径；为空则用内置默认路径
	SnapshotPath string `mapstructure:"snapshotPath"`
	// PythonBin 运行采集脚本的 Python 解释器；为空用 "python"
	PythonBin string `mapstructure:"pythonBin"`
	// RunScript 采集脚本（run_sync.py）的绝对路径；为空则按快照路径推导
	RunScript string `mapstructure:"runScript"`
	// AutoRefreshMinutes 自动采集间隔（分钟）；<=0 表示关闭自动更新
	AutoRefreshMinutes int `mapstructure:"autoRefreshMinutes"`
}

// DB 本地数据库配置（重构后的双库层）。
//
//   - SQLitePath：配置/密钥/日记本库（纯 Go，modernc.org/sqlite，无 CGO）。
//   - DuckDBPath：榜单/分析库（CGO 绑定，取代外部 Python 采集）。
//
// 两者路径都写在 config.yaml 的 db 段；为空时各自回退到默认路径。
type DB struct {
	// SQLitePath 配置库（含加密密钥、日记本）路径；为空用默认 ./workbench.db
	SQLitePath string `mapstructure:"sqlitePath"`
	// DuckDBPath 分析/榜单库路径；为空用默认 ./trendshift.duckdb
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
	// MaxTokens 单次生成的最大 token 数
	MaxTokens int `mapstructure:"maxTokens"`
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
			PythonBin:          "python",
			RunScript:          "",
			AutoRefreshMinutes: 0,
		},
		DB: DB{
			SQLitePath: "",
			DuckDBPath: "",
		},
		AI: AI{
			Enabled:    false,
			Protocol:  "openai",
			BaseURL:   "",
			APIKey:    "",
			Model:     "",
			MaxTokens: 1024,
			TimeoutSec: 60,
		},
	}
}

// 各协议的默认接口地址与默认模型（BaseURL / Model 为空时回退到此）。
const (
	DefaultOpenAIBaseURL   = "https://api.openai.com/v1"
	DefaultOpenAIModel     = "gpt-4o-mini"
	DefaultAnthropicBaseURL = "https://api.anthropic.com"
	DefaultAnthropicModel   = "claude-3-5-haiku-latest"
	DefaultGeminiBaseURL    = "https://generativelanguage.googleapis.com"
	DefaultGeminiModel      = "gemini-1.5-flash"
)

// Protocol 常量。
const (
	ProtocolOpenAI   = "openai"
	ProtocolAnthropic = "anthropic"
	ProtocolGemini   = "gemini"
)

// 双库默认路径（config.yaml 中 db.sqlitePath / db.duckdbPath 为空时回退）。
//
// 默认相对路径以「当前工作目录」为基准。桌面应用双击启动时 cwd 为 exe 所在目录
// （build/bin），因此默认库文件会落在 exe 旁边；若需固定位置，请在 config.yaml 显式配置。
const (
	DefaultSQLiteDBPath = "./workbench.db"
	DefaultDuckDBPath   = "./trendshift.duckdb"
)

// ResolveSQLitePath 返回配置库（SQLite）文件的实际路径。
//
// viper 在 Load 阶段已将配置文件与环境变量（WORKBENCH_DB_SQLITEPATH）按
// 「环境变量 > 配置文件 > 默认值」合并进结构体字段，因此本方法只需在字段为空时
// 回退到内置默认路径（./workbench.db）。
func (c *Config) ResolveSQLitePath() string {
	return resolveDBPath(c.DB.SQLitePath, DefaultSQLiteDBPath)
}

// ResolveDuckDBPath 返回分析/榜单库（DuckDB）文件的实际路径。
//
// 解析逻辑同 ResolveSQLitePath：viper 已合并环境变量（WORKBENCH_DB_DUCKDBPATH）
// 与配置文件，本方法仅做空值回退到默认 ./trendshift.duckdb。
func (c *Config) ResolveDuckDBPath() string {
	return resolveDBPath(c.DB.DuckDBPath, DefaultDuckDBPath)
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
	v.SetDefault("trendshift.pythonBin", def.TrendShift.PythonBin)
	v.SetDefault("trendshift.runScript", def.TrendShift.RunScript)
	v.SetDefault("trendshift.autoRefreshMinutes", def.TrendShift.AutoRefreshMinutes)
	v.SetDefault("db.sqlitePath", def.DB.SQLitePath)
	v.SetDefault("db.duckdbPath", def.DB.DuckDBPath)
	v.SetDefault("ai.enabled", def.AI.Enabled)
	v.SetDefault("ai.protocol", def.AI.Protocol)
	v.SetDefault("ai.baseURL", def.AI.BaseURL)
	v.SetDefault("ai.apiKey", def.AI.APIKey)
	v.SetDefault("ai.model", def.AI.Model)
	v.SetDefault("ai.maxTokens", def.AI.MaxTokens)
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
	if c.TrendShift.PythonBin == "" {
		c.TrendShift.PythonBin = "python"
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
	if c.AI.MaxTokens <= 0 {
		c.AI.MaxTokens = 1024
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
// 持久化 ai 全量字段与 trendshift 全量字段：
// 其余字段继续走默认值/环境变量，由 Load 的「文件覆盖默认值」机制自动合并，
// 避免整结构体序列化带来的键名（camelCase）与 mapstructure 不一致问题。
//
// 注意：APIKey 等敏感字段会以明文形式落盘到本地配置文件，
// 请勿将包含密钥的配置文件提交到版本库。
func (c *Config) Save() error {
	if c.ConfigFilePath == "" {
		return fmt.Errorf("未确定配置文件路径，无法保存")
	}
	doc := map[string]any{
		"trendshift": map[string]any{
			"snapshotPath":       c.TrendShift.SnapshotPath,
			"pythonBin":          c.TrendShift.PythonBin,
			"runScript":          c.TrendShift.RunScript,
			"autoRefreshMinutes": c.TrendShift.AutoRefreshMinutes,
		},
		"ai": map[string]any{
			"enabled":     c.AI.Enabled,
			"protocol":    c.AI.Protocol,
			"baseURL":     c.AI.BaseURL,
			"apiKey":      c.AI.APIKey,
			"model":       c.AI.Model,
			"maxTokens":   c.AI.MaxTokens,
			"timeoutSec":  c.AI.TimeoutSec,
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
