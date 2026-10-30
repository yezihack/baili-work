// Package web 以 embed.FS 的形式内置前端构建产物。
//
// 前端 Vite 的构建输出目录被配置为 ../internal/web/dist，
// 这样既满足 go:embed 不能使用 ".." 路径的限制，
// 又能让产物落在符合 project-layout 的 internal/ 目录下。
package web

import "embed"

// Assets 内置的前端静态资源（frontend/dist）。
//
//go:embed all:dist
var Assets embed.FS

// DistDir 前端产物在 Assets 中的根目录名。
const DistDir = "dist"
