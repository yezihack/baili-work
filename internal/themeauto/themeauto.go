// Package themeauto 为「自动」主题模式提供昼夜判定。
//
// 输入经纬度与本地时刻，用 NOAA 简化太阳位置算法算出当天日出/日落（本地时间），
// 再判断当前处于白昼还是黑夜。算法纯计算、无外部依赖，便于在 Go 侧单测。
package themeauto

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"
)

// Location 是自动主题使用的地理位置。Source 标记来源，便于排查定位是否成功。
type Location struct {
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Source    string    `json:"source"`
	FetchedAt time.Time `json:"fetchedAt"`
}

// Valid 判断经纬度是否可用于计算（忽略 0/0 这种未初始化值）。
func (l Location) Valid() bool {
	return l.Source != "" && !(l.Latitude == 0 && l.Longitude == 0)
}

// Result 是一次昼夜判定的结果。Polar 表示处于极昼/极夜，此时 sunrise/sunset
// 仅作为占位（当天 00:00），调用方应以 Dark 为准。
type Result struct {
	Dark    bool
	Sunrise time.Time
	Sunset  time.Time
	Polar   bool
}

// solarZenith 是日出/日落采用的太阳天顶角（含大气折射与太阳半径修正）。
const solarZenith = 90.833

// Resolve 按给定经纬度与时刻计算当天昼夜。
//
// 采用 NOAA 的近似公式（误差约 1~2 分钟，足够主题切换使用）：
//   - 先按年内天数算均时差 eqtime 与太阳赤纬 decl；
//   - 再由天顶角反推日出/日落的时角；
//   - 把 UTC 分钟换算到 now 所在时区，处理跨午夜与极昼/极夜。
func Resolve(lat, lon float64, now time.Time) Result {
	dayOfYear := now.YearDay()
	gamma := (2 * math.Pi / 365.0) * float64(dayOfYear-1)

	eqtime := 229.18 * (0.000075 +
		0.001868*math.Cos(gamma) - 0.032077*math.Sin(gamma) -
		0.014615*math.Cos(2*gamma) - 0.040849*math.Sin(2*gamma))

	decl := 0.006918 -
		0.399912*math.Cos(gamma) + 0.070257*math.Sin(gamma) -
		0.006758*math.Cos(2*gamma) + 0.000907*math.Sin(2*gamma) -
		0.002697*math.Cos(3*gamma) + 0.00148*math.Sin(3*gamma)

	latRad := lat * math.Pi / 180.0
	zenithRad := solarZenith * math.Pi / 180.0
	cosHA := math.Cos(zenithRad)/(math.Cos(latRad)*math.Cos(decl)) -
		math.Tan(latRad)*math.Tan(decl)

	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if cosHA > 1 {
		// 极夜：太阳全天不升
		return Result{Dark: true, Sunrise: midnight, Sunset: midnight, Polar: true}
	}
	if cosHA < -1 {
		// 极昼：太阳全天不落
		return Result{Dark: false, Sunrise: midnight, Sunset: midnight, Polar: true}
	}

	haDeg := math.Acos(cosHA) * 180.0 / math.Pi
	sunriseUTC := 720.0 - 4.0*(lon+haDeg) - eqtime
	sunsetUTC := 720.0 - 4.0*(lon-haDeg) - eqtime

	_, offsetSec := now.Zone()
	offsetMin := float64(offsetSec) / 60.0
	sunriseLocal := normalizeMinutes(sunriseUTC + offsetMin)
	sunsetLocal := normalizeMinutes(sunsetUTC + offsetMin)

	sunrise := midnight.Add(time.Duration(sunriseLocal * float64(time.Minute)))
	sunset := midnight.Add(time.Duration(sunsetLocal * float64(time.Minute)))

	nowMin := float64(now.Hour())*60 + float64(now.Minute()) + float64(now.Second())/60
	isDaylight := func(m float64) bool {
		if sunriseLocal <= sunsetLocal {
			return m >= sunriseLocal && m < sunsetLocal
		}
		// 日出晚于日落（高纬度夏季附近）：白昼跨过午夜
		return m >= sunriseLocal || m < sunsetLocal
	}

	return Result{Dark: !isDaylight(nowMin), Sunrise: sunrise, Sunset: sunset}
}

func normalizeMinutes(m float64) float64 {
	m = math.Mod(m, 1440)
	if m < 0 {
		m += 1440
	}
	return m
}

// FallbackLocation 在网络定位不可用时的兜底：纬度取赤道、经度由本地 UTC 偏移反推。
// 赤道的日出/日落终年接近 6:00/18:00，配合本地经度相当于一个与时区对齐的固定时段，
// 虽不如真实纬度精确，但在离线场景下仍能给出合理的昼夜结果。
func FallbackLocation() Location {
	_, offsetSec := time.Now().Zone()
	lon := -float64(offsetSec) / 3600.0 * 15.0
	return Location{
		Latitude: 0,
		Longitude: lon,
		Source:   "timezone-fallback",
		FetchedAt: time.Now(),
	}
}

// FetchLocation 依次尝试多个免费 IP 定位服务，返回首个成功解析出经纬度的结果。
// 仅发送 IP 本身（不含用户数据）；全部失败时由调用方回退到 FallbackLocation。
func FetchLocation(ctx context.Context, client *http.Client) (Location, error) {
	endpoints := []string{
		"https://ipwho.is/",
		"https://ipapi.co/json/",
	}
	var lastErr error
	for _, ep := range endpoints {
		loc, err := fetchOne(ctx, client, ep)
		if err == nil {
			return loc, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no location endpoints configured")
	}
	return Location{}, lastErr
}

func fetchOne(ctx context.Context, client *http.Client, endpoint string) (Location, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Location{}, err
	}
	req.Header.Set("User-Agent", "bailiwork-theme-auto/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Location{}, fmt.Errorf("%s: HTTP %d", endpoint, resp.StatusCode)
	}

	var payload struct {
		Success   *bool    `json:"success"`
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return Location{}, fmt.Errorf("%s: decode: %w", endpoint, err)
	}
	if payload.Success != nil && !*payload.Success {
		return Location{}, fmt.Errorf("%s: service reported failure", endpoint)
	}
	if payload.Latitude == nil || payload.Longitude == nil {
		return Location{}, fmt.Errorf("%s: missing coordinates", endpoint)
	}
	return Location{
		Latitude:  *payload.Latitude,
		Longitude: *payload.Longitude,
		Source:    endpoint,
		FetchedAt: time.Now(),
	}, nil
}
