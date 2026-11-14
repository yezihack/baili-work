import ctypes, ctypes.wintypes as w, subprocess, time, os

u = ctypes.windll.user32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
log = os.path.expandvars(r"%LOCALAPPDATA%\workbench\logs\workbench.log")
offset = os.path.getsize(log)
print("log offset:", offset, flush=True)

# 与资源管理器双击等价：shell 以 open 动词执行
subprocess.Popen(["explorer.exe", exe])
time.sleep(1)

EnumProc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
def pids():
    out = subprocess.run(["tasklist", "/FI", "IMAGENAME eq workbench.exe", "/FO", "CSV", "/NH"],
                         capture_output=True, text=True, encoding="gbk", errors="replace").stdout
    res = []
    for line in out.splitlines():
        parts = [x.strip('"') for x in line.split('","')]
        if len(parts) >= 2 and parts[0].lower() == "workbench.exe":
            res.append(int(parts[1]))
    return res

for i in range(25):
    time.sleep(1)
    ps = pids()
    wins = []
    def cb(hwnd, lp):
        pid = w.DWORD(); u.GetWindowThreadProcessId(hwnd, ctypes.byref(pid))
        if pid.value in ps:
            cls = ctypes.create_unicode_buffer(256); u.GetClassNameW(hwnd, cls, 256)
            if cls.value == "wailsWindow":
                buf = ctypes.create_unicode_buffer(512); u.GetWindowTextW(hwnd, buf, 512)
                r = w.RECT(); u.GetWindowRect(hwnd, ctypes.byref(r))
                wins.append((buf.value, u.IsWindowVisible(hwnd), (r.left, r.top, r.right, r.bottom)))
        return True
    u.EnumWindows(EnumProc(cb), 0)
    print(f"t={i+1}s pids={ps} windows={wins}", flush=True)

print("=== 本次新增日志 ===")
with open(log, "r", encoding="utf-8", errors="replace") as f:
    f.seek(offset)
    print(f.read()[-4000:])
print("crash.log 存在:", os.path.exists(os.path.join(os.path.dirname(log), "crash.log")))
