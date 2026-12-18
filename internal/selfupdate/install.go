package selfupdate

import "context"

// Install 按运行平台安装已校验的更新包。
// 具体实现按文件名后缀分派，保持项目内其他平台能力的组织方式。
func Install(ctx context.Context, req InstallRequest) (InstallResult, error) {
	return install(ctx, req)
}
