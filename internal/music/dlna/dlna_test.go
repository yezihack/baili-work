package dlna

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func testLog() zerolog.Logger { return zerolog.New(io.Discard) }

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("解析测试地址失败: %v", err)
	}
	return u
}

func TestParseSSDPLocation(t *testing.T) {
	msg := "HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=1800\r\n" +
		"location: http://192.168.1.23:49152/desc.xml\r\nST: urn:schemas-upnp-org:device:MediaRenderer:1\r\n\r\n"
	if got := parseSSDPLocation(msg); got != "http://192.168.1.23:49152/desc.xml" {
		t.Fatalf("LOCATION 解析错误: %q", got)
	}
	if got := parseSSDPLocation("HTTP/1.1 200 OK\r\nSERVER: test\r\n"); got != "" {
		t.Fatalf("无 LOCATION 时应返回空串，得到 %q", got)
	}
}

func TestResolveControlURL(t *testing.T) {
	base := mustURL(t, "http://192.168.1.23:49152/desc.xml")
	cases := []struct{ ref, want string }{
		{"/upnp/control/AVTransport", "http://192.168.1.23:49152/upnp/control/AVTransport"},
		{"control/AVTransport", "http://192.168.1.23:49152/control/AVTransport"},
		{"", ""},
	}
	for _, c := range cases {
		if got := resolveControlURL(base, c.ref); got != c.want {
			t.Errorf("resolveControlURL(%q) = %q, 期望 %q", c.ref, got, c.want)
		}
	}
}

func TestParseSOAPResultAndFault(t *testing.T) {
	body := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` +
		`<u:GetVolumeResponse xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1">` +
		`<CurrentVolume>42</CurrentVolume></u:GetVolumeResponse></s:Body></s:Envelope>`
	got := parseSOAPResult([]byte(body))
	if got["CurrentVolume"] != "42" {
		t.Fatalf("解析结果错误: %#v", got)
	}
	fault := `<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` +
		`<s:Fault><faultstring>UPnPError</faultstring></s:Fault></s:Body></s:Envelope>`
	if msg := soapFaultMessage([]byte(fault)); msg != "UPnPError" {
		t.Fatalf("SOAP Fault 解析错误: %q", msg)
	}
}

func TestRelTime(t *testing.T) {
	if got := formatRelTime(3725); got != "01:02:05" {
		t.Fatalf("formatRelTime = %q", got)
	}
	for _, tc := range []struct {
		in   string
		want int
	}{
		{"00:01:05", 65},
		{"1:05", 65},
		{"", 0},
	} {
		got, err := parseRelTime(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("parseRelTime(%q) = %d, %v; 期望 %d", tc.in, got, err, tc.want)
		}
	}
	if _, err := parseRelTime("abc"); err == nil {
		t.Error("非法时间格式应返回错误")
	}
}

func TestDescribeAndRenderer(t *testing.T) {
	var pushedURL string
	var actions []string
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml; charset=utf-8")
		switch r.URL.Path {
		case "/desc.xml":
			fmt.Fprintf(w, `<?xml version="1.0"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
 <device>
  <deviceType>urn:schemas-upnp-org:device:MediaRenderer:1</deviceType>
  <friendlyName>客厅小爱音箱</friendlyName>
  <UDN>uuid:xiaomi-speaker-1</UDN>
  <serviceList>
   <service><serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType><controlURL>%s/control</controlURL></service>
   <service><serviceType>urn:schemas-upnp-org:service:RenderingControl:1</serviceType><controlURL>%s/control</controlURL></service>
  </serviceList>
 </device>
</root>`, srv.URL, srv.URL)
		case "/control":
			action := strings.Trim(strings.TrimSpace(r.Header.Get("SOAPACTION")), `"`)
			actions = append(actions, action)
			body, _ := io.ReadAll(r.Body)
			if strings.Contains(action, "SetAVTransportURI") {
				pushedURL = extractTag(string(body), "CurrentURI")
			}
			var inner string
			switch {
			case strings.HasSuffix(action, "GetVolume"):
				inner = `<CurrentVolume>42</CurrentVolume>`
			case strings.HasSuffix(action, "GetTransportInfo"):
				inner = `<CurrentTransportState>PLAYING</CurrentTransportState>`
			case strings.HasSuffix(action, "GetPositionInfo"):
				inner = `<RelTime>00:01:05</RelTime>`
			}
			fmt.Fprintf(w, `<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:Response>%s</u:Response></s:Body></s:Envelope>`, inner)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dev, err := describe(context.Background(), srv.URL+"/desc.xml")
	if err != nil {
		t.Fatalf("读取本地测试设备描述失败: %v", err)
	}
	devs := []Device{*dev}
	if len(devs) == 0 {
		t.Fatal("测试设备未被发现")
	}
	if dev.ID != "uuid:xiaomi-speaker-1" || dev.Name != "客厅小爱音箱" || dev.AVTransportControlURL == "" || dev.RenderingControlURL == "" {
		t.Fatalf("设备描述解析不完整: %#v", dev)
	}

	r := NewRenderer(testLog())
	r.SetDevices(devs)
	mediaURL := "http://192.168.1.10:38765/stream/track-1"
	if err := r.Play(context.Background(), *dev, "track-1", mediaURL); err != nil {
		t.Fatalf("投屏失败: %v", err)
	}
	if pushedURL != mediaURL {
		t.Fatalf("推送地址错误: %q", pushedURL)
	}
	status := r.Status(context.Background())
	if !status.Active || status.DeviceID != dev.ID || status.TrackID != "track-1" || status.Volume != 42 || status.TransportState != "PLAYING" || status.PositionSec != 65 {
		t.Fatalf("状态读取错误: %#v", status)
	}

	if err := r.Control(context.Background(), "pause"); err != nil {
		t.Fatalf("暂停失败: %v", err)
	}
	if err := r.SetVolume(context.Background(), 55); err != nil {
		t.Fatalf("设置音量失败: %v", err)
	}
	if err := r.Seek(context.Background(), 30); err != nil {
		t.Fatalf("跳转失败: %v", err)
	}
	if err := r.Disconnect(context.Background()); err != nil {
		t.Fatalf("断开失败: %v", err)
	}
	if r.Status(context.Background()).Active {
		t.Fatal("断开后不应仍显示投屏中")
	}

	joined := strings.Join(actions, "|")
	for _, want := range []string{"SetAVTransportURI", "Play", "Pause", "SetVolume", "Seek", "Stop"} {
		if !strings.Contains(joined, want) {
			t.Errorf("缺少 SOAP 动作 %s，实际为 %s", want, joined)
		}
	}
}

func extractTag(xml, tag string) string {
	open, close := "<"+tag+">", "</"+tag+">"
	i := strings.Index(xml, open)
	if i < 0 {
		return ""
	}
	i += len(open)
	j := strings.Index(xml[i:], close)
	if j < 0 {
		return ""
	}
	return xml[i : i+j]
}
