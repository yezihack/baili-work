//go:build windows

package winui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestBadgePreview 把角标渲染结果放大 8 倍落成 PNG，方便肉眼校对外观。
// 调试用：`go test -run TestBadgePreview -v ./internal/winui/` 会打印文件路径。
func TestBadgePreview(t *testing.T) {
	dir := t.TempDir()
	for _, text := range []string{"7%", "51%", "100%"} {
		canvas, err := newDibCanvas(badgeCanvasSize, badgeCanvasSize)
		if err != nil {
			t.Fatalf("画布: %v", err)
		}
		canvas.paintCapsule()
		mask, err := newDibCanvas(badgeCanvasSize, badgeCanvasSize)
		if err != nil {
			t.Fatalf("掩膜: %v", err)
		}
		if err := mask.drawTextMask(text, badgeFontHeight(text)); err != nil {
			t.Fatalf("文字: %v", err)
		}
		canvas.compositeMask(mask, badgeTextAlpha)

		const scale = 8
		img := image.NewRGBA(image.Rect(0, 0, badgeCanvasSize*scale, badgeCanvasSize*scale))
		for y := 0; y < badgeCanvasSize; y++ {
			for x := 0; x < badgeCanvasSize; x++ {
				i := (y*badgeCanvasSize + x) * 4
				b, g, r, a := canvas.bits[i], canvas.bits[i+1], canvas.bits[i+2], canvas.bits[i+3]
				var rr, gg, bb uint8
				if a > 0 { // 预乘还原
					rr = uint8(min(255, int(r)*255/int(a)))
					gg = uint8(min(255, int(g)*255/int(a)))
					bb = uint8(min(255, int(b)*255/int(a)))
				}
				// 叠到任务栏图标的白色底上看最坏情况的对比度
				const bgR, bgG, bgB = 245, 245, 245
				mix := func(fg, bg uint8) uint8 {
					return uint8((int(fg)*int(a) + int(bg)*(255-int(a))) / 255)
				}
				c := color.RGBA{mix(rr, bgR), mix(gg, bgG), mix(bb, bgB), 255}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.Set(x*scale+dx, y*scale+dy, c)
					}
				}
			}
		}
		path := filepath.Join(dir, "badge-"+text[:len(text)-1]+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("创建文件: %v", err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("编码: %v", err)
		}
		f.Close()
		t.Logf("已输出 %s", path)
		canvas.release(false)
		mask.release(false)
	}
}
