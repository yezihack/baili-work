import subprocess, time, os, sys

exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"
d = os.path.dirname(exe)

p = subprocess.Popen([exe], cwd=d)
print("pid:", p.pid, flush=True)
for i in range(40):
    rc = p.poll()
    if rc is not None:
        print(f"exit after ~{i*0.25:.2f}s rc={rc} hex={rc & 0xFFFFFFFF:#x}", flush=True)
        break
    time.sleep(0.25)
else:
    print("still running after 10s", flush=True)
