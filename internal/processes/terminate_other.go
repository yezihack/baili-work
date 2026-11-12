//go:build !windows

package processes

// terminateOne 非 Windows 平台的降级实现。
//
// Service 在 !windows 下 newCollector 会返回 ErrNotSupported，因此正常路径上
// TerminateApp 会在枚举阶段就退出；这里保留 stub 只为让其它平台也能编译。
func terminateOne(pid int, expectedName string) (string, string) {
	return TerminateFailed, "结束进程目前仅支持 Windows"
}
