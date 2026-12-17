// Package config 基于 viper 提供配置加载能力。
//
// 配置查找顺序（后者覆盖前者）：
//  1. 内置默认值
//  2. 配置文件（显式 --config 指定，或依次在 ~/.bailiwork、.、./configs 下查找）
//  3. 环境变量（前缀 BAILI_WORK_，层级用下划线连接，如 BAILI_WORK_APP_WIDTH）
//  4. 命令行传入的覆盖项（由调用方通过 Apply* 方法显式设置）
//
// 用户数据目录（~/.bailiwork）是可写配置的最终落点：安装包双击运行时 cwd 为
// 只读的安装目录，Save() 必须能写回用户自己的目录。源码根目录的 . / ./configs
// 仅作为兼容旧布局的兜底读取位置。
package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"

	"github.com/yezihack/baili-work/internal/userdir"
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
	// Theme 界面主题模式；可选 "dark" / "light" / "auto"（按日出日落自动切换），默认 auto
	Theme string `mapstructure:"theme"`
	// Locale 界面语言模式；可选 "auto"（跟随系统）/ "zh-CN" / "en" / "ja"，默认 auto
	Locale string `mapstructure:"locale"`
}

// TrendShift 榜单配置。
//
// 数据由应用内置的 Go 采集器（internal/collector）抓取，写入工作台库
// （~/.bailiwork/baili-work.db）的 snapshots / repo_profiles 表，桌面应用直读同一个库。
// 旧配置文件里不再使用的历史键会被 viper 静默忽略，不影响加载。
//
// 数据与配置统一位于用户目录 ~/.bailiwork：baili-work.db（工作台库）、
// config.yaml、process-names.zh.json、notes/assets/、backups/、logs/。
type TrendShift struct {
	// AutoRefreshMinutes 启动后延迟采集的分钟数；<=0 关闭；当天成功更新过则跳过（含手动更新）
	AutoRefreshMinutes int `mapstructure:"autoRefreshMinutes"`
	// AutoInterpretOnFetch 抓取成功后自动一次补全本次榜单中所有缺中文解读的仓库。
	// 与手动「批量补全」共用同一条 AI 链路，失败不回写当天采集记忆。
	AutoInterpretOnFetch bool `mapstructure:"autoInterpretOnFetch"`
}

// DB 本地数据库配置（工作台库层）。
//
// 工作台库（纯 Go，modernc.org/sqlite，无 CGO）承载全部业务表：
// 配置 / 密钥 / 笔记 / TODO / 收藏 / 投资管理，以及榜单 snapshots / repo_profiles
// （采集与中文解读数据也落在这个库）。库文件统一为 ~/.bailiwork/baili-work.db。
type DB struct {
	// SQLitePath 工作台库路径；为空用默认 ~/.bailiwork/baili-work.db
	SQLitePath string `mapstructure:"sqlitePath"`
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
	// ConfigAutoCreated 为 true 表示本次启动由内嵌模板首次自动生成了 ~/.bailiwork/config.yaml
	ConfigAutoCreated bool `mapstructure:"-"`
	// ConfigInitErr 记录自动生成默认配置文件失败时的非致命原因，供启动日志告警
	ConfigInitErr string `mapstructure:"-"`
}

// configExample 是首次运行时写入用户数据目录的默认配置模板。
// 通过 go:embed 编入二进制，安装版运行不依赖源码目录中的示例文件。
//
//go:embed config.example.yaml
var configExample string

const envPrefix = "BAILI_WORK"

// Default 返回内置默认配置。
func Default() *Config {
	return &Config{
		App: App{
			Name:      "baili-work",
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
			SidebarWidth:     200,
			SidebarCollapsed: false,
			HomeViewKey:      "home",
			Theme:            "auto",
			Locale:           "auto",
		},
		TrendShift: TrendShift{
			AutoRefreshMinutes:   0,
			AutoInterpretOnFetch: false,
		},
		DB: DB{
			SQLitePath: "",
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

// DefaultSQLiteDBPath 统一工作台库的默认绝对路径：~/.bailiwork/baili-work.db。
//
// 所有业务表（settings / secrets / journal / todos / favorites 以及榜单
// snapshots / repo_profiles）都落在同一个 SQLite 文件。改为用户目录下的绝对路径，
// 是因为安装包双击运行时 cwd 是只读的 Program Files，相对路径会把数据写进安装目录。
// 该函数是变量而非常量：路径依赖运行时的用户主目录，且便于测试隔离。
var DefaultSQLiteDBPath = func() string { return userdir.DBPath() }

// ResolveSQLitePath 返回配置库（SQLite）文件的实际路径。
//
// viper 在 Load 阶段已将配置文件与环境变量（BAILI_WORK_DB_SQLITEPATH）按
// 「环境变量 > 配置文件 > 默认值」合并进结构体字段。
//
// 关键约束：相对路径一律忽略并回退到用户数据目录的默认路径。原因见 commit
// 10e05d1 之后的实际事故：迁移逻辑把旧 config.yaml 中的 `./data/baili-work.db`
// 原样搬进 ~/.bailiwork，ResolveSQLitePath 若照单全收，相对路径会以「双击 exe
// 时的工作目录」为基准解析，于是便携包目录里凭空多出一个 data/ 空库——用户既
// 丢了榜单数据（真库在 ~/.bailiwork），又误以为程序没按约定存到用户目录。
// 本程序是 GUI 桌面应用，cwd 不可控（安装目录 / 下载目录 / 快捷方式起始位置
// 都可能），因此只接受绝对路径；相对路径视为旧布局残留，统一回退到
// ~/.bailiwork/baili-work.db。
func (c *Config) ResolveSQLitePath() string {
	return resolveDBPath(c.DB.SQLitePath, DefaultSQLiteDBPath())
}

// resolveDBPath 只接受绝对路径；空值或相对路径都回退到内置默认路径
// （~/.bailiwork/baili-work.db），杜绝相对路径以 cwd 为基准解析。
func resolveDBPath(v, def string) string {
	if v != "" && filepath.IsAbs(v) {
		return v
	}
	return def
}

// EnsureUserConfigReport 在用户数据目录配置缺失或为空时，用内嵌示例模板创建 config.yaml，
// 返回 (created, path, err) 供上层准确记录启动日志。
//
// 仅在默认查找路径（未显式传 --config）时调用；用户已有非空配置一律不覆盖。
func EnsureUserConfigReport() (bool, string, error) {
	p := userdir.ConfigPath()
	info, err := os.Stat(p)
	switch {
	case err == nil && info.Size() > 0:
		return false, p, nil
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return false, p, fmt.Errorf("检查用户配置失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, p, fmt.Errorf("创建用户配置目录失败: %w", err)
	}
	if err := os.WriteFile(p, []byte(configExample), 0o644); err != nil {
		return false, p, fmt.Errorf("写入默认配置失败: %w", err)
	}
	return true, p, nil
}

// EnsureUserConfig 在用户数据目录配置缺失或为空时，用内嵌示例模板创建 config.yaml。
//
// 仅在默认查找路径（未显式传 --config）时调用；用户已有非空配置一律不覆盖。
// 返回错误供调用方按需记录，Load 内部会降级为非致命告警：即使目录不可写也应能以默认值启动。
func EnsureUserConfig() error {
	_, _, err := EnsureUserConfigReport()
	return err
}

// Load 加载配置。path 为空时按默认查找顺序搜索配置文件；文件不存在不算错误。
// 默认模式下若用户数据目录配置缺失或为空，会先用内嵌模板生成一份再加载。
func Load(path string) (*Config, error) {
	var autoCreated bool
	var initErr string
	if path == "" {
		// 非致命：写不进去时继续按现有配置/默认值运行，不阻断启动。
		created, _, err := EnsureUserConfigReport()
		autoCreated = created
		if err != nil {
			initErr = err.Error()
		}
	}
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
	v.SetDefault("ui.theme", def.UI.Theme)
	v.SetDefault("ui.locale", def.UI.Locale)
	v.SetDefault("trendshift.autoRefreshMinutes", def.TrendShift.AutoRefreshMinutes)
	v.SetDefault("trendshift.autoInterpretOnFetch", def.TrendShift.AutoInterpretOnFetch)
	v.SetDefault("db.sqlitePath", def.DB.SQLitePath)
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
		// 用户数据目录优先：安装包运行时这里才是唯一可写的配置落点。
		// . 与 ./configs 为旧布局兜底（源码根目录运行），保证升级后仍能读到旧配置。
		v.AddConfigPath(userdir.Dir())
		v.AddConfigPath(".")
		v.AddConfigPath("./configs")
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
	// 旧配置迁移：autoInterpretLimit > 0 表示用户此前开启了自动补全，
	// 新版本不再设置条数上限，直接视为开启「抓取后一次补全」。
	if !cfg.TrendShift.AutoInterpretOnFetch && !v.InConfig("trendshift.autoInterpretOnFetch") && v.GetInt("trendshift.autoInterpretLimit") > 0 {
		cfg.TrendShift.AutoInterpretOnFetch = true
	}

	// 记录本次实际使用的配置文件路径，供 Save() 写回。
	// 安装版用户目录无配置文件时（纯默认值 / 仅环境变量），回落到 ~/.bailiwork/config.yaml，
	// 确保 Save() 写入用户可写目录而非只读的 cwd。
	if used := v.ConfigFileUsed(); used != "" {
		cfg.ConfigFilePath = used
	} else {
		cfg.ConfigFilePath = userdir.ConfigPath()
	}

	cfg.ConfigAutoCreated = autoCreated
	cfg.ConfigInitErr = initErr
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
		c.App.Name = "baili-work"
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
		c.UI.SidebarWidth = 200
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
// （~/.bailiwork/baili-work.db），密钥以 AES-GCM 密文落库，明文不再写入本文件。
// db 段必须一起写回：若这里漏写，用户在设置页保存一次就会把路径配置抹掉。
// 其余字段继续走默认值/环境变量，由 Load 的「文件覆盖默认值」机制自动合并，
// 避免整结构体序列化带来的键名（camelCase）与 mapstructure 不一致问题。
func (c *Config) Save() error {
	if c.ConfigFilePath == "" {
		return fmt.Errorf("未确定配置文件路径，无法保存")
	}
	doc := map[string]any{
		"trendshift": map[string]any{
			"autoRefreshMinutes":   c.TrendShift.AutoRefreshMinutes,
			"autoInterpretOnFetch": c.TrendShift.AutoInterpretOnFetch,
		},
		"db": map[string]any{
			"sqlitePath": c.DB.SQLitePath,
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
