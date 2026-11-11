//go:build !windows

package processes

// newCollector 非 Windows 平台没有对应的进程计数器实现。
//
// 这里只做明确的降级：Service.New 会记下 ErrNotSupported，Snapshot 返回
// Available=false 与提示文案，前端据此展示「当前平台不支持」而不是空白表格。
func newCollector() (collector, error) {
	return nil, ErrNotSupported
}
