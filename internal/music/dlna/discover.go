package dlna

import (
	"context"
	"encoding/xml"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

const ssdpMulticast = "239.255.255.250:1900"

// Discover 搜索局域网内的 DLNA 渲染设备并读取其描述。
//
// SSDP 的 M-SEARCH 从每个可用网卡的非回环 IPv4 地址分别发出，避免电脑同时
// 接了 Wi-Fi、网线与虚拟网卡时选错出口；响应中的 LOCATION 去重后再逐个读取
// 设备描述，只有同时具备 AVTransport 服务的设备才算可用渲染器。
func Discover(ctx context.Context, log zerolog.Logger) ([]Device, error) {
	locations := ssdpSearch(ctx, log)
	if len(locations) == 0 {
		return nil, ErrNoDevices
	}
	devices := make([]Device, 0, len(locations))
	seen := make(map[string]bool, len(locations))
	for _, loc := range locations {
		dev, err := describe(ctx, loc)
		if err != nil {
			log.Debug().Err(err).Str("location", loc).Msg("读取 DLNA 设备描述失败，已跳过")
			continue
		}
		if dev.AVTransportControlURL == "" {
			// 没有 AVTransport 就不是可投屏的渲染器（例如纯媒体服务器）。
			continue
		}
		key := dev.ID
		if key == "" {
			key = loc
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		devices = append(devices, *dev)
	}
	if len(devices) == 0 {
		return nil, ErrNoDevices
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].Name < devices[j].Name })
	return devices, nil
}

// ssdpSearch 发送 M-SEARCH 并收集所有响应的 LOCATION。
func ssdpSearch(ctx context.Context, log zerolog.Logger) []string {
	request := strings.Join([]string{
		"M-SEARCH * HTTP/1.1",
		"HOST: " + ssdpMulticast,
		`MAN: "ssdp:discover"`,
		"MX: 1",
		"ST: " + mediaRendererSearchTarget,
		"",
		"",
	}, "\r\n")

	deadline := time.Now().Add(discoverTimeout)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	multicast, err := net.ResolveUDPAddr("udp4", ssdpMulticast)
	if err != nil {
		log.Warn().Err(err).Msg("解析 SSDP 组播地址失败")
		return nil
	}

	var (
		mu        sync.Mutex
		wg        sync.WaitGroup
		locations []string
		seen      = make(map[string]bool)
	)
	ifaces, err := net.Interfaces()
	if err != nil {
		log.Warn().Err(err).Msg("枚举网卡失败，无法搜索 DLNA 设备")
		return nil
	}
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
			ip := ipNet.IP.To4()
			wg.Add(1)
			go func(ip net.IP) {
				defer wg.Done()
				conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip})
				if err != nil {
					log.Debug().Err(err).Str("local_ip", ip.String()).Msg("绑定 SSDP 本地端口失败")
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(deadline)
				// 连发两次，抵消家用路由器偶发丢 UDP 包的情况。
				for i := 0; i < 2; i++ {
					if _, err := conn.WriteToUDP([]byte(request), multicast); err != nil {
						log.Debug().Err(err).Msg("发送 SSDP 搜索失败")
						return
					}
					time.Sleep(200 * time.Millisecond)
				}
				buf := make([]byte, 8192)
				for {
					n, _, err := conn.ReadFromUDP(buf)
					if err != nil {
						return
					}
					loc := parseSSDPLocation(string(buf[:n]))
					if loc == "" {
						continue
					}
					mu.Lock()
					if !seen[loc] {
						seen[loc] = true
						locations = append(locations, loc)
					}
					mu.Unlock()
				}
			}(ip)
		}
	}
	wg.Wait()
	return locations
}

// parseSSDPLocation 从一条 SSDP 响应报文里取出 LOCATION 头。
func parseSSDPLocation(message string) string {
	for _, line := range strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n") {
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(line[:idx]), "LOCATION") {
			continue
		}
		loc := strings.TrimSpace(line[idx+1:])
		if u, err := url.Parse(loc); err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https") {
			return loc
		}
	}
	return ""
}

// deviceDescription 仅映射本包需要的 UPnP 设备描述字段。
// encoding/xml 按本地名匹配，默认命名空间不会影响解析。
type deviceDescription struct {
	XMLName xml.Name `xml:"root"`
	URLBase string   `xml:"URLBase"`
	Device  struct {
		DeviceType   string `xml:"deviceType"`
		FriendlyName string `xml:"friendlyName"`
		UDN          string `xml:"UDN"`
		ServiceList  struct {
			Services []struct {
				ServiceType string `xml:"serviceType"`
				ControlURL  string `xml:"controlURL"`
			} `xml:"service"`
		} `xml:"serviceList"`
	} `xml:"device"`
}

// describe 读取设备描述 XML，解析 friendlyName / UDN 与控制地址。
func describe(ctx context.Context, location string) (*Device, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: discoverTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, io.EOF
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var desc deviceDescription
	if err := xml.Unmarshal(body, &desc); err != nil {
		return nil, err
	}

	base, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(desc.URLBase) != "" {
		if ub, e := url.Parse(strings.TrimSpace(desc.URLBase)); e == nil && ub.Host != "" {
			base = ub
		}
	}

	name := strings.TrimSpace(desc.Device.FriendlyName)
	if name == "" {
		name = "DLNA 设备"
	}
	udn := strings.TrimSpace(desc.Device.UDN)
	id := udn
	if id == "" {
		id = location
	}
	dev := &Device{
		ID:       id,
		Name:     name,
		UDN:      udn,
		Location: location,
	}
	for _, svc := range desc.Device.ServiceList.Services {
		control := resolveControlURL(base, svc.ControlURL)
		if control == "" {
			continue
		}
		switch {
		case strings.Contains(svc.ServiceType, "AVTransport"):
			dev.AVTransportControlURL = control
			if u, e := url.Parse(control); e == nil {
				dev.Host = u.Hostname()
			}
		case strings.Contains(svc.ServiceType, "RenderingControl"):
			dev.RenderingControlURL = control
		}
	}
	return dev, nil
}

// resolveControlURL 把描述里的相对 controlURL 解析为绝对地址。
func resolveControlURL(base *url.URL, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	resolved := base.ResolveReference(u)
	if resolved.Host == "" {
		return ""
	}
	return resolved.String()
}
