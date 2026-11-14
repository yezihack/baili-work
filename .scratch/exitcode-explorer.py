import ctypes, ctypes.wintypes as w, subprocess, time, os

u = ctypes.windll.user32
k = ctypes.windll.kernel32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"

def pids():
    out = subprocess.run(["tasklist", "/FI", "IMAGENAME eq workbench.exe", "/FO", "CSV", "/NH"],
                         capture_output=True, text=True, encoding="gbk", errors="replace").stdout
    res = []
    for line in out.splitlines():
        parts = [x.strip('"') for x in line.split('","')]
        if len(parts) >= 2 and parts[0].lower() == "workbench.exe":
            res.append(int(parts[1]))
    return res

subprocess.Popen(["explorer.exe", exe])
pid = 0
for _ in range(30):
    time.sleep(0.2)
    ps = pids()
    if ps:
        pid = ps[0]
        break
print("pid:", pid, flush=True)

# SYNCHRONIZE(0x00100000) | PROCESS_QUERY_LIMITED_INFORMATION(0x1000)
h = k.OpenProcess(0x00100000 | 0x1000, False, pid)
print("handle:", h, flush=True)
if h:
    r = k.WaitForSingleObject(h, 60000)
    code = w.DWORD()
    k.GetExitCodeProcess(h, ctypes.byref(code))
    print(f"wait={r} exitcode={code.value} hex={code.value & 0xFFFFFFFF:#010x}", flush=True)
    k.CloseHandle(h)
else:
    print("OpenProcess 失败:", k.GetLastError())
