// Package selfupdate 负责检查 GitHub Release、下载校验并自动安装应用更新。
//
// 本包只处理与桌面 UI 无关的纯业务逻辑：网络请求、版本比较、落盘校验和平台
// 安装。Wails 绑定层位于 internal/app/selfupdate.go，负责状态广播与生命周期。
package selfupdate

// 更新状态机取值，前端据此决定按钮与文案。
const (
	StateIdle        = "idle"
	StateChecking    = "checking"
	StateAvailable   = "available"
	StateLatest      = "latest"
	StateDownloading = "downloading"
	StateDownloaded  = "downloaded"
	StateInstalling  = "installing"
	StateError       = "error"
)

// UpdateAsset 是经平台筛选后的单个 Release 资产。
type UpdateAsset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Size int64  `json:"size"`
}

// Release 是更新器真正需要的 Release 子集。
// 只保留展示、下载和校验所需字段，避免把 GitHub 完整响应暴露给前端。
type Release struct {
	Tag         string      `json:"tag"`
	Name        string      `json:"name"`
	Body        string      `json:"body"`
	URL         string      `json:"url"`
	PublishedAt string      `json:"publishedAt"`
	Asset       UpdateAsset `json:"asset"`
	Checksum    UpdateAsset `json:"checksum"`
}

// Status 是一次检查/下载/安装后的完整状态，既是 GetUpdateStatus 的返回值，
// 也是 app:update:status 事件的载荷。
type Status struct {
	State           string `json:"state"`
	Message         string `json:"message"`
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	ReleaseName     string `json:"releaseName"`
	ReleaseNotes    string `json:"releaseNotes"`
	ReleaseURL      string `json:"releaseURL"`
	PublishedAt     string `json:"publishedAt"`
	AssetName       string `json:"assetName"`
	AssetURL        string `json:"assetURL"`
	AssetSize       int64  `json:"assetSize"`
	DownloadedBytes int64  `json:"downloadedBytes"`
	DownloadPath    string `json:"downloadPath"`
	ManualInstall   bool   `json:"manualInstall"`
	UpdatedAt       string `json:"updatedAt"`
}

// Progress 是下载过程中的增量进度。
type Progress struct {
	DownloadedBytes int64   `json:"downloadedBytes"`
	TotalBytes      int64   `json:"totalBytes"`
	Percent         float64 `json:"percent"`
}

// InstallResult 描述安装是否已启动以及是否需要用户手动完成。
type InstallResult struct {
	Started       bool   `json:"started"`
	Restarting    bool   `json:"restarting"`
	ManualInstall bool   `json:"manualInstall"`
	Path          string `json:"path"`
	Message       string `json:"message"`
}

// InstallRequest 是平台安装实现的统一入参。
// DownloadPath 与 UpdatesDir 均由后端保存/解析，不接受前端传入的任意路径。
type InstallRequest struct {
	AssetName      string
	DownloadPath   string
	ExecutablePath string
	UpdatesDir     string
}
