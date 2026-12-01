package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/yezihack/baili-work/internal/music"
	"github.com/yezihack/baili-work/internal/music/dlna"
)

// 音乐模块 DLNA 投屏绑定结构。
//
// 字段统一 snake_case，与 Wails 生成的 TS 绑定一致。这里只暴露设备名与
// 播放状态，音频地址、曲库凭证等敏感信息不越过绑定边界。

// MusicDLNADevice 局域网内发现的 DLNA 渲染设备（小爱音箱等）。
type MusicDLNADevice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
}

// MusicDLNADevicesResult 设备搜索结果。
// Reason: ok / empty / unavailable。
type MusicDLNADevicesResult struct {
	Devices []MusicDLNADevice `json:"devices"`
	Reason  string            `json:"reason"`
	Message string            `json:"message"`
}

// MusicDLNAResult 投屏控制结果，前端据此更新界面或给出恢复动作。
// Reason: ok / empty / no_devices / not_casting / device_not_found /
// logged_out / credential_invalid / track_unavailable / unavailable。
type MusicDLNAResult struct {
	OK             bool   `json:"ok"`
	Reason         string `json:"reason"`
	Message        string `json:"message"`
	DeviceID       string `json:"device_id"`
	DeviceName     string `json:"device_name"`
	TrackID        string `json:"track_id"`
	Volume         int    `json:"volume"`
	TransportState string `json:"transport_state"`
	PositionSec    int    `json:"position_sec"`
}

// MusicDLNAStatus 当前投屏会话状态，供播放器条定时同步进度。
type MusicDLNAStatus struct {
	Active         bool   `json:"active"`
	DeviceID       string `json:"device_id"`
	DeviceName     string `json:"device_name"`
	TrackID        string `json:"track_id"`
	Volume         int    `json:"volume"`
	TransportState string `json:"transport_state"`
	PositionSec    int    `json:"position_sec"`
}

const (
	musicDLNAReasonNoDevices     = "no_devices"
	musicDLNAReasonNotCasting    = "not_casting"
	musicDLNAReasonDeviceMissing = "device_not_found"
)

// musicDLNAErrReason 把 DLNA 领域错误映射成前端可理解的原因码。
func musicDLNAErrReason(err error) string {
	switch {
	case errors.Is(err, dlna.ErrNoDevices):
		return musicDLNAReasonNoDevices
	case errors.Is(err, dlna.ErrNotCasting):
		return musicDLNAReasonNotCasting
	case errors.Is(err, dlna.ErrDeviceNotFound):
		return musicDLNAReasonDeviceMissing
	default:
		return musicReasonUnavailable
	}
}

// musicDLNAFail 构造一条失败结果，统一文案与原因码。
func musicDLNAFail(reason string, err error) MusicDLNAResult {
	message := musicMessageFromReason(reason)
	if err != nil && reason == musicReasonUnavailable {
		// 只使用自己包装过的简短文案，不把底层网络异常原文抛给用户。
		message = "投屏设备暂不可用，请确认音箱在线后重试"
	}
	return MusicDLNAResult{Reason: reason, Message: message}
}

// musicDLNAOK 把设备状态映射为成功结果。
func musicDLNAOK(status dlna.Status, message string) MusicDLNAResult {
	return MusicDLNAResult{
		OK:             true,
		Reason:         musicReasonOK,
		Message:        message,
		DeviceID:       status.DeviceID,
		DeviceName:     status.DeviceName,
		TrackID:        status.TrackID,
		Volume:         status.Volume,
		TransportState: status.TransportState,
		PositionSec:    status.PositionSec,
	}
}

// MusicDLNADevices 搜索局域网内的 DLNA 渲染设备（SSDP）。
func (a *App) MusicDLNADevices() MusicDLNADevicesResult {
	out := MusicDLNADevicesResult{Devices: []MusicDLNADevice{}}
	if a.musicDLNA == nil {
		out.Reason = musicReasonUnavailable
		out.Message = musicMessageFromReason(musicReasonUnavailable)
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	devices, err := dlna.Discover(ctx, a.log)
	if err != nil {
		out.Reason = musicDLNAErrReason(err)
		out.Message = err.Error()
		return out
	}
	// 缓存设备：后续 Cast 只用 ID 定位，前端不回传控制地址。
	a.musicDLNA.SetDevices(devices)
	for _, dev := range devices {
		out.Devices = append(out.Devices, MusicDLNADevice{ID: dev.ID, Name: dev.Name, Host: dev.Host})
	}
	out.Reason = musicReasonOK
	out.Message = fmt.Sprintf("发现 %d 台设备", len(out.Devices))
	return out
}

// MusicDLNACast 把当前曲目投到指定设备并开始播放。
//
// 真实音频地址由本地转发端点生成，且必须是音箱可访问的局域网地址；
// 凭证仅用于前置校验，不随投屏指令下发。
func (a *App) MusicDLNACast(deviceID, trackID string) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if strings.TrimSpace(deviceID) == "" {
		return musicDLNAFail(musicDLNAReasonDeviceMissing, dlna.ErrDeviceNotFound)
	}
	if strings.TrimSpace(trackID) == "" {
		return musicDLNAFail(musicReasonTrackUnavailable, music.ErrTrackUnavailable)
	}
	if _, reason := a.loadMusicCredentialForBinding(); reason != "" {
		return musicDLNAFail(reason, nil)
	}

	dev, ok := a.musicDLNA.DeviceByID(deviceID)
	if !ok {
		// 设备列表可能已过期（音箱重启换 UDN 或离开网络），重试一次搜索。
		search := a.MusicDLNADevices()
		if search.Reason != musicReasonOK {
			return musicDLNAFail(musicDLNAReasonDeviceMissing, dlna.ErrDeviceNotFound)
		}
		dev, ok = a.musicDLNA.DeviceByID(deviceID)
		if !ok {
			return musicDLNAFail(musicDLNAReasonDeviceMissing, dlna.ErrDeviceNotFound)
		}
	}
	if a.musicStreamProxy == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	base := a.musicStreamProxy.LANBaseURL(dev.Host)
	if base == "" {
		return MusicDLNAResult{
			Reason:  musicReasonUnavailable,
			Message: "无法获取本机局域网地址，请确认音箱与电脑处于同一网络后重试",
		}
	}
	mediaURL := base + "/stream/" + url.PathEscape(trackID)
	if err := a.musicDLNA.Play(context.Background(), dev, trackID, mediaURL); err != nil {
		a.log.Warn().Err(err).Str("device_id", deviceID).Str("track_id", trackID).Msg("DLNA 投屏失败")
		return musicDLNAFail(musicReasonUnavailable, err)
	}
	status := a.musicDLNA.Status(context.Background())
	return musicDLNAOK(status, "已投屏到 "+dev.Name)
}

// MusicDLNAControl 遥控当前设备：action 取 play / pause / stop。
func (a *App) MusicDLNAControl(action string) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.Control(context.Background(), action); err != nil {
		a.log.Warn().Err(err).Str("action", action).Msg("DLNA 遥控失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	status := a.musicDLNA.Status(context.Background())
	message := "已发送控制指令"
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play":
		message = "已继续播放"
	case "pause":
		message = "已暂停"
	case "stop":
		message = "已停止播放"
	}
	return musicDLNAOK(status, message)
}

// MusicDLNASetVolume 设置音箱音量（0-100）。
func (a *App) MusicDLNASetVolume(volume int) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.SetVolume(context.Background(), volume); err != nil {
		a.log.Warn().Err(err).Int("volume", volume).Msg("设置 DLNA 音量失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	return musicDLNAOK(a.musicDLNA.Status(context.Background()), "音量已更新")
}

// MusicDLNASeek 让音箱跳转到指定秒数。
func (a *App) MusicDLNASeek(seconds int) MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.Seek(context.Background(), seconds); err != nil {
		a.log.Warn().Err(err).Int("seconds", seconds).Msg("DLNA 跳转进度失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	return musicDLNAOK(a.musicDLNA.Status(context.Background()), "进度已更新")
}

// MusicDLNAStatus 读取当前投屏状态（含设备上报的播放位置）。
func (a *App) MusicDLNAStatus() MusicDLNAStatus {
	if a.musicDLNA == nil {
		return MusicDLNAStatus{}
	}
	st := a.musicDLNA.Status(context.Background())
	return MusicDLNAStatus{
		Active:         st.Active,
		DeviceID:       st.DeviceID,
		DeviceName:     st.DeviceName,
		TrackID:        st.TrackID,
		Volume:         st.Volume,
		TransportState: st.TransportState,
		PositionSec:    st.PositionSec,
	}
}

// MusicDLNADisconnect 停止音箱播放并结束投屏会话。
func (a *App) MusicDLNADisconnect() MusicDLNAResult {
	if a.musicDLNA == nil {
		return musicDLNAFail(musicReasonUnavailable, nil)
	}
	if err := a.musicDLNA.Disconnect(context.Background()); err != nil {
		a.log.Warn().Err(err).Msg("结束 DLNA 投屏失败")
		return musicDLNAFail(musicDLNAErrReason(err), err)
	}
	return MusicDLNAResult{Reason: musicReasonOK, Message: "已结束投屏"}
}
