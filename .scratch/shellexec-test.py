import ctypes, ctypes.wintypes as w, subprocess, time, os, sys

exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
exe_dir = os.path.dirname(exe)

def procs():
    out = subprocess.run(["tasklist", "/FI", "IMAGENAME eq workbench.exe", "/FO", "CSV", "/NH"],
                         capture_output=True, text=True, encoding="gbk", errors="replace").stdout
    return out.strip()

print("before:", repr(procs()))

# 模拟资源管理器双击：ShellExecuteW
r = ctypes.windll.shell32.ShellExecuteW(None, "open", exe, None, exe_dir, 1)
print("ShellExecuteW ret:", r, "(>32 表示成功)")

for i in range(10):
    time.sleep(1)
    p = procs()
    print(f"t={i+1}s ->", p.replace("\n", " | "))
