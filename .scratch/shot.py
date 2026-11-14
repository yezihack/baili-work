import ctypes, ctypes.wintypes as w, subprocess, time, os, sys
from PIL import Image

u = ctypes.windll.user32
g = ctypes.windll.gdi32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
cwd = os.path.dirname(exe)

p = subprocess.Popen([exe], cwd=cwd)
print("pid:", p.pid, flush=True)
time.sleep(8)

EnumProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
found = []
def cb(hwnd, lp):
    pid = w.DWORD(); u.GetWindowThreadProcessId(hwnd, ctypes.byref(pid))
    if pid.value == p.pid:
        cls = ctypes.create_unicode_buffer(256); u.GetClassNameW(hwnd, cls, 256)
        buf = ctypes.create_unicode_buffer(512); u.GetWindowTextW(hwnd, buf, 512)
        r = w.RECT(); u.GetWindowRect(hwnd, ctypes.byref(r))
        found.append((hwnd, cls.value, buf.value, u.IsWindowVisible(hwnd), (r.left, r.top, r.right, r.bottom),
                      u.GetWindowLongW(hwnd, -16)))
    return True
u.EnumWindows(EnumProc(cb), 0)
print("alive:", p.poll() is None)
for f in found:
    print(f"  hwnd={f[0]} cls={f[1]} title={f[2]!r} visible={f[3]} rect={f[4]} style={f[5]:#x}")

target = [f for f in found if f[1] == "wailsWindow"]
if target:
    hwnd, cls, title, vis, rect, style = target[0]
    u.ShowWindow(hwnd, 9)  # SW_RESTORE
    u.SetForegroundWindow(hwnd)
    u.BringWindowToTop(hwnd)
    time.sleep(2)
    l, t, r, b = rect
    W, H = r - l, b - t
    hdc = u.GetDC(0)
    mdc = g.CreateCompatibleDC(hdc)
    bmp = g.CreateCompatibleBitmap(hdc, W, H)
    g.SelectObject(mdc, bmp)
    ok = g.BitBlt(mdc, 0, 0, W, H, hdc, l, t, 0x00CC0020)
    class BMI(ctypes.Structure):
        _fields_ = [("biSize", w.DWORD), ("biWidth", w.LONG), ("biHeight", w.LONG),
                    ("biPlanes", w.WORD), ("biBitCount", w.WORD), ("biCompression", w.DWORD),
                    ("biSizeImage", w.DWORD), ("biXPelsPerMeter", w.LONG),
                    ("biYPelsPerMeter", w.LONG), ("biClrUsed", w.DWORD), ("biClrImportant", w.DWORD)]
    bi = BMI(); bi.biSize = ctypes.sizeof(BMI); bi.biWidth = W; bi.biHeight = -H
    bi.biPlanes = 1; bi.biBitCount = 32; bi.biCompression = 0
    buf = ctypes.create_string_buffer(W * H * 4)
    g.GetDIBits(mdc, bmp, 0, H, buf, ctypes.byref(bi), 0)
    img = Image.frombuffer("RGBA", (W, H), buf, "raw", "BGRA", 0, 1).convert("RGB")
    out = r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\prod-window.png"
    img.save(out)
    print("saved", out, "BitBlt", ok)
else:
    print("没有 wailsWindow")

p.kill()
print("killed")
