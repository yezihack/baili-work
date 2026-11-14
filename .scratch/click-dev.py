"""点击 wails 窗口内相对坐标（物理像素），用于把 dev 窗口切到目标页面。

用法: python .scratch/click-dev.py <relX> <relY> [out.png]
"""
import ctypes
import ctypes.wintypes as w
import subprocess
import sys
import time

u = ctypes.windll.user32

EnumProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
found = []


def cb(hwnd, lp):
    cls = ctypes.create_unicode_buffer(256)
    u.GetClassNameW(hwnd, cls, 256)
    if cls.value == "wailsWindow":
        r = w.RECT()
        u.GetWindowRect(hwnd, ctypes.byref(r))
        found.append((hwnd, (r.left, r.top, r.right, r.bottom)))
    return True


u.EnumWindows(EnumProc(cb), 0)
if not found:
    print("no wails window")
    sys.exit(1)

hwnd, (l, t, r, b) = found[0]
rel_x, rel_y = int(sys.argv[1]), int(sys.argv[2])
x, y = l + rel_x, t + rel_y

u.ShowWindow(hwnd, 9)
u.SetForegroundWindow(hwnd)
time.sleep(0.6)
u.SetCursorPos(x, y)
time.sleep(0.2)
u.mouse_event(0x0002, 0, 0, 0, 0)  # LEFTDOWN
time.sleep(0.08)
u.mouse_event(0x0004, 0, 0, 0, 0)  # LEFTUP
time.sleep(1.6)

out = sys.argv[3] if len(sys.argv) > 3 else r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\dev-click.png"
subprocess.run([sys.executable, r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\cap-dev.py", out])
print("clicked", (x, y))
