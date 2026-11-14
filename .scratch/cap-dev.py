"""抓取 wails dev 窗口（PrintWindow，不抢焦点）用于 UI 走查。"""
import ctypes
import ctypes.wintypes as w
import sys

from PIL import Image

u = ctypes.windll.user32
g = ctypes.windll.gdi32

EnumProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
found = []


def cb(hwnd, lp):
    cls = ctypes.create_unicode_buffer(256)
    u.GetClassNameW(hwnd, cls, 256)
    if cls.value == "wailsWindow":
        buf = ctypes.create_unicode_buffer(512)
        u.GetWindowTextW(hwnd, buf, 512)
        r = w.RECT()
        u.GetWindowRect(hwnd, ctypes.byref(r))
        found.append((hwnd, buf.value, (r.left, r.top, r.right, r.bottom), u.IsWindowVisible(hwnd)))
    return True


u.EnumWindows(EnumProc(cb), 0)
print("found:", found)
if not found:
    sys.exit(1)

hwnd, title, rect, vis = found[0]
l, t, r, b = rect
W, H = r - l, b - t
print("size:", W, H, "visible:", vis)

hdc = u.GetWindowDC(hwnd)
mdc = g.CreateCompatibleDC(hdc)
bmp = g.CreateCompatibleBitmap(hdc, W, H)
g.SelectObject(mdc, bmp)
ok = u.PrintWindow(hwnd, mdc, 2)  # PW_RENDERFULLCONTENT
print("PrintWindow:", ok)


class BMI(ctypes.Structure):
    _fields_ = [
        ("biSize", w.DWORD), ("biWidth", w.LONG), ("biHeight", w.LONG),
        ("biPlanes", w.WORD), ("biBitCount", w.WORD), ("biCompression", w.DWORD),
        ("biSizeImage", w.DWORD), ("biXPelsPerMeter", w.LONG),
        ("biYPelsPerMeter", w.LONG), ("biClrUsed", w.DWORD), ("biClrImportant", w.DWORD),
    ]


bi = BMI()
bi.biSize = ctypes.sizeof(BMI)
bi.biWidth = W
bi.biHeight = -H
bi.biPlanes = 1
bi.biBitCount = 32
bi.biCompression = 0
buf = ctypes.create_string_buffer(W * H * 4)
g.GetDIBits(mdc, bmp, 0, H, buf, ctypes.byref(bi), 0)
img = Image.frombuffer("RGBA", (W, H), buf, "raw", "BGRA", 0, 1).convert("RGB")
out = sys.argv[1] if len(sys.argv) > 1 else r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\dev-window.png"
img.save(out)
print("saved", out)
