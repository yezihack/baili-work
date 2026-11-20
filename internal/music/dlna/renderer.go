package dlna

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/rs/zerolog"
)

// Renderer 持有最近一次发现的设备与当前投屏会话。
//
// Wails 绑定可能被前端连续触发（切歌 / 拖动音量），因此所有会话字段都在
// mutex 下读写；网络调用不使用锁，避免慢设备阻塞其它读取。
type Renderer struct {
	log      zerolog.Logger
	soap     *soapClient
	mu       sync.Mutex
	devices  []Device
	active   *session
}

type session struct {
	device    Device
	trackID   string
	mediaURL  string
	volume    int
	transport string
}

// NewRenderer 创建投屏控制器。
func NewRenderer(log zerolog.Logger) *Renderer {
	return &Renderer{log: log, soap: newSOAPClient(log)}
}

// SetDevices 缓存一次搜索结果，供按 ID 投屏时取回控制地址。
func (r *Renderer) SetDevices(devices []Device) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.devices = append([]Device(nil), devices...)
}

// Devices 返回最近一次搜索到的设备副本。
func (r *Renderer) Devices() []Device {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Device(nil), r.devices...)
}

// DeviceByID 按 ID 查找设备。
func (r *Renderer) DeviceByID(id string) (Device, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range r.devices {
		if d.ID == id {
			return d, true
		}
	}
	return Device{}, false
}

// Play 把 mediaURL 推给设备并开始播放，成功后建立投屏会话。
// mediaURL 必须是设备可访问的局域网地址（不能是 127.0.0.1）。
func (r *Renderer) Play(ctx context.Context, dev Device, trackID, mediaURL string) error {
	if strings.TrimSpace(mediaURL) == "" {
		return errors.New("局域网音频地址不可用，请检查网络连接后重试")
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	if err := r.soap.setAVTransportURI(ctx, dev, mediaURL); err != nil {
		return fmt.Errorf("推送播放地址失败：%w", err)
	}
	if err := r.soap.play(ctx, dev); err != nil {
		return fmt.Errorf("启动设备播放失败：%w", err)
	}
	volume := 50
	if v, err := r.soap.volume(ctx, dev); err == nil {
		volume = v
	}
	r.mu.Lock()
	r.active = &session{
		device:    dev,
		trackID:   trackID,
		mediaURL:  mediaURL,
		volume:    volume,
		transport: "PLAYING",
	}
	r.mu.Unlock()
	return nil
}

// Control 对当前设备执行 play / pause / stop。
func (r *Renderer) Control(ctx context.Context, action string) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	var err error
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play":
		err = r.soap.play(ctx, s.device)
	case "pause":
		err = r.soap.pause(ctx, s.device)
	case "stop":
		err = r.soap.stop(ctx, s.device)
	default:
		return fmt.Errorf("不支持的投屏操作：%s", action)
	}
	if err != nil {
		return err
	}
	r.mu.Lock()
	s.transport = strings.ToUpper(action)
	r.mu.Unlock()
	return nil
}

// SetVolume 设置设备音量（0-100）。
func (r *Renderer) SetVolume(ctx context.Context, volume int) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	if err := r.soap.setVolume(ctx, s.device, volume); err != nil {
		return err
	}
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	r.mu.Lock()
	s.volume = volume
	r.mu.Unlock()
	return nil
}

// Seek 跳转到指定秒数。
func (r *Renderer) Seek(ctx context.Context, seconds int) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	if seconds < 0 {
		seconds = 0
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	return r.soap.seek(ctx, s.device, seconds)
}

// Disconnect 停止设备播放并清除会话。
func (r *Renderer) Disconnect(ctx context.Context) error {
	s := r.current()
	if s == nil {
		return ErrNotCasting
	}
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	err := r.soap.stop(ctx, s.device)
	r.mu.Lock()
	r.active = nil
	r.mu.Unlock()
	return err
}

// Status 返回当前会话状态，并从设备补读播放状态与进度。
// 读取失败不影响本地记录：设备短暂失联时界面仍能看到已投屏的曲目。
func (r *Renderer) Status(ctx context.Context) Status {
	s := r.current()
	if s == nil {
		return Status{}
	}
	state, position := s.transport, 0
	ctx, cancel := context.WithTimeout(ctx, soapTimeout)
	defer cancel()
	if v, err := r.soap.transportInfo(ctx, s.device); err == nil && v != "" {
		state = v
	}
	if v, err := r.soap.positionInfo(ctx, s.device); err == nil {
		position = v
	}
	r.mu.Lock()
	s.transport = state
	volume, trackID, mediaURL := s.volume, s.trackID, s.mediaURL
	device := s.device
	r.mu.Unlock()
	return Status{
		Active:         true,
		DeviceID:       device.ID,
		DeviceName:     device.Name,
		TrackID:        trackID,
		MediaURL:       mediaURL,
		Volume:         volume,
		TransportState: state,
		PositionSec:    position,
	}
}

// current 返回当前会话指针；调用方只能读取不可变字段或自行加锁修改。
func (r *Renderer) current() *session {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active
}
