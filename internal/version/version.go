// Package version 记录应用版本信息，可在构建时通过 -ldflags 注入。
package version

import "runtime"

// 以下变量可在构建时通过 -ldflags 覆盖：
//
//	go build -ldflags "-X github.com/yezihack/baili-work/internal/version.Version=0.1.0"
var (
	// Version 语义化版本号
	Version = "0.1.0"
	// Commit 构建对应的 Git 提交
	Commit = "dev"
	// BuildTime 构建时间
	BuildTime = "unknown"
)

// Info 对外暴露的版本信息结构，用于前端展示。
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"buildTime"`
	GoVersion string `json:"goVersion"`
	Platform  string `json:"platform"`
}

// Get 返回当前应用的版本信息。
func Get() Info {
	return Info{
		Version:   Version,
		Commit:    Commit,
		BuildTime: BuildTime,
		GoVersion: runtime.Version(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// String 返回简洁的版本号文本。
func String() string {
	return Version + " (" + Commit + ")"
}
