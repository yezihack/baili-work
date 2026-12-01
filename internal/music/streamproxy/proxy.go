// Package streamproxy 提供进程内的本地音频转发端点。
//
// 曲库服务返回的播放地址带防盗链约束（要求特定 Referer）且有时效，直接交给
// 前端 <audio> 会被 CDN 拒绝。本包在随机端口上监听所有网卡：前端仍用
// 127.0.0.1 访问，DLNA 音箱则用局域网地址访问同一端点，由 Go 侧带 Referer
// 向上游取流再转发；上游地址始终不越过 Wails 绑定边界。
// 端点随应用启动创建、随退出关闭，不引入 Node 运行时，也无需用户部署服务。
package streamproxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/music"
)

// referer 是网易音频 CDN 防盗链要求的来源页。
const referer = "https://music.163.com/"

// musicRequestTimeout 仅用于解析播放地址，不限制音频流本身的时长。
const musicRequestTimeout = 15 * time.Second

// CredentialLoader 由 App 注入，按需读取解密后的音乐凭证。
type CredentialLoader func() (*music.Credential, bool, error)

// Proxy 是本地音频转发端点。
type Proxy struct {
	catalog  music.Catalog
	load     CredentialLoader
	log      zerolog.Logger
	server   *http.Server
	listener net.Listener
	baseURL  string
	port     int
}

// New 创建并启动转发端点，监听所有网卡的随机端口。
// 前端用 127.0.0.1 访问（见 BaseURL），DLNA 设备用局域网地址访问（见 LANBaseURL）。
func New(catalog music.Catalog, load CredentialLoader, log zerolog.Logger) (*Proxy, error) {
	if catalog == nil {
		return nil, errors.New("曲库服务未就绪，无法启动音频转发")
	}
	// 监听所有网卡而非仅 127.0.0.1：DLNA 音箱需要主动拉取音频流，
	// 只监听回环地址时设备拿到的地址永远不可达。
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return nil, fmt.Errorf("监听本地音频转发端口失败：%w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	p := &Proxy{
		catalog:  catalog,
		load:     load,
		log:      log,
		listener: listener,
		baseURL:  "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		port:     port,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/stream/", p.handleStream)
	p.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := p.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Warn().Err(err).Msg("音频转发端点异常退出")
		}
	}()
	return p, nil
}

// BaseURL 返回前端可访问的转发基址（形如 http://127.0.0.1:PORT）。
func (p *Proxy) BaseURL() string {
	if p == nil {
		return ""
	}
	return p.baseURL
}

// LANBaseURL 返回 DLNA 设备可访问的转发基址。
//
// remoteHost 传入已发现设备的 IP：用 UDP connect 让操作系统按路由表选出
// 真正通往该设备的本机网卡地址，避免多网卡（Wi-Fi / 网线 / 虚拟交换机）
// 环境下拿到错误 IP。没有可用局域网地址时返回空串，调用方据此降级提示。
func (p *Proxy) LANBaseURL(remoteHost string) string {
	if p == nil || p.port == 0 {
		return ""
	}
	ip := localIPFor(remoteHost)
	if ip == "" {
		return ""
	}
	return "http://" + net.JoinHostPort(ip, strconv.Itoa(p.port))
}

// localIPFor 选出访问 remoteHost 时本机使用的 IPv4 地址。
func localIPFor(remoteHost string) string {
	if strings.TrimSpace(remoteHost) != "" {
		conn, err := net.Dial("udp4", net.JoinHostPort(remoteHost, "1900"))
		if err == nil {
			defer conn.Close()
			if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok && addr.IP.To4() != nil {
				return addr.IP.To4().String()
			}
		}
	}
	// 没有目标主机时退化为枚举网卡，优先取常见私网地址。
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	var fallback string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.To4() == nil {
				continue
			}
			ip := ipNet.IP.To4().String()
			if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") || isPrivate172(ip) {
				return ip
			}
			if fallback == "" {
				fallback = ip
			}
		}
	}
	return fallback
}

func isPrivate172(ip string) bool {
	if !strings.HasPrefix(ip, "172.") {
		return false
	}
	parts := strings.Split(ip, ".")
	if len(parts) < 2 {
		return false
	}
	second, err := strconv.Atoi(parts[1])
	return err == nil && second >= 16 && second <= 31
}

// Close 平滑关闭转发端点；未启动或已关闭时为空操作。
func (p *Proxy) Close(ctx context.Context) error {
	if p == nil || p.server == nil {
		return nil
	}
	return p.server.Shutdown(ctx)
}

// handleStream 按曲目 ID 实时解析播放地址并转发音频流。
// 每次请求都重新解析，天然规避上游地址 20 分钟时效问题。
func (p *Proxy) handleStream(w http.ResponseWriter, r *http.Request) {
	trackID := strings.TrimPrefix(r.URL.Path, "/stream/")
	if trackID == "" {
		http.Error(w, "缺少曲目标识", http.StatusBadRequest)
		return
	}
	credential, ok, err := p.load()
	if err != nil || !ok || credential == nil {
		http.Error(w, "音乐凭证不可用，请重新扫码登录", http.StatusUnauthorized)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), musicRequestTimeout)
	defer cancel()
	playURL, err := p.catalog.GetPlayURL(ctx, credential, trackID)
	if err != nil || playURL == nil || playURL.URL == "" {
		p.log.Warn().Err(err).Str("track_id", trackID).Msg("转发端点解析播放地址失败")
		http.Error(w, "播放地址解析失败，请稍后重试", http.StatusBadGateway)
		return
	}

	upstream, err := http.NewRequestWithContext(r.Context(), http.MethodGet, playURL.URL, nil)
	if err != nil {
		http.Error(w, "播放地址无效", http.StatusBadGateway)
		return
	}
	upstream.Header.Set("Referer", referer)
	upstream.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	// 透传 Range，浏览器拖拽进度条时据此向 CDN 请求指定字节区间。
	if rg := r.Header.Get("Range"); rg != "" {
		upstream.Header.Set("Range", rg)
	}

	resp, err := http.DefaultClient.Do(upstream)
	if err != nil {
		p.log.Warn().Err(err).Str("track_id", trackID).Msg("拉取音频流失败")
		http.Error(w, "音频源暂不可达，请稍后重试", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// 上游鉴权失败等错误转成网关错误，不把带签名的原始响应回传前端。
	status := resp.StatusCode
	if status < 200 || status >= 300 {
		http.Error(w, "音频源拒绝访问，请稍后重试", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", contentType(resp.Header.Get("Content-Type"), playURL.URL))
	w.Header().Set("Accept-Ranges", "bytes")
	if v := resp.Header.Get("Content-Length"); v != "" {
		w.Header().Set("Content-Length", v)
	}
	if v := resp.Header.Get("Content-Range"); v != "" {
		w.Header().Set("Content-Range", v)
	}
	w.WriteHeader(status)
	if _, err := io.Copy(w, resp.Body); err != nil {
		p.log.Warn().Err(err).Str("track_id", trackID).Msg("转发音频流中断")
	}
}

// contentType 优先用上游的 Content-Type，缺失时按地址后缀推断常见音频格式。
func contentType(upstreamType, upstreamURL string) string {
	if upstreamType != "" {
		return upstreamType
	}
	switch {
	case strings.Contains(upstreamURL, ".flac"):
		return "audio/flac"
	case strings.Contains(upstreamURL, ".m4a"):
		return "audio/mp4"
	case strings.Contains(upstreamURL, ".ogg"):
		return "audio/ogg"
	default:
		return "audio/mpeg"
	}
}
