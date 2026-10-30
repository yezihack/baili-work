//go:build !windows

package gpu

import "errors"

// newCollector 非 Windows 平台的占位实现。
//
// GPU 计数器与 nvidia-smi 的调用方式都是 Windows 专属的，
// 其他平台直接说明不支持，而不是返回一堆 0 让人误以为显卡空闲。
func newCollector() (collector, error) {
	return nil, errors.New("GPU 监控目前仅支持 Windows")
}
