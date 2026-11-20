// Package netease 把第三方曲库库封装成 music.Catalog 适配器。
//
// 第三方库的类型只出现在本文件内（见 ADR-0003 的许可证风险记录）；App 层
// 通过 music.Catalog 接口使用它，因此上层既看不到库的任何类型，将来替换
// 实现也无需改动绑定边界。
package netease

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chaunsin/netease-cloud-music/api"
	"github.com/chaunsin/netease-cloud-music/api/weapi"

	"workbench/internal/music"
)

const musicDomain = "https://music.163.com"

// Adapter 是第三方曲库服务的适配器，实现 music.Catalog。
type Adapter struct {
	client *api.Client
	weapi  *weapi.Api
}

var _ music.Catalog = (*Adapter)(nil)

// New 创建适配器。homeDir 供第三方库存放协议身份文件，传空则使用其默认目录。
func New(homeDir string) (*Adapter, error) {
	cfg := &api.Config{
		Timeout: 15 * time.Second,
		Retry:   0,
		HomeDir: homeDir,
	}
	client, err := api.NewClient(cfg, nil)
	if err != nil {
		return nil, fmt.Errorf("初始化曲库服务客户端失败：%w", err)
	}
	return &Adapter{client: client, weapi: weapi.New(client)}, nil
}

// Close 释放第三方客户端的后台资源，由装配层在应用退出时调用。
func (a *Adapter) Close(ctx context.Context) error {
	if a == nil || a.client == nil {
		return nil
	}
	return a.client.Close(ctx)
}

// CreateQRCode 发起扫码登录会话，生成二维码 PNG 的 data URL 供前端直接显示。
func (a *Adapter) CreateQRCode(ctx context.Context) (*music.QRCode, error) {
	key, err := a.weapi.QrcodeCreateKey(ctx, &weapi.QrcodeCreateKeyReq{Type: 1})
	if err != nil {
		return nil, fmt.Errorf("%w：获取二维码会话失败：%v", music.ErrCatalogUnavailable, err)
	}
	if key.UniKey == "" {
		return nil, fmt.Errorf("%w：曲库服务未返回二维码会话", music.ErrCatalogUnavailable)
	}
	qr, err := a.weapi.QrcodeGenerate(ctx, &weapi.QrcodeGenerateReq{
		CodeKey:  key.UniKey,
		Level:    1, // qrcode.Medium；用字面量避免把第三方类型带进领域层
		Platform: "web",
	})
	if err != nil {
		return nil, fmt.Errorf("%w：生成二维码图片失败：%v", music.ErrCatalogUnavailable, err)
	}
	return &music.QRCode{
		Key:          key.UniKey,
		URL:          musicDomain + "/login?codekey=" + key.UniKey,
		ImageDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(qr.Qrcode),
		ExpiresIn:    180,
		Status:       music.QRStatusWaitingScan,
	}, nil
}

// QueryQRCode 查询扫码状态；803 成功时读取账号信息与访问凭据，组装领域凭证。
func (a *Adapter) QueryQRCode(ctx context.Context, key string) (*music.QRProgress, error) {
	resp, err := a.weapi.QrcodeCheck(ctx, &weapi.QrcodeCheckReq{Type: 1, Key: key})
	if err != nil {
		return nil, fmt.Errorf("%w：查询扫码状态失败：%v", music.ErrCatalogUnavailable, err)
	}
	p := &music.QRProgress{Key: key, Status: int(resp.Code)}
	if resp.Code != music.QRStatusSuccess {
		return p, nil
	}

	token := a.client.GetCookieValue("MUSIC_U", "MUSIC_R_U")
	if token == "" {
		return nil, fmt.Errorf("%w：登录成功但未取得访问凭据", music.ErrCatalogUnavailable)
	}
	user, err := a.weapi.GetUserInfo(ctx, &weapi.GetUserInfoReq{})
	if err != nil {
		return nil, fmt.Errorf("%w：读取账号信息失败：%v", music.ErrCatalogUnavailable, err)
	}
	credential := &music.Credential{Cookie: "MUSIC_U=" + token}
	if user != nil {
		if user.Account != nil {
			credential.UserID = fmt.Sprintf("%d", user.Account.Id)
		}
		if user.Profile != nil {
			credential.Nickname = user.Profile.Nickname
		}
	}
	p.Credential = credential
	return p, nil
}

// VerifyCredential 把已保存的音乐凭证注入客户端并读取账号信息，
// 账号不存在时返回领域错误 ErrCredentialInvalid，避免把库原始错误上抛。
func (a *Adapter) VerifyCredential(ctx context.Context, c *music.Credential) error {
	if c == nil {
		return music.ErrCredentialInvalid
	}
	token := tokenFromCookie(c.Cookie)
	if token == "" {
		return music.ErrCredentialInvalid
	}
	u, err := url.Parse(musicDomain)
	if err != nil {
		return fmt.Errorf("%w：解析曲库服务地址失败", music.ErrCatalogUnavailable)
	}
	a.client.SetCookies(u, []*http.Cookie{{Name: "MUSIC_U", Value: token}})
	resp, err := a.weapi.GetUserInfo(ctx, &weapi.GetUserInfoReq{})
	if err != nil {
		return fmt.Errorf("%w：校验账号信息失败：%v", music.ErrCatalogUnavailable, err)
	}
	if resp == nil || resp.Account == nil || resp.Account.Id == 0 {
		return music.ErrCredentialInvalid
	}
	return nil
}

// tokenFromCookie 从领域凭证的 Cookie 串里提取 MUSIC_U 值。
func tokenFromCookie(cookie string) string {
	for _, part := range strings.Split(cookie, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 && kv[0] == "MUSIC_U" {
			return strings.TrimSpace(kv[1])
		}
	}
	return ""
}
