package themeauto

import (
	"testing"
	"time"
)

func TestResolveBeijingDaylight(t *testing.T) {
	cst := time.FixedZone("CST", 8*3600)
	lat, lon := 39.9, 116.4 // 北京

	summerNoon := time.Date(2026, 6, 21, 12, 0, 0, 0, cst)
	r := Resolve(lat, lon, summerNoon)
	if r.Dark {
		t.Fatalf("夏至正午应为白昼，got dark=%v sunrise=%v sunset=%v", r.Dark, r.Sunrise, r.Sunset)
	}
	// 北京夏至日出约 04:45、日落约 19:47（地方时），允许 25 分钟误差
	assertHourMinute(t, "夏至日出", r.Sunrise, 4, 45, 25)
	assertHourMinute(t, "夏至日落", r.Sunset, 19, 47, 25)

	summerNight := time.Date(2026, 6, 21, 23, 0, 0, 0, cst)
	if !Resolve(lat, lon, summerNight).Dark {
		t.Fatal("夏至 23:00 应为黑夜")
	}

	winterNoon := time.Date(2026, 12, 21, 12, 0, 0, 0, cst)
	wr := Resolve(lat, lon, winterNoon)
	if wr.Dark {
		t.Fatalf("冬至正午应为白昼，got dark=%v sunrise=%v sunset=%v", wr.Dark, wr.Sunrise, wr.Sunset)
	}
	// 北京冬至日出约 07:32、日落约 16:54
	assertHourMinute(t, "冬至日出", wr.Sunrise, 7, 32, 25)
	assertHourMinute(t, "冬至日落", wr.Sunset, 16, 54, 25)
}

func TestResolveFallbackEquator(t *testing.T) {
	// 赤道 + UTC：终年接近 06:00 日出、18:00 日落（均时差可带来约 ±15 分钟偏移）
	utc := time.UTC
	r := Resolve(0, 0, time.Date(2026, 3, 20, 12, 0, 0, 0, utc))
	assertHourMinute(t, "赤道日出", r.Sunrise, 6, 0, 20)
	assertHourMinute(t, "赤道日落", r.Sunset, 18, 0, 20)
}

func TestResolvePolar(t *testing.T) {
	utc := time.UTC
	// 北纬 78°：夏至极昼、冬至极夜
	summer := Resolve(78, 15, time.Date(2026, 6, 21, 12, 0, 0, 0, utc))
	if summer.Dark || !summer.Polar {
		t.Fatalf("北纬 78° 夏至应为极昼，got %+v", summer)
	}
	winter := Resolve(78, 15, time.Date(2026, 12, 21, 12, 0, 0, 0, utc))
	if !winter.Dark || !winter.Polar {
		t.Fatalf("北纬 78° 冬至应为极夜，got %+v", winter)
	}
}

func assertHourMinute(t *testing.T, name string, got time.Time, wantH, wantM, toleranceMin int) {
	t.Helper()
	gotMin := got.Hour()*60 + got.Minute()
	wantMin := wantH*60 + wantM
	diff := gotMin - wantMin
	if diff < 0 {
		diff = -diff
	}
	if diff > toleranceMin {
		t.Errorf("%s: got %02d:%02d, want ~%02d:%02d (±%dmin)", name, got.Hour(), got.Minute(), wantH, wantM, toleranceMin)
	}
}
