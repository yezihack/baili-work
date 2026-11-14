import ctypes, ctypes.wintypes as w, subprocess, time, os

k = ctypes.windll.kernel32
adv = ctypes.windll.advapi32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"

TOKEN_QUERY = 0x0008
TokenIntegrityLevel = 25

class SID_AND_ATTRIBUTES(ctypes.Structure):
    _fields_ = [("Sid", ctypes.c_void_p), ("Attributes", w.DWORD)]
class TOKEN_MANDATORY_LABEL(ctypes.Structure):
    _fields_ = [("Label", SID_AND_ATTRIBUTES)]

def integrity(pid):
    h = k.OpenProcess(0x0400 | 0x1000 | 0x0010, False, pid)  # QUERY_INFORMATION|LIMITED|VM_READ
    if not h:
        return f"open fail {k.GetLastError()}"
    th = w.HANDLE()
    if not adv.OpenProcessToken(h, TOKEN_QUERY, ctypes.byref(th)):
        k.CloseHandle(h); return f"token fail {k.GetLastError()}"
    size = w.DWORD(0)
    adv.GetTokenInformation(th, TokenIntegrityLevel, None, 0, ctypes.byref(size))
    buf = ctypes.create_string_buffer(size.value)
    ok = adv.GetTokenInformation(th, TokenIntegrityLevel, buf, size, ctypes.byref(size))
    k.CloseHandle(th); k.CloseHandle(h)
    if not ok:
        return "query fail"
    tml = ctypes.cast(buf, ctypes.POINTER(TOKEN_MANDATORY_LABEL)).contents
    cnt = ctypes.cast(tml.Label.Sid, ctypes.POINTER(w.BYTE))[0]  # SubAuthorityCount
    sub = ctypes.cast(tml.Label.Sid + 8 + 4 * (cnt - 1), ctypes.POINTER(w.DWORD)).contents.value
    names = {0x0000: "Untrusted", 0x1000: "Low", 0x2000: "Medium", 0x2100: "Medium+", 0x3000: "High", 0x4000: "System"}
    return f"{sub:#x} ({names.get(sub, '?')})"

class PE32(ctypes.Structure):
    _fields_ = [("dwSize", w.DWORD), ("cntUsage", w.DWORD), ("th32ProcessID", w.DWORD),
                ("th32DefaultHeapID", ctypes.POINTER(ctypes.c_ulong)), ("th32ModuleID", w.DWORD),
                ("cntThreads", w.DWORD), ("th32ParentProcessID", w.DWORD),
                ("pcPriClassBase", ctypes.c_long), ("dwFlags", w.DWORD),
                ("szExeFile", ctypes.c_wchar * 260)]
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

print("本 python 进程:", os.getpid(), integrity(os.getpid()), flush=True)
snap = snapshot()
for pid, (n, pp) in snap.items():
    if n.lower() in ("explorer.exe",) or n.lower().startswith("workbench"):
        print(f"  {n} pid={pid} 完整性={integrity(pid)}", flush=True)

subprocess.Popen(["explorer.exe", exe])
for i in range(12):
    time.sleep(0.4)
    for pid, (n, pp) in snapshot().items():
        if n.lower() == "workbench.exe":
            print(f"  [t={i*0.4:.1f}s] workbench.exe pid={pid} 完整性={integrity(pid)}", flush=True)
