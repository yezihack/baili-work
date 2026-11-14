import ctypes, ctypes.wintypes as w, time, subprocess, os

k = ctypes.windll.kernel32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"

class PE32(ctypes.Structure):
    _fields_ = [("dwSize", w.DWORD), ("cntUsage", w.DWORD), ("th32ProcessID", w.DWORD),
                ("th32DefaultHeapID", ctypes.POINTER(ctypes.c_ulong)), ("th32ModuleID", w.DWORD),
                ("cntThreads", w.DWORD), ("th32ParentProcessID", w.DWORD),
                ("pcPriClassBase", ctypes.c_long), ("dwFlags", w.DWORD),
                ("szExeFile", ctypes.c_wchar * 260)]
class ME32(ctypes.Structure):
    _fields_ = [("dwSize", w.DWORD), ("th32ModuleID", w.DWORD), ("th32ProcessID", w.DWORD),
                ("GlblcntUsage", w.DWORD), ("ProccntUsage", w.DWORD),
                ("modBaseAddr", ctypes.POINTER(ctypes.c_byte)), ("modBaseSize", w.DWORD),
                ("hModule", w.HMODULE), ("szModule", ctypes.c_wchar * 256),
                ("szExePath", ctypes.c_wchar * 260)]

def snapshot():
    h = k.CreateToolhelp32Snapshot(2, 0)
    out = {}
    pe = PE32(); pe.dwSize = ctypes.sizeof(PE32)
    ok = k.Process32FirstW(h, ctypes.byref(pe))
    while ok:
        out[pe.th32ProcessID] = (pe.szExeFile, pe.th32ParentProcessID)
        ok = k.Process32NextW(h, ctypes.byref(pe))
    k.CloseHandle(h)
    return out

def modules(pid):
    h = k.CreateToolhelp32Snapshot(0x8 | 0x10, pid)
    if h == -1:
        return None
    res = []
    me = ME32(); me.dwSize = ctypes.sizeof(ME32)
    ok = k.Module32FirstW(h, ctypes.byref(me))
    while ok:
        res.append(me.szModule)
        ok = k.Module32NextW(h, ctypes.byref(me))
    k.CloseHandle(h)
    return res

KEY = ("duckdb.dll", "webview2loader.dll", "user32.dll", "ole32.dll", "combase.dll",
       "d3d11.dll", "msvcrt.dll", "vcruntime140.dll", "msvcp140.dll", "sqlite3.dll")

before = {pid for pid, (n, p) in snapshot().items() if n.lower() == "workbench.exe"}
print("已有 workbench.exe:", before, flush=True)

subprocess.Popen(["explorer.exe", exe])
seen = set(before)
last_mods = {}
t0 = time.time()
while time.time() - t0 < 12:
    time.sleep(0.3)
    snap = snapshot()
    cur = {pid for pid, (n, p) in snap.items() if n.lower() == "workbench.exe"}
    for pid in cur - seen:
        print(f"[{time.time()-t0:.1f}s] + 新进程 pid={pid}", flush=True)
        seen.add(pid)
    for pid in cur:
        mods = modules(pid)
        if mods is None:
            continue
        key = tuple(sorted(m for m in mods if m.lower() in KEY))
        if last_mods.get(pid) != key:
            last_mods[pid] = key
            print(f"[{time.time()-t0:.1f}s] pid={pid} 模块数={len(mods)} 关键={key}", flush=True)
    for pid in list(seen - cur):
        print(f"[{time.time()-t0:.1f}s] - 进程 pid={pid} 已退出", flush=True)
        seen.discard(pid)
