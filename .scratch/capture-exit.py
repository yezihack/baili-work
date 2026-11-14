import subprocess, os, time, sys

exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
cwd = sys.argv[1] if len(sys.argv) > 1 else os.path.dirname(exe)
print("cwd:", cwd, flush=True)

p = subprocess.Popen([exe], cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
t0 = time.time()
try:
    out, _ = p.communicate(timeout=45)
    print(f"[exited after {time.time()-t0:.1f}s] rc={p.returncode} hex={p.returncode & 0xFFFFFFFF:#x}")
except subprocess.TimeoutExpired:
    print(f"[still alive after {time.time()-t0:.1f}s] 主动结束")
    p.kill()
    out, _ = p.communicate()
print("=== 进程输出（含 Go panic 栈） ===")
print(out.decode("utf-8", "replace")[:8000])
