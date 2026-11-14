import ctypes, ctypes.wintypes as w, subprocess, time, os
from PIL import Image  # 若未安装会报错

u = ctypes.windll.user32
g = ctypes.windll.gdi32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"

def pid_of():
    out = subprocess.run(["tasklist", "/FI", "IMAGENAME eq workbench.exe", "/FO", "CSV", "/NH"],
                         capture_output=True, text=True, encoding="gbk", errors="replace").stdout
    for line in out.splitlines():
        parts = [p.strip('"') for p in line.split('","')]
        if len(parts) >= 2 and parts[0].lower() == "workbench.exe":
            yield int(parts[1])

print("before pids:", list(pid_of()))
subprocess.Popen(["explorer.exe", exe])
for i in range(12):
    time.sleep(1)
    pids = list(pid_of())
    print(f"t={i+1}s pids={pids}")

time.sleep(2)
pids = list(pid_of())
EnumProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
found = []
def cb(hwnd, lp):
    p = w.DWORD(); u.GetWindowThreadProcessId(hwnd, ctypes.byref(p))
    cls = ctypes.create_unicode_buffer(256); u.GetClassNameW(hwnd, cls, 256)
    if cls.value == "wailsWindow":
        buf = ctypes.create_unicode_buffer(512); u.GetWindowTextW(hwnd, buf, 512)
        r = w.RECT(); u.GetWindowRect(hwnd, ctypes.byref(r))
        found.append((hwnd, buf.value, p.value, u.IsWindowVisible(hwnd), (r.left, r.top, r.right, r.bottom)))
    return True
u.EnumWindows(EnumProc(cb), 0)
print("wails windows:", found)

target = [f for f in found if f[2] in pids]
if target:
    hwnd, title, pid, vis, rect = target[0]
    u.SetForegroundWindow(hwnd)
    time.sleep(1)
    l, t, r, b = rect
    W, H = r - l, b - t
    print("capture window", title, rect, "visible", vis)
    hdc = u.GetWindowDC(hwnd)
    mdc = g.CreateCompatibleDC(hdc)
    bmp = g.CreateCompatibleBitmap(hdc, W, H)
    g.SelectObject(mdc, bmp)
    ok = g.BitBlt(mdc, 0, 0, W, H, hdc, 0, 0, 0x00CC0020)
    class BMI(ctypes.Structure):
        _fields_ = [("biSize", w.DWORD), ("biWidth", w.LONG), ("biHeight", w.LONG),
                    ("biPlanes", w.WORD), ("biBitCount", w.WORD), ("biCompression", w.DWORD),
                    ("biSizeImage", w.DWORD), ("biXPelsPerMeter", w.LONG),
                    ("biYPelsPerMeter", w.LONG), ("biClrUsed", w.DWORD), ("biClrImportant", w.DWORD)]
    bi = BMI(); bi.biSize = ctypes.sizeof(BMI); bi.biWidth = W; bi.biHeight = -H
    bi.biPlanes = 1; bi.biBitCount = 32; bi.biCompression = 0
    buf = ctypes.create_string_buffer(W * H * 4)
    lines = g.GetDIBits(mdc, bmp, 0, H, buf, ctypes.byref(bi), 0)
    print("BitBlt ok=", ok, "GetDIBits lines=", lines)
    img = Image.frombuffer("RGBA", (W, H), buf, "raw", "BGRA", 0, 1)
    out = r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\win-prod.png"
    img.convert("RGB").save(out)
    print("saved", out)
    # 采样中心区域颜色分布，判断是否白屏/全黑
    small = img.convert("RGB").resize((60, 40))
    colors = small.getcolors(60 * 40)
    colors.sort(reverse=True)
    print("top colors:", colors[:5])
else:
    print("没有找到属于 workbench.exe 的 wails 窗口")
