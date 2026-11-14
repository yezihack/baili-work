@echo off
cd /d "G:\AIDevlop\agent-vibercoding\work-platform\build\bin"
echo === start %DATE% %TIME% === > "G:\AIDevlop\agent-vibercoding\work-platform\.scratch\out.txt"
"G:\AIDevlop\agent-vibercoding\work-platform\build\bin\workbench.exe" >> "G:\AIDevlop\agent-vibercoding\work-platform\.scratch\out.txt" 2>&1
echo === exit %ERRORLEVEL% === >> "G:\AIDevlop\agent-vibercoding\work-platform\.scratch\out.txt"
