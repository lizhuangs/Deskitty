[Setup]
AppId={{71499819-2E5F-431B-A35B-A242CCE2111B}
AppName=Deskitty
AppVersion={#ReleaseVersion}
DefaultDirName={autopf}\Deskitty
DisableDirPage=no
DisableProgramGroupPage=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=admin
UninstallDisplayIcon={app}\Deskitty.exe
OutputBaseFilename=Deskitty-Setup-x64
WizardStyle=modern
CloseApplications=yes
RestartApplications=no
UsePreviousTasks=no

[Languages]
Name: "zhcn"; MessagesFile: "ChineseSimplified.isl"

[Tasks]
Name: "startmenu"; Description: "创建开始菜单快捷方式"
Name: "desktopicon"; Description: "创建桌面快捷方式"; Flags: unchecked

[Run]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -NonInteractive -ExecutionPolicy RemoteSigned -File ""{app}\repair-shortcut-icons.ps1"" Common"; Flags: runhidden waituntilterminated
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -NonInteractive -ExecutionPolicy RemoteSigned -File ""{app}\repair-shortcut-icons.ps1"" User"; Flags: runhidden waituntilterminated runasoriginaluser
Filename: "{app}\Deskitty.exe"; WorkingDir: "{app}"; Description: "现在启动"; Flags: postinstall nowait runasoriginaluser

[Files]
Source: "Deskitty-desktop.ico"; DestDir: "{app}"; Permissions: users-modify; Flags: onlyifdoesntexist
Source: "repair-shortcut-icons.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "Deskitty.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Deskitty\Deskitty"; Filename: "{app}\Deskitty.exe"; IconFilename: "{app}\Deskitty-desktop.ico"; WorkingDir: "{app}"; Tasks: startmenu
Name: "{autodesktop}\Deskitty"; Filename: "{app}\Deskitty.exe"; IconFilename: "{app}\Deskitty-desktop.ico"; WorkingDir: "{app}"; Tasks: desktopicon
