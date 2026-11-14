import ctypes, ctypes.wintypes as w, time, os, sys

k = ctypes.windll.kernel32
u = ctypes.windll.user32
LOG = os.path.expandvars(r"%LOCALAPPDATA%\workbench\logs\workbench.log")

class PE32(ctypes.Structure):
    _fields_ = [("dwSize", w.DWORD), ("cntUsage", w.DWORD), ("th32ProcessID", w.DWORD),
                ("th32DefaultHeapID", ctypes.POINTER(ctypes.c_ulong)), ("th32ModuleID", w.DWORD),
                ("cntThreads", w.DWORD), ("th32ParentProcessID", w.DWORD),
                ("pcPriClassBase", ctypes.c_long), ("dwFlags", w.DWORD),
                ("szExeFile", ctypes.c_wchar * 260)]

def snapshot():
    h = k.CreateToolhelp32Snapshot(2, 0)  # TH32CS_SNAPPROCESS
    out = {}
    if h == -1:
        return out
    pe = PE32(); pe.dwSize = ctypes.sizeof(PE32)
    ok = k.Process32FirstW(h, ctypes.byref(pe))
    while ok:
        name = pe.szExeFile
        if name.lower().startswith("workbench"):
            out[pe.th32ProcessID] = (name, pe.th32ParentProcessID)
        ok = k.Process32NextW(h, ctypes.byref(pe))
    k.CloseHandle(h)
    return out

def pname(pid):
    h = k.OpenProcess(0x1000, False, pid)
    if not h:
        return "?"
    buf = ctypes.create_unicode_buffer(1024); size = w.DWORD(1024)
    ok = ctypes.windll.kernel32.QueryFullProcessImageNameW(h, 0, buf, ctypes.byref(size))
    k.CloseHandle(h)
    return buf.value if ok else "?"

EnumProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
def windows_of(pid):
    res = []
    def cb(hwnd, lp):
        p = w.DWORD(); u.GetWindowThreadProcessId(hwnd, ctypes.byref(p))
        if p.value == pid:
            cls = ctypes.create_unicode_buffer(256); u.GetClassNameW(hwnd, cls, 256)
            if cls.value in ("wailsWindow", "Chrome_WidgetWin_0"):
                buf = ctypes.create_unicode_buffer(512); u.GetWindowTextW(hwnd, buf, 512)
                res.append((cls.value, buf.value, u.IsWindowVisible(hwnd)))
        return True
    u.EnumWindows(EnumProc(cb), 0)
    return res

dur = int(sys.argv[1]) if len(sys.argv) > 1 else 120
prev = snapshot()
prev_size = os.path.getsize(LOG) if os.path.exists(LOG) else 0
print(f"[watch] 开始监视 {dur}s，日志基线 {prev_size} 字节", flush=True)
t0 = time.time()
while time.time() - t0 < dur:
    time.sleep(0.4)
    cur = snapshot()
    for pid in cur.keys() - prev.keys():
        name, ppid = cur[pid]
        print(f"[{time.strftime('%H:%M:%S')}] + 进程 {name} pid={pid} 父进程={ppid} ({pname(ppid)})", flush=True)
    for pid in prev.keys() - cur.keys():
        print(f"[{time.strftime('%H:%M:%S')}] - 进程 {prev[pid][0]} pid={pid} 已退出", flush=True)
    for pid, (name, ppid) in cur.items():
        ws = windows_of(pid)
        if ws:
            print(f"[{time.strftime('%H:%M:%S')}] 窗口 pid={pid}: {ws}", flush=True)
    if os.path.exists(LOG):
        size = os.path.getsize(LOG)
        if size > prev_size:
            with open(LOG, "r", encoding="utf-8", errors="replace") as f:
                f.seek(prev_size)
                chunk = f.read()
            for line in chunk.splitlines():
                if line.strip():
                    print(f"[log] {line}", flush=True)
            prev_size = size
        elif size < prev_size:
            print(f"[log] 文件被截断/重写，新大小 {size}", flush=True)
            prev_size = size
    prev = cur
print("[watch] 结束", flush=True)
