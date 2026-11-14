import ctypes, ctypes.wintypes as w, subprocess, time, os, shutil

k = ctypes.windll.kernel32
exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
exe_dir = os.path.dirname(exe)
data_dir = os.path.join(exe_dir, "data")
win_data = r"C:\Windows\data"

for d in (data_dir, win_data):
    if os.path.isdir(d):
        shutil.rmtree(d, ignore_errors=True)
print("清理完成，data 目录存在:", os.path.isdir(data_dir), os.path.isdir(win_data), flush=True)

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

subprocess.Popen(["explorer.exe", exe])
seen_roots = set()
for i in range(24):
    time.sleep(0.5)
    snap = snapshot()
    roots = {pid for pid, (n, pp) in snap.items() if n.lower() == "workbench.exe"}
    if not roots:
        if i > 2:
            print(f"t={i*0.5:.1f}s: workbench.exe 已消失", flush=True)
        continue
    # 收集根进程及其所有后代
    tree = {pid: n for pid, (n, pp) in snap.items() for root in roots if pp == root or pid == root}
    changed = True
    while changed:
        changed = False
        for pid, (n, pp) in snap.items():
            if pp in tree and pid not in tree:
                tree[pid] = n
                changed = True
    print(f"t={i*0.5:.1f}s roots={sorted(roots)} tree={sorted(set(tree.values()))}", flush=True)

print("--- 结果 ---", flush=True)
print("build/bin/data 被创建:", os.path.isdir(data_dir), os.listdir(data_dir) if os.path.isdir(data_dir) else "", flush=True)
print("C:\\Windows\\data 被创建:", os.path.isdir(win_data), flush=True)
print("进程仍在:", [n for n, pp in snapshot().values() if n.lower() == "workbench.exe"] or "无", flush=True)
