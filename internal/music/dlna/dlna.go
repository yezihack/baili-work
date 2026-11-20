// Package dlna 提供 DLNA/UPnP 投屏能力。
//
// 工作台作为 UPnP 控制点：通过 SSDP 发现局域网内的 MediaRenderer（小爱音箱
// 等设备），读取设备描述拿到 AVTransport / RenderingControl 的控制地址，再把
// 本地音频转发端点的局域网地址推给设备播放。设备自己拉取音频流，工作台只发
// 控制指令，因此切歌、暂停、音量与进度都可以像普通播放器一样遥控。
//
// 本包不依赖任何第三方 UPnP 库：只用标准库实现 SSDP 与 SOAP，避免引入新的
// CGO 或网络依赖，也便于用 httptest 替身覆盖协议交互。
package dlna

import (
	"errors"
	"time"
)

const (
	// AVTransport 服务负责「播什么」与播放状态。
	avTransportServiceType = "urn:schemas-upnp-org:service:AVTransport:1"
	// RenderingControl 服务负责音量等渲染参数。
	renderingControlServiceType = "urn:schemas-upnp-org:service:RenderingControl:1"
	// 只发现音频渲染器；小爱音箱在 DLNA 下以该类型对外宣告。
	mediaRendererSearchTarget = "urn:schemas-upnp-org:device:MediaRenderer:1"
	// 单实例设备；小爱音箱与绝大多数 MediaRenderer 都只暴露实例 0。
	transportInstanceID = "0"
)

const (
	// SSDP 搜索与设备描述读取的超时。家用局域网内 3 秒已足够收到响应。
	discoverTimeout = 3 * time.Second
	// 单次 SOAP 控制调用的超时，避免设备离线时卡住 Wails 绑定线程。
	soapTimeout = 5 * time.Second
)

// Device 是一台已解析的 DLNA 渲染设备，字段供 App 绑定层映射为前端视图。
type Device struct {
	// ID 取设备 UDN，稳定且可用于前端选择；UDN 缺失时回退为描述地址。
	ID       string `json:"id"`
	Name     string `json:"name"`
	UDN      string `json:"udn"`
	Location string `json:"location"`
	// Host 是控制地址所在的主机，用于挑选正确的本机局域网出口 IP。
	Host                  string `json:"host"`
	AVTransportControlURL string `json:"av_transport_control_url"`
	RenderingControlURL   string `json:"rendering_control_url"`
}

// Status 是当前投屏会话的状态快照。
type Status struct {
	Active         bool
	DeviceID       string
	DeviceName     string
	TrackID        string
	MediaURL       string
	Volume         int
	TransportState string
	PositionSec    int
}

var (
	// ErrNoDevices 表示局域网内没有发现支持 AVTransport 的渲染设备。
	ErrNoDevices = errors.New("未发现可用的 DLNA 播放设备，请确认音箱已开启 DLNA 音乐播放且与电脑在同一局域网")
	// ErrNotCasting 表示当前没有投屏会话，控制类操作应先投屏。
	ErrNotCasting = errors.New("当前没有正在投屏的设备")
	// ErrDeviceNotFound 表示前端选择的设备已不在最近一次搜索结果中。
	ErrDeviceNotFound = errors.New("设备不存在或已离线，请重新搜索设备")
)
