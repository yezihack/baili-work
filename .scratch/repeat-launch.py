import subprocess, time, os, sys

exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
log = os.path.expandvars(r"%LOCALAPPDATA%\workbench\logs\workbench.log")

for n in range(3):
    size0 = os.path.getsize(log)
    p = subprocess.Popen([exe], cwd=os.path.dirname(exe))
    alive_at = []
    for i in range(16):
        time.sleep(0.5)
        alive_at.append(p.poll() is None)
    grew = os.path.getsize(log) - size0
    print(f"第{n+1}次: 存活情况={' '.join('Y' if a else 'N' for a in alive_at)} 退出码={p.poll()} 日志增加={grew}字节", flush=True)
    if p.poll() is None:
        p.kill()
        p.wait()
    time.sleep(0.5)
