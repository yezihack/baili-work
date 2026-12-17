//go:build windows

package traffic

import (
	"encoding/binary"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows 接口标志位与 TCP 表常量。
const (
	// MIB_IF_ROW2.InterfaceAndOperStatusFlags 位掩码（netioapi.h）。
	ifFlagHardwareInterface = 1 << 0
	ifFlagFilterInterface   = 1 << 1
	ifFlagConnectorPresent  = 1 << 2

	ifTypeSoftwareLoopback = 24
	ifTypePropVirtual      = 53
	ifTypeTunnel           = 131

	afINET  = 2
	afINET6 = 23

	// TCP_TABLE_OWNER_PID_ALL 返回所有状态的 TCP 连接及所属 PID。
	tcpTableOwnerPidAll = 5

	errInsufficientBuffer = 122

	szTCP4 = 24
	szTCP6 = 56

	tcpStateListen = 2

	// addrCacheTTL 网卡 IP 地址变动频率极低，缓存 15 秒减少后台每 2 秒轮询的系统调用开销。
	addrCacheTTL = 15 * time.Second
)

var (
	iphlpapi                = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetExtendedTCPTable = iphlpapi.NewProc("GetExtendedTcpTable")
)

// virtualKeywords 用于识别把 HardwareInterface 标为真但实质是虚拟/隧道的网卡描述。
var virtualKeywords = []string{
	"virtual",
	"vmware",
	"virtualbox",
	"hyper-v",
	"vethernet",
	"wsl",
	"wintun",
	"wireguard",
	"tailscale",
	"zerotier",
	"tap-windows",
	"tap-nordvpn",
	"openvpn",
	"clash",
	"mihomo",
	"meta tunnel",
	"sing-box",
	"singbox",
	"nekobox",
	"utun",
	"vswitch",
	"loopback",
	"teredo",
	"isatap",
	"6to4",
	"wan miniport",
	"npcap",
	"bluetooth device (personal area network)",
	"bluetooth pan",
}

type ipPair struct {
	v4 []string
	v6 []string
}

type winCollector struct {
	addrMu   sync.Mutex
	addrAt   time.Time
	addrByIf map[int]ipPair
}

func newCollector() (collector, error) {
	return &winCollector{}, nil
}

func (c *winCollector) Close() error { return nil }

// Adapters 调用 GetIfTable2Ex(MibIfTableNormal) 读取全部 64 位网卡计数器。
func (c *winCollector) Adapters() ([]rawAdapter, error) {
	var table *windows.MibIfTable2
	if err := windows.GetIfTable2Ex(windows.MibIfTableNormal, &table); err != nil {
		return nil, fmt.Errorf("读取系统网卡统计失败: %w", err)
	}
	if table == nil {
		return []rawAdapter{}, nil
	}
	defer windows.FreeMibTable(unsafe.Pointer(table))

	addrs := c.cachedAddresses()
	rows := unsafe.Slice(&table.Table[0], table.NumEntries)
	out := make([]rawAdapter, 0, len(rows))

	for i := range rows {
		r := &rows[i]
		// 防御性跳过任何 NDIS 过滤层接口，杜绝流量重复统计。
		if r.InterfaceAndOperStatusFlags&ifFlagFilterInterface != 0 {
			continue
		}

		alias := strings.TrimSpace(windows.UTF16ToString(r.Alias[:]))
		desc := strings.TrimSpace(windows.UTF16ToString(r.Description[:]))
		if alias == "" && desc == "" {
			continue
		}

		kind := classifyInterface(r.Type, r.InterfaceAndOperStatusFlags, alias, desc)
		linkSpeed := r.ReceiveLinkSpeed
		if r.TransmitLinkSpeed > linkSpeed && sanitizeLinkSpeed(r.TransmitLinkSpeed) > 0 {
			linkSpeed = r.TransmitLinkSpeed
		}
		if sanitizeLinkSpeed(linkSpeed) == 0 {
			linkSpeed = sanitizeLinkSpeed(r.TransmitLinkSpeed)
		}

		ip := addrs[int(r.InterfaceIndex)]
		out = append(out, rawAdapter{
			ID:           strconv.FormatUint(r.InterfaceLuid, 10),
			Index:        int(r.InterfaceIndex),
			Alias:        alias,
			Description:  desc,
			Kind:         kind,
			Up:           r.OperStatus == windows.IfOperStatusUp,
			MAC:          formatMAC(r.PhysicalAddress[:], r.PhysicalAddressLength),
			IPv4:         ip.v4,
			IPv6:         ip.v6,
			LinkSpeedBps: sanitizeLinkSpeed(linkSpeed),
			MTU:          r.Mtu,
			InOctets:     r.InOctets,
			OutOctets:    r.OutOctets,
			InErrors:     r.InErrors,
			OutErrors:    r.OutErrors,
			InDiscards:   r.InDiscards,
			OutDiscards:  r.OutDiscards,
		})
	}
	return out, nil
}

// Connections 采集本机当前全部非 LISTEN 状态的 TCP 连接及所属进程。
func (c *winCollector) Connections() ([]Connection, error) {
	names := processNames()
	out := make([]Connection, 0, 128)
	var errs []string

	for _, spec := range []struct {
		family string
		af     uint32
		size   int
	}{{"IPv4", afINET, szTCP4}, {"IPv6", afINET6, szTCP6}} {
		buf, err := fetchTCPTable(spec.af)
		if err != nil {
			errs = append(errs, spec.family+": "+err.Error())
			continue
		}
		for _, row := range splitRows(buf, spec.size) {
			cn, ok := parseTCPRow(row, spec.af, spec.family, names)
			if !ok {
				continue
			}
			out = append(out, cn)
		}
	}

	if len(out) == 0 && len(errs) > 0 {
		return []Connection{}, fmt.Errorf("%s", strings.Join(errs, "; "))
	}

	sort.Slice(out, func(i, j int) bool {
		si, sj := tcpStateRank(out[i].State), tcpStateRank(out[j].State)
		if si != sj {
			return si < sj
		}
		if out[i].Process != out[j].Process {
			return out[i].Process < out[j].Process
		}
		if out[i].RemoteAddr != out[j].RemoteAddr {
			return out[i].RemoteAddr < out[j].RemoteAddr
		}
		return out[i].LocalPort < out[j].LocalPort
	})
	return out, nil
}

func (c *winCollector) cachedAddresses() map[int]ipPair {
	c.addrMu.Lock()
	defer c.addrMu.Unlock()
	if c.addrByIf != nil && time.Since(c.addrAt) < addrCacheTTL {
		return c.addrByIf
	}
	res := map[int]ipPair{}
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, ifc := range ifaces {
			addrs, err := ifc.Addrs()
			if err != nil {
				continue
			}
			var pair ipPair
			for _, a := range addrs {
				ipNet, ok := a.(*net.IPNet)
				if !ok || ipNet.IP == nil {
					continue
				}
				if v4 := ipNet.IP.To4(); v4 != nil {
					pair.v4 = append(pair.v4, v4.String())
				} else {
					pair.v6 = append(pair.v6, ipNet.IP.String())
				}
			}
			res[ifc.Index] = pair
		}
	}
	c.addrByIf = res
	c.addrAt = time.Now()
	return res
}

// classifyInterface 将系统接口划分为物理网卡、虚拟/VPN 或回环。
func classifyInterface(ifType uint32, flags uint8, alias, desc string) string {
	if ifType == ifTypeSoftwareLoopback {
		return KindLoopback
	}
	if ifType == ifTypeTunnel || ifType == ifTypePropVirtual {
		return KindVirtual
	}
	low := strings.ToLower(alias + " " + desc)
	for _, kw := range virtualKeywords {
		if strings.Contains(low, kw) {
			return KindVirtual
		}
	}
	isHW := flags&ifFlagHardwareInterface != 0
	hasConn := flags&ifFlagConnectorPresent != 0
	if isHW && hasConn {
		return KindPhysical
	}
	return KindVirtual
}

func formatMAC(raw []byte, length uint32) string {
	if length == 0 || int(length) > len(raw) {
		return ""
	}
	parts := make([]string, length)
	for i := uint32(0); i < length; i++ {
		parts[i] = fmt.Sprintf("%02X", raw[i])
	}
	return strings.Join(parts, ":")
}

func fetchTCPTable(af uint32) ([]byte, error) {
	var size uint32
	ret, _, _ := procGetExtendedTCPTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, uintptr(af), uintptr(tcpTableOwnerPidAll), 0)
	if ret != errInsufficientBuffer && ret != 0 {
		return nil, fmt.Errorf("探测 TCP 表大小失败，返回码 %d", ret)
	}
	if size == 0 {
		return nil, nil
	}
	buf := make([]byte, size)
	ret, _, _ = procGetExtendedTCPTable.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		0,
		uintptr(af),
		uintptr(tcpTableOwnerPidAll),
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("读取 TCP 连接表失败，返回码 %d", ret)
	}
	return buf, nil
}

func splitRows(buf []byte, rowSize int) [][]byte {
	if len(buf) < 4 {
		return nil
	}
	n := binary.LittleEndian.Uint32(buf[:4])
	rows := make([][]byte, 0, n)
	for i := uint32(0); i < n; i++ {
		off := 4 + int(i)*rowSize
		if off+rowSize > len(buf) {
			break
		}
		rows = append(rows, buf[off:off+rowSize])
	}
	return rows
}

func parseTCPRow(row []byte, af uint32, family string, names map[uint32]string) (Connection, bool) {
	var stateCode, pid uint32
	var localAddr, remoteAddr string
	var localPort, remotePort int

	if af == afINET {
		stateCode = binary.LittleEndian.Uint32(row[0:4])
		if stateCode == tcpStateListen {
			return Connection{}, false
		}
		localAddr = ipv4String(binary.LittleEndian.Uint32(row[4:8]))
		localPort = int(ntohs(binary.LittleEndian.Uint32(row[8:12])))
		remoteAddr = ipv4String(binary.LittleEndian.Uint32(row[12:16]))
		remotePort = int(ntohs(binary.LittleEndian.Uint32(row[16:20])))
		pid = binary.LittleEndian.Uint32(row[20:24])
	} else {
		stateCode = binary.LittleEndian.Uint32(row[48:52])
		if stateCode == tcpStateListen {
			return Connection{}, false
		}
		localAddr = ipv6String(row[0:16], binary.LittleEndian.Uint32(row[16:20]))
		localPort = int(ntohs(binary.LittleEndian.Uint32(row[20:24])))
		remoteAddr = ipv6String(row[24:40], binary.LittleEndian.Uint32(row[40:44]))
		remotePort = int(ntohs(binary.LittleEndian.Uint32(row[44:48])))
		pid = binary.LittleEndian.Uint32(row[52:56])
	}

	return Connection{
		Protocol:   "TCP",
		Family:     family,
		LocalAddr:  localAddr,
		LocalPort:  localPort,
		RemoteAddr: remoteAddr,
		RemotePort: remotePort,
		State:      tcpStateName(stateCode),
		PID:        int(pid),
		Process:    names[pid],
	}, true
}

func tcpStateName(code uint32) string {
	switch code {
	case 1:
		return "CLOSED"
	case 2:
		return "LISTEN"
	case 3:
		return "SYN_SENT"
	case 4:
		return "SYN_RCVD"
	case 5:
		return "ESTABLISHED"
	case 6:
		return "FIN_WAIT1"
	case 7:
		return "FIN_WAIT2"
	case 8:
		return "CLOSE_WAIT"
	case 9:
		return "CLOSING"
	case 10:
		return "LAST_ACK"
	case 11:
		return "TIME_WAIT"
	case 12:
		return "DELETE_TCB"
	default:
		return fmt.Sprintf("STATE_%d", code)
	}
}

func tcpStateRank(state string) int {
	switch state {
	case "ESTABLISHED":
		return 0
	case "SYN_SENT", "SYN_RCVD":
		return 1
	case "CLOSE_WAIT", "FIN_WAIT1", "FIN_WAIT2", "CLOSING", "LAST_ACK":
		return 2
	case "TIME_WAIT":
		return 3
	default:
		return 4
	}
}

func ntohs(v uint32) uint16 {
	p := uint16(v & 0xFFFF)
	return p<<8 | p>>8
}

func ipv4String(v uint32) string {
	return net.IPv4(byte(v), byte(v>>8), byte(v>>16), byte(v>>24)).String()
}

func ipv6String(raw []byte, scopeID uint32) string {
	ip := net.IP(append([]byte(nil), raw...))
	if scopeID != 0 && ip.IsLinkLocalUnicast() {
		return ip.String() + "%" + fmt.Sprint(scopeID)
	}
	return ip.String()
}

func processNames() map[uint32]string {
	out := make(map[uint32]string, 256)
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		out[pe.ProcessID] = windows.UTF16ToString(pe.ExeFile[:])
	}
	return out
}
