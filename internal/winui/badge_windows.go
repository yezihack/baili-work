//go:build windows

package winui

import (
	"errors"
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 任务栏叠加角标的绘制实现。
//
// 为什么不用 GDI+：64 位下 GDI+ 的 REAL 参数走 XMM 寄存器，Go 的 syscall 只能
// 填整数寄存器，传过去会是垃圾值。这里改用「GDI 画掩膜 + 自己算 alpha」的老办法：
//
//  1. CreateDIBSection 建一块 32bpp ARGB 画布（alpha 由我们自己写，GDI 不管）；
//  2. 胶囊底按几何距离场逐像素算抗锯齿（32×32 只有 1024 个点，开销可忽略）；
//  3. 文字用 GDI 的 DrawTextW 画到另一块画布（黑底白字 + ANTIALIASED），灰度即
//     覆盖率，再按预乘 alpha 合成到底图；
//  4. CreateIconIndirect 导出 HICON 交给 SetOverlayIcon。
//
// 画布固定 32×32，画一枚横向胶囊：半透明黑底 + 1px 半透明白描边 + 白色百分比。
// 系统会按 DPI 把角标缩到主图标的一半左右（150% 缩放时约 24px）。

const (
	badgeCanvasSize = 32
	badgeCapHeight  = 20.0
	badgeCapInset   = 1.0 // 胶囊左右各留 1px，文字有呼吸空间，也不压到圆角

	biRGB          = 0
	dibRGBColors   = 0
	antialiasedQ   = 4
	fwBold         = 700
	outDefaultQ    = 0
	clipDefault    = 0
	charsetDefault = 1

	dtCenter     = 0x0001
	dtVCenter    = 0x0004
	dtSingleLine = 0x0020
	dtNoPrefix   = 0x0800

	bkTransparent = 2
)

// 各层不透明度：黑底 86%、白描边 45%、文字全不透明。
// 底色不能太透——任务栏图标本身是白色块，透太多会糊成浅灰、白字就看不见了。
const (
	badgeFillAlpha   = 0.86
	badgeStrokeAlpha = 0.45
	badgeTextAlpha   = 1.0
)

var (
	modGdi32   = windows.NewLazySystemDLL("gdi32.dll")
	modUser32B = windows.NewLazySystemDLL("user32.dll")

	procCreateCompatibleDC = modGdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = modGdi32.NewProc("CreateDIBSection")
	procSelectObject       = modGdi32.NewProc("SelectObject")
	procDeleteObject       = modGdi32.NewProc("DeleteObject")
	procDeleteDC           = modGdi32.NewProc("DeleteDC")
	procCreateFontW        = modGdi32.NewProc("CreateFontW")
	procSetTextColor       = modGdi32.NewProc("SetTextColor")
	procSetBkColor         = modGdi32.NewProc("SetBkColor")
	procSetBkMode          = modGdi32.NewProc("SetBkMode")
	procCreateBitmap       = modGdi32.NewProc("CreateBitmap")

	// DrawTextW 在 user32 而不是 gdi32
	procDrawTextW          = modUser32B.NewProc("DrawTextW")
	procCreateIconIndirect = modUser32B.NewProc("CreateIconIndirect")
	procDestroyIcon        = modUser32B.NewProc("DestroyIcon")
)

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type iconInfo struct {
	IsIcon   int32
	XHotspot uint32
	YHotspot uint32
	Mask     uintptr
	Color    uintptr
}

type gdiRect struct {
	Left, Top, Right, Bottom int32
}

// dibCanvas 是一块 32bpp top-down DIB 及其内存视图，像素为预乘 ARGB（BGRA 序）。
type dibCanvas struct {
	hdc  uintptr
	hbmp uintptr
	old  uintptr
	bits []byte
	w, h int
}

func newDibCanvas(w, h int) (*dibCanvas, error) {
	hdc, _, _ := procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return nil, errors.New("创建角标内存 DC 失败")
	}
	bi := bitmapInfoHeader{
		Size:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		Width:       int32(w),
		Height:      -int32(h), // 负高度 = top-down，行序与像素索引一致
		Planes:      1,
		BitCount:    32,
		Compression: biRGB,
	}
	var bitsPtr unsafe.Pointer
	hbmp, _, _ := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bi)),
		dibRGBColors, uintptr(unsafe.Pointer(&bitsPtr)), 0, 0)
	if hbmp == 0 || bitsPtr == nil {
		procDeleteDC.Call(hdc)
		return nil, errors.New("创建角标位图失败")
	}
	old, _, _ := procSelectObject.Call(hdc, hbmp)
	bits := unsafe.Slice((*byte)(bitsPtr), w*h*4)
	for i := range bits {
		bits[i] = 0
	}
	return &dibCanvas{hdc: hdc, hbmp: hbmp, old: old, bits: bits, w: w, h: h}, nil
}

// release 释放 DC 与位图；位图所有权已交给图标时 detach 传 true。
func (c *dibCanvas) release(detach bool) {
	if c.hdc != 0 {
		if c.old != 0 {
			procSelectObject.Call(c.hdc, c.old)
		}
		procDeleteDC.Call(c.hdc)
		c.hdc = 0
	}
	if c.hbmp != 0 && !detach {
		procDeleteObject.Call(c.hbmp)
	}
	c.hbmp = 0
}

// blendGray 按预乘 over 合成一层灰阶（value=1 白 / 0 黑）。
func (c *dibCanvas) blendGray(idx int, alpha, value float64) {
	if alpha <= 0 || idx+3 >= len(c.bits) {
		return
	}
	inv := 1 - alpha
	premul := value * alpha
	dst := c.bits
	dst[idx] = clampByte(float64(dst[idx])*inv + premul*255)
	dst[idx+1] = clampByte(float64(dst[idx+1])*inv + premul*255)
	dst[idx+2] = clampByte(float64(dst[idx+2])*inv + premul*255)
	dst[idx+3] = clampByte(float64(dst[idx+3])*inv + alpha*255)
}

func clampByte(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return byte(v + 0.5)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// paintCapsule 逐像素画胶囊底（含 1px 描边），用距离场做抗锯齿。
func (c *dibCanvas) paintCapsule() {
	radius := badgeCapHeight / 2
	cy := (float64(c.h) - badgeCapHeight) / 2
	x0 := badgeCapInset + radius
	x1 := float64(c.w) - badgeCapInset - radius
	for y := 0; y < c.h; y++ {
		for x := 0; x < c.w; x++ {
			px := float64(x) + 0.5
			d := distanceToSegment(px, float64(y)+0.5, x0, cy+radius, x1, cy+radius)
			outer := clamp01(radius + 0.5 - d)
			if outer <= 0 {
				continue
			}
			idx := (y*c.w + x) * 4
			c.blendGray(idx, badgeStrokeAlpha*outer, 1)               // 白描边
			c.blendGray(idx, badgeFillAlpha*clamp01(radius-0.5-d), 0) // 内缩 1px 的黑底
		}
	}
}

func distanceToSegment(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	segLen2 := dx*dx + dy*dy
	t := 0.0
	if segLen2 > 0 {
		t = clamp01(((px-x0)*dx + (py-y0)*dy) / segLen2)
	}
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}

// drawTextMask 用 GDI 在纯黑画布上画白字，灰度即文字覆盖率。
func (c *dibCanvas) drawTextMask(text string, fontHeight int32) error {
	face, err := windows.UTF16PtrFromString("Segoe UI")
	if err != nil {
		return err
	}
	font, _, _ := procCreateFontW.Call(
		uintptr(-int(fontHeight)), 0, 0, 0, fwBold,
		0, 0, 0, charsetDefault,
		outDefaultQ, clipDefault, antialiasedQ,
		0, uintptr(unsafe.Pointer(face)),
	)
	if font == 0 {
		return errors.New("创建角标字体失败")
	}
	defer procDeleteObject.Call(font)
	prev, _, _ := procSelectObject.Call(c.hdc, font)
	defer procSelectObject.Call(c.hdc, prev)

	procSetTextColor.Call(c.hdc, 0x00FFFFFF)
	procSetBkColor.Call(c.hdc, 0x00000000)
	procSetBkMode.Call(c.hdc, bkTransparent)

	utf, err := windows.UTF16FromString(text)
	if err != nil {
		return err
	}
	rect := gdiRect{Left: 0, Top: 0, Right: int32(c.w), Bottom: int32(c.h)}
	procDrawTextW.Call(c.hdc, uintptr(unsafe.Pointer(&utf[0])), uintptr(len(utf)-1),
		uintptr(unsafe.Pointer(&rect)), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
	return nil
}

// compositeMask 把掩膜灰度当覆盖率，把白色按 alpha 合成到底图。
func (c *dibCanvas) compositeMask(mask *dibCanvas, alpha float64) {
	for i := 0; i+3 < len(mask.bits); i += 4 {
		cov := float64(mask.bits[i+2]) / 255 // 白字取 R 通道
		if cov <= 0.004 {
			continue
		}
		c.blendGray(i, alpha*cov, 1)
	}
}

// toIcon 把画布导出成 HICON，位图所有权转移给图标。
func (c *dibCanvas) toIcon() (uintptr, error) {
	maskBmp, _, _ := procCreateBitmap.Call(uintptr(c.w), uintptr(c.h), 1, 1, 0)
	info := iconInfo{IsIcon: 1, Mask: maskBmp, Color: c.hbmp}
	icon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&info)))
	if icon == 0 {
		if maskBmp != 0 {
			procDeleteObject.Call(maskBmp)
		}
		return 0, errors.New("导出 HICON 失败")
	}
	return icon, nil
}

func destroyIcon(h uintptr) {
	if h != 0 {
		procDestroyIcon.Call(h)
	}
}

// drawBadgeIcon 把短文本渲染成半透明胶囊 HICON；调用方负责 destroyIcon。
func drawBadgeIcon(text string) (uintptr, error) {
	if text == "" {
		return 0, errors.New("角标文本为空")
	}
	canvas, err := newDibCanvas(badgeCanvasSize, badgeCanvasSize)
	if err != nil {
		return 0, err
	}
	detach := false
	defer func() { canvas.release(detach) }()

	canvas.paintCapsule()

	mask, err := newDibCanvas(badgeCanvasSize, badgeCanvasSize)
	if err != nil {
		return 0, err
	}
	defer mask.release(false)
	if err := mask.drawTextMask(text, badgeFontHeight(text)); err != nil {
		return 0, err
	}
	canvas.compositeMask(mask, badgeTextAlpha)

	icon, err := canvas.toIcon()
	if err != nil {
		return 0, err
	}
	detach = true // 位图已交给 HICON，不能再 DeleteObject
	return icon, nil
}

// badgeFontHeight 按字符数选字号："100%" 这类四字符要缩一档才不溢出胶囊。
func badgeFontHeight(text string) int32 {
	switch n := len([]rune(text)); {
	case n >= 5:
		return 10
	case n >= 4:
		return 10
	case n >= 3:
		return 13
	default:
		return 14
	}
}
