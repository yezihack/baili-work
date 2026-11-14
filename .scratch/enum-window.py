import ctypes, ctypes.wintypes as w, subprocess

u = ctypes.windll.user32
EnumWindowsProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)

def pname(pid):
    out = subprocess.run(["tasklist", "/FI", f"PID eq {pid}", "/FO", "CSV", "/NH"],
                         capture_output=True, text=True, encoding="gbk", errors="replace").stdout
    return out.strip().split(",")[0].strip('"') if out.strip() else "?"

rows = []
def cb(hwnd, lparam):
    cls = ctypes.create_unicode_buffer(256)
    u.GetClassNameW(hwnd, cls, 256)
    buf = ctypes.create_unicode_buffer(512)
    u.GetWindowTextW(hwnd, buf, 512)
    p = w.DWORD()
    u.GetWindowThreadProcessId(hwnd, ctypes.byref(p))
    if cls.value in ("wailsWindow",) or "wails" in cls.value.lower():
        rect = w.RECT(); u.GetWindowRect(hwnd, ctypes.byref(rect))
        rows.append((hwnd, cls.value, buf.value, u.IsWindowVisible(hwnd), p.value,
                     (rect.left, rect.top, rect.right, rect.bottom)))
    return True
u.EnumWindows(EnumWindowsProc(cb), 0)
print("wails 窗口数:", len(rows))
for r in rows:
    print(f"  hwnd={r[0]} cls={r[1]} title={r[2]!r} visible={r[3]} pid={r[4]} rect={r[5]} proc={pname(r[4])}")

print("--- workbench 进程 ---")
print(subprocess.run(["tasklist", "/FI", "IMAGENAME eq workbench.exe", "/FO", "CSV", "/NH"],
                     capture_output=True, text=True, encoding="gbk", errors="replace").stdout.strip())
