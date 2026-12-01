package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/themeauto"
)

// autoThemeHTTPClient 专用于 IP 定位请求：短超时，避免离线时拖慢首屏。
var autoThemeHTTPClient = &http.Client{Timeout: 5 * time.Second}

// autoThemeLocationTTL 是本地定位缓存的有效期：过期后重新定位，避免搬家/出差后
// 仍按旧经纬度计算日出日落。
const autoThemeLocationTTL = 7 * 24 * time.Hour

// AutoThemeInfo 是「自动」主题模式的解析结果，供前端初始化与周期刷新使用。
type AutoThemeInfo struct {
	Dark      bool    `json:"dark"`
	Sunrise   string  `json:"sunrise"`
	Sunset    string  `json:"sunset"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Source    string  `json:"source"`
}

// autoLocation 按「进程内缓存 → 工作台库缓存 → 时区兜底」同步返回经纬度，
// 首次没有缓存时另起 goroutine 做 IP 定位并回填缓存。定位请求绝不阻塞首屏；
// 前端周期刷新会自动拿到精确定位后的结果。
func (a *App) autoLocation() themeauto.Location {
	a.themeAutoMu.Lock()
	defer a.themeAutoMu.Unlock()
	if a.themeAutoLoc.Valid() {
		return a.themeAutoLoc
	}

	if a.store != nil {
		if v, ok, err := a.store.GetSetting(store.SettingGeoLocation); err == nil && ok && v != "" {
			var loc themeauto.Location
			if err := json.Unmarshal([]byte(v), &loc); err == nil && loc.Valid() &&
				time.Since(loc.FetchedAt) < autoThemeLocationTTL {
				a.themeAutoLoc = loc
				return loc
			}
		}
	}

	// 先用与时区对齐的赤道坐标同步兜底，后台再去取真实经纬度
	loc := themeauto.FallbackLocation()
	a.themeAutoLoc = loc
	if !a.themeAutoFetching {
		a.themeAutoFetching = true
		go a.fetchAutoLocation()
	}
	return loc
}

func (a *App) fetchAutoLocation() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	loc, err := themeauto.FetchLocation(ctx, autoThemeHTTPClient)

	a.themeAutoMu.Lock()
	defer a.themeAutoMu.Unlock()
	a.themeAutoFetching = false
	if err != nil {
		a.log.Warn().Err(err).Msg("自动主题定位失败，继续使用系统时区兜底")
		return
	}
	a.themeAutoLoc = loc
	if a.store != nil {
		if b, e := json.Marshal(loc); e == nil {
			if e := a.store.PutSetting(store.SettingGeoLocation, string(b)); e != nil {
				a.log.Warn().Err(e).Msg("缓存自动主题定位结果失败")
			}
		}
	}
}

// GetAutoTheme 返回当前时刻「自动」主题应呈现的明暗与当地日出/日落时间。
// 前端据此校正首屏状态，并在日出/日落附近定时刷新。
func (a *App) GetAutoTheme() AutoThemeInfo {
	loc := a.autoLocation()
	r := themeauto.Resolve(loc.Latitude, loc.Longitude, time.Now())
	return AutoThemeInfo{
		Dark:      r.Dark,
		Sunrise:   r.Sunrise.Format("15:04"),
		Sunset:    r.Sunset.Format("15:04"),
		Latitude:  loc.Latitude,
		Longitude: loc.Longitude,
		Source:    loc.Source,
	}
}
