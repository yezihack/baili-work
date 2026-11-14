"""在 wails dev 窗口里发送：点击相对坐标 → 输入文本 → 回车 → 截图。

用法: python .scratch/type-dev.py <relX> <relY> <text> [out.png]
"""
import ctypes
import ctypes.wintypes as w
import subprocess
import sys
import time

u = ctypes.windll.user32

# 关键结构：实现 unicode 文本注入（对 WebView2 有效）
ULONG_PTR = ctypes.c_ulonglong if ctypes.sizeof(ctypes.c_void_p) == 8 else ctypes.c_ulong


class KEYBDINPUT(ctypes.Structure):
    _fields_ = [
        ("wVk", w.WORD), ("wScan", w.WORD), ("dwFlags", w.DWORD),
        ("time", w.DWORD), ("dwExtraInfo", ULONG_PTR),
    ]


class INPUT(ctypes.Structure):
    _fields_ = [("type", w.DWORD), ("ki", KEYBDINPUT), ("padding", ctypes.c_ubyte * 8)]


def send_unicode(text):
    for ch in text:
        for flag in (0x0004, 0x0004 | 0x0002):  # KEYDOWN / KEYUP，KEYEVENTF_UNICODE
            inp = INPUT(type=1, ki=KEYBDINPUT(wVk=0, wScan=ord(ch), dwFlags=flag, time=0, dwExtraInfo=0))
            u.SendInput(1, ctypes.byref(inp), ctypes.sizeof(INPUT))
            time.sleep(0.012)


def send_vk(vk):
    for flag in (0, 0x0002):
        inp = INPUT(type=1, ki=KEYBDINPUT(wVk=vk, wScan=0, dwFlags=flag, time=0, dwExtraInfo=0))
        u.SendInput(1, ctypes.byref(inp), ctypes.sizeof(INPUT))
        time.sleep(0.03)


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
hwnd, (l, t, r, b) = found[0]

rel_x, rel_y, text = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
u.ShowWindow(hwnd, 9)
u.SetForegroundWindow(hwnd)
time.sleep(0.6)
u.SetCursorPos(l + rel_x, t + rel_y)
time.sleep(0.2)
u.mouse_event(0x0002, 0, 0, 0, 0)
u.mouse_event(0x0004, 0, 0, 0, 0)
time.sleep(0.5)

send_unicode(text)
time.sleep(0.4)
send_vk(0x0D)  # Enter
time.sleep(1.8)

out = sys.argv[4] if len(sys.argv) > 4 else r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\dev-typed.png"
subprocess.run([sys.executable, r"G:\AIDevlop\agent-vibercoding\work-platform\.scratch\cap-dev.py", out])
print("typed", text)
