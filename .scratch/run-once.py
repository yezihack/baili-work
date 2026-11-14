import struct, subprocess, sys, time, os

exe = r"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe"

with open(exe, "rb") as f:
    data = f.read(0x400)
peoff = struct.unpack_from("<I", data, 0x3C)[0]
assert data[peoff:peoff+4] == b"PE\0\0"
magic = struct.unpack_from("<H", data, peoff+24)[0]
subsys = struct.unpack_from("<H", data, peoff+24+68)[0]
names = {2: "WINDOWS_GUI", 3: "WINDOWS_CUI"}
print("PE magic:", hex(magic), "subsystem:", subsys, names.get(subsys))

p = subprocess.Popen([exe], cwd=os.path.dirname(exe),
                     stdout=subprocess.PIPE, stderr=subprocess.PIPE)
time.sleep(6)
print("poll after 6s:", p.poll())
if p.poll() is None:
    print("STILL RUNNING pid", p.pid)
    out, err = b"", b""
else:
    out, err = p.communicate()
    print("returncode:", p.returncode, hex(p.returncode & 0xFFFFFFFF))
print("stdout:", out.decode("utf-8", "replace")[:2000])
print("stderr:", err.decode("utf-8", "replace")[:2000])
