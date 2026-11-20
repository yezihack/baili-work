package dlna

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

// soapClient 是一台设备 UPnP 服务的轻量 SOAP 控制客户端。
type soapClient struct {
	client *http.Client
	log    zerolog.Logger
}

func newSOAPClient(log zerolog.Logger) *soapClient {
	return &soapClient{
		client: &http.Client{Timeout: soapTimeout},
		log:    log,
	}
}

// call 发送一条 SOAP 动作并把响应 Body 里的叶子节点映射为 名称 -> 文本。
// 设备返回 SOAP Fault 时转换为可理解的错误，不把原始 XML 泄漏给前端。
func (c *soapClient) call(ctx context.Context, controlURL, serviceType, action string, args map[string]string) (map[string]string, error) {
	if controlURL == "" {
		return nil, fmt.Errorf("设备缺少 %s 控制地址", action)
	}
	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
	body.WriteString(`<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body>`)
	fmt.Fprintf(&body, `<u:%s xmlns:u="%s">`, action, xmlEscape(serviceType))
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&body, `<%s>%s</%s>`, k, xmlEscape(args[k]), k)
	}
	fmt.Fprintf(&body, `</u:%s></s:Body></s:Envelope>`, action)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, controlURL, strings.NewReader(body.String()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPACTION", fmt.Sprintf(`"%s#%s"`, serviceType, action))
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("设备拒绝请求（HTTP %d）", resp.StatusCode)
	}
	if strings.Contains(string(raw), "Fault") {
		if msg := soapFaultMessage(raw); msg != "" {
			return nil, fmt.Errorf("设备返回错误：%s", msg)
		}
	}
	return parseSOAPResult(raw), nil
}

// xmlEscape 转义 SOAP 参数中的特殊字符。
func xmlEscape(s string) string {
	var b bytes.Buffer
	if err := xml.EscapeText(&b, []byte(s)); err != nil {
		return s
	}
	return b.String()
}

var faultMessageRE = regexp.MustCompile(`(?is)<(?:[a-z0-9]+:)?faultstring[^>]*>(.*?)</(?:[a-z0-9]+:)?faultstring>`)

func soapFaultMessage(body []byte) string {
	m := faultMessageRE.FindSubmatch(body)
	if len(m) < 2 {
		return "未知 SOAP 错误"
	}
	return strings.TrimSpace(string(m[1]))
}

// parseSOAPResult 把 SOAP Body 下所有叶子元素的文本收集为 map（按本地名）。
// 用栈顶跟踪当前元素而不是 DecodeElement：后者会连同子元素一起消费，
// 导致 u:Response 这类包装节点覆盖掉真正的结果字段。
func parseSOAPResult(body []byte) map[string]string {
	out := make(map[string]string)
	dec := xml.NewDecoder(bytes.NewReader(body))
	stack := make([]string, 0, 4)
	for {
		token, err := dec.Token()
		if err != nil {
			break
		}
		switch v := token.(type) {
		case xml.StartElement:
			stack = append(stack, v.Name.Local)
		case xml.CharData:
			if len(stack) == 0 {
				continue
			}
			name := stack[len(stack)-1]
			if name == "Envelope" || name == "Body" {
				continue
			}
			out[name] += strings.TrimSpace(string(v))
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return out
}

// --- AVTransport 动作 ---

func (c *soapClient) setAVTransportURI(ctx context.Context, dev Device, uri string) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "SetAVTransportURI", map[string]string{
		"InstanceID":         transportInstanceID,
		"CurrentURI":         uri,
		"CurrentURIMetaData": "",
	})
	return err
}

func (c *soapClient) play(ctx context.Context, dev Device) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Play", map[string]string{
		"InstanceID": transportInstanceID,
		"Speed":      "1",
	})
	return err
}

func (c *soapClient) pause(ctx context.Context, dev Device) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Pause", map[string]string{
		"InstanceID": transportInstanceID,
	})
	return err
}

func (c *soapClient) stop(ctx context.Context, dev Device) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Stop", map[string]string{
		"InstanceID": transportInstanceID,
	})
	return err
}

func (c *soapClient) seek(ctx context.Context, dev Device, seconds int) error {
	_, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "Seek", map[string]string{
		"InstanceID": transportInstanceID,
		"Unit":       "REL_TIME",
		"Target":     formatRelTime(seconds),
	})
	return err
}

func (c *soapClient) transportInfo(ctx context.Context, dev Device) (string, error) {
	out, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "GetTransportInfo", map[string]string{
		"InstanceID": transportInstanceID,
	})
	if err != nil {
		return "", err
	}
	return out["CurrentTransportState"], nil
}

// positionInfo 读取设备当前播放位置（秒）。小爱音箱返回的 RelTime 形如 00:01:23。
func (c *soapClient) positionInfo(ctx context.Context, dev Device) (int, error) {
	out, err := c.call(ctx, dev.AVTransportControlURL, avTransportServiceType, "GetPositionInfo", map[string]string{
		"InstanceID": transportInstanceID,
	})
	if err != nil {
		return 0, err
	}
	return parseRelTime(out["RelTime"])
}

// --- RenderingControl 动作 ---

func (c *soapClient) setVolume(ctx context.Context, dev Device, volume int) error {
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	_, err := c.call(ctx, dev.RenderingControlURL, renderingControlServiceType, "SetVolume", map[string]string{
		"InstanceID":    transportInstanceID,
		"Channel":       "Master",
		"DesiredVolume": strconv.Itoa(volume),
	})
	return err
}

func (c *soapClient) volume(ctx context.Context, dev Device) (int, error) {
	out, err := c.call(ctx, dev.RenderingControlURL, renderingControlServiceType, "GetVolume", map[string]string{
		"InstanceID": transportInstanceID,
		"Channel":    "Master",
	})
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(out["CurrentVolume"])
	if err != nil {
		return 0, err
	}
	return n, nil
}

// formatRelTime 把秒数格式化为 UPnP 的 HH:MM:SS。
func formatRelTime(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// parseRelTime 解析 HH:MM:SS（不足两段的旧设备响应也兼容）。
func parseRelTime(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		// 部分设备在未开始播放时返回空 RelTime，按 0 秒处理更稳妥。
		return 0, nil
	}
	parts := strings.Split(value, ":")
	if len(parts) == 0 || len(parts) > 3 {
		return 0, fmt.Errorf("无效的时间格式：%q", value)
	}
	total := 0
	for _, p := range parts {
		if p == "" {
			return 0, fmt.Errorf("无效的时间格式：%q", value)
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("无效的时间格式：%q", value)
		}
		total = total*60 + n
	}
	return total, nil
}
