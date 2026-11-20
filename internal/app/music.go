package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"workbench/internal/music"
	"workbench/internal/store"
)

// 音乐模块的绑定数据结构。字段统一 snake_case，与 Wails 生成的 TS 绑定一致。
// 注意：这里只暴露领域视图，凭证原文（Cookie 等）绝不出现在返回值中。

// MusicQRSession 扫码登录的二维码会话。
type MusicQRSession struct {
	Key       string `json:"key"`         // 会话标识，供前端轮询
	QRURL     string `json:"qr_url"`      // 二维码内容
	QRImage   string `json:"qr_image"`    // 可直接显示的 PNG data URL
	ExpiresIn int    `json:"expires_in"`  // 有效期（秒）
	Status    int    `json:"status"`      // 初始状态码
	Message   string `json:"message"`     // 状态文案
}

// MusicQRProgress 扫码轮询结果。
type MusicQRProgress struct {
	Key      string `json:"key"`
	Status   int    `json:"status"`
	Message  string `json:"message"`
	LoggedIn bool   `json:"logged_in"` // 803 成功且凭证已落库时为 true
}

// MusicCredentialState 登录状态视图。
//
// Reason 取 logged_out / logged_in / credential_invalid / unavailable，
// 前端据此展示引导或重新登录入口； Nickname / UserID 仅为账号标识，
// 凭证原文（Cookie）绝不出现在其中。
type MusicCredentialState struct {
	LoggedIn bool   `json:"logged_in"`
	Reason   string `json:"reason"`
	Message  string `json:"message"`
	Nickname string `json:"nickname"`
	UserID   string `json:"user_id"`
}

// musicRequestTimeout 单次曲库请求的超时，避免接口失效时前端一直等待。
const musicRequestTimeout = 15 * time.Second

// MusicQRStart 发起扫码登录，返回二维码与倒计时。
//
// 二维码过期后前端可在原界面再次调用本方法重新生成，无需重启应用。
func (a *App) MusicQRStart() (MusicQRSession, error) {
	if a.musicCatalog == nil {
		return MusicQRSession{}, fmt.Errorf("曲库服务尚未就绪，无法发起扫码登录")
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	qr, err := a.musicCatalog.CreateQRCode(ctx)
	if err != nil {
		a.log.Warn().Err(err).Msg("获取曲库服务二维码失败")
		return MusicQRSession{}, fmt.Errorf("获取二维码失败：%w", err)
	}
	return MusicQRSession{
		Key:       qr.Key,
		QRURL:     qr.URL,
		QRImage:   qr.ImageDataURL,
		ExpiresIn: qr.ExpiresIn,
		Status:    qr.Status,
		Message:   music.StatusMessage(qr.Status),
	}, nil
}

// MusicQRCheck 查询扫码状态（801 等待扫码 / 802 待确认 / 803 成功 / 800 过期）。
//
// 803 成功时把音乐凭证加密落入工作台库 secrets，成功后仅回传状态，
// 凭证原文不参与绑定返回值。800 过期由前端引导重新生成二维码。
func (a *App) MusicQRCheck(key string) (MusicQRProgress, error) {
	if a.musicCatalog == nil {
		return MusicQRProgress{}, fmt.Errorf("曲库服务尚未就绪，无法查询扫码状态")
	}
	ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
	defer cancel()
	p, err := a.musicCatalog.QueryQRCode(ctx, key)
	if err != nil {
		a.log.Warn().Err(err).Msg("查询曲库服务扫码状态失败")
		return MusicQRProgress{}, fmt.Errorf("查询扫码状态失败：%w", err)
	}
	out := MusicQRProgress{
		Key:     p.Key,
		Status:  p.Status,
		Message: music.StatusMessage(p.Status),
	}
	if p.Status == music.QRStatusSuccess && p.Credential != nil {
		if err := a.saveMusicCredential(p.Credential); err != nil {
			return MusicQRProgress{}, err
		}
		out.LoggedIn = true
	}
	return out, nil
}

// saveMusicCredential 把音乐凭证整体加密写入 secrets 的独立键位。
// settings 表不写任何凭证字段，明文只在内存与加密产物中出现。
func (a *App) saveMusicCredential(c *music.Credential) error {
	if a.store == nil {
		return fmt.Errorf("本地数据库未就绪，无法保存音乐凭证（请检查 SQLite 库路径权限）")
	}
	blob, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("序列化音乐凭证失败：%w", err)
	}
	if err := a.store.PutSecret(store.SecretMusicCredential, string(blob)); err != nil {
		return fmt.Errorf("保存音乐凭证失败：%w", err)
	}
	return nil
}

// loadMusicCredential 从工作台库 secrets 读取并解密音乐凭证。
func (a *App) loadMusicCredential() (*music.Credential, bool, error) {
	if a.store == nil {
		return nil, false, nil
	}
	blob, ok, err := a.store.GetSecret(store.SecretMusicCredential)
	if err != nil || !ok {
		return nil, false, err
	}
	var c music.Credential
	if err := json.Unmarshal([]byte(blob), &c); err != nil {
		return nil, false, fmt.Errorf("解析音乐凭证失败：%w", err)
	}
	return &c, true, nil
}

// MusicLoginState 查询音乐凭证的登录状态。
//
// 只暴露账号标识与可理解文案；凭证失效时给出明确提示与重新登录引导，
// 不抛出第三方库的原始错误，也不影响工作台其他模块。
func (a *App) MusicLoginState() MusicCredentialState {
	c, ok, err := a.loadMusicCredential()
	if err != nil {
		a.log.Warn().Err(err).Msg("读取音乐凭证失败")
		return MusicCredentialState{Reason: "unavailable", Message: "音乐凭证读取失败，请重新扫码登录"}
	}
	if !ok || c == nil {
		return MusicCredentialState{Reason: "logged_out", Message: "尚未登录音乐模块，请扫码登录"}
	}
	// 凭证存在时向曲库服务校验一次：失效与接口不可用分别给出可理解的恢复提示。
	// 替身注入使这条分支无需真实网络即可测试。
	if a.musicCatalog != nil {
		ctx, cancel := context.WithTimeout(context.Background(), musicRequestTimeout)
		defer cancel()
		if err := a.musicCatalog.VerifyCredential(ctx, c); err != nil {
			if errors.Is(err, music.ErrCredentialInvalid) {
				return MusicCredentialState{
					Reason: "credential_invalid", Message: music.ErrCredentialInvalid.Error(),
					Nickname: c.Nickname, UserID: c.UserID,
				}
			}
			a.log.Warn().Err(err).Msg("校验音乐凭证失败")
			return MusicCredentialState{
				Reason: "unavailable", Message: music.ErrCatalogUnavailable.Error(),
				Nickname: c.Nickname, UserID: c.UserID,
			}
		}
	}
	return MusicCredentialState{
		LoggedIn: true,
		Reason:   "logged_in",
		Message:  "音乐模块已登录",
		Nickname: c.Nickname,
		UserID:   c.UserID,
	}
}

// MusicClearCredential 清除本机音乐凭证（重新登录入口），幂等。
// 只删除音乐凭证的独立键位，不动 AI 密钥或其它模块数据。
func (a *App) MusicClearCredential() error {
	if a.store == nil {
		return nil
	}
	if err := a.store.DeleteSecret(store.SecretMusicCredential); err != nil {
		return fmt.Errorf("清除音乐凭证失败：%w", err)
	}
	return nil
}
