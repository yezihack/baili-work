; 百里觅码（bailiwork）Inno Setup 安装脚本
; CI 调用（在项目根目录）：iscc /DMyAppVersion=1.2.3 build\installer.iss
; 所有相对路径以本文件所在目录（build/）为基准。

#ifndef MyAppVersion
  #define MyAppVersion "0.0.0-dev"
#endif

#define MyAppName "百里觅码"
#define MyAppExeName "bailiwork.exe"
#define MyAppPublisher "yezihack"
#define MyAppURL "https://github.com/yezihack/baili-work"

[Setup]
AppId={{952195A1-D001-4EDC-9B88-5F6D88B0C9C0}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}
DefaultDirName={autopf}\bailiwork
DisableProgramGroupPage=yes
OutputDir=Output
OutputBaseFilename=bailiwork-Setup-{#MyAppVersion}
SetupIconFile=windows\icon.ico
UninstallDisplayIcon={app}\{#MyAppExeName}
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "zh"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加快捷方式:"

[Files]
Source: "bin\bailiwork.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Registry]
; 卸载时清理应用在运行期写入的当前用户开机启动项，不改动安装阶段状态
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: none; ValueName: "BailiWork"; Flags: dontcreatekey uninsdeletevalue
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"; ValueType: none; ValueName: "BailiWork"; Flags: dontcreatekey uninsdeletevalue

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "立即运行百里觅码"; Flags: nowait postinstall skipifsilent
