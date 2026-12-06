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
Name: "{autoprograms}\Deskitty\Deskitty"; Filename: "{app}\Deskitty.exe"; IconFilename: "{app}\Deskitty-desktop.ico"; AppUserModelID: "Deskitty.Desktop"; WorkingDir: "{app}"; Tasks: startmenu
Name: "{autodesktop}\Deskitty"; Filename: "{app}\Deskitty.exe"; IconFilename: "{app}\Deskitty-desktop.ico"; AppUserModelID: "Deskitty.Desktop"; WorkingDir: "{app}"; Tasks: desktopicon

[Code]
function FindWindowExW(Parent, AfterWindow: HWND; ClassName: String; Title: Integer): HWND;
  external 'FindWindowExW@user32.dll stdcall';
function GetWindowThreadProcessId(Window: HWND; var ProcessId: Cardinal): Cardinal;
  external 'GetWindowThreadProcessId@user32.dll stdcall';
function OpenProcess(Access: Cardinal; Inherit: Integer; ProcessId: Cardinal): THandle;
  external 'OpenProcess@kernel32.dll stdcall';
function QueryFullProcessImageNameW(Process: THandle; Flags: Cardinal; Path: String; var Size: Cardinal): Integer;
  external 'QueryFullProcessImageNameW@kernel32.dll stdcall';
function PostThreadMessageW(ThreadId, Msg, WParam, LParam: Cardinal): Integer;
  external 'PostThreadMessageW@user32.dll stdcall';
function WaitForSingleObject(Handle: THandle; Timeout: Cardinal): Cardinal;
  external 'WaitForSingleObject@kernel32.dll stdcall';
function CloseHandle(Handle: THandle): Integer;
  external 'CloseHandle@kernel32.dll stdcall';

function CloseInstalledWindow(const ClassName, Target: String): String;
var
  Window: HWND;
  Process: THandle;
  Pid, ThreadId, Size: Cardinal;
  Path: String;
begin
  Result := '';
  Window := FindWindowExW(0, 0, ClassName, 0);
  while Window <> 0 do begin
    ThreadId := GetWindowThreadProcessId(Window, Pid);
    Process := OpenProcess($101000, 0, Pid);  // SYNCHRONIZE | PROCESS_QUERY_LIMITED_INFORMATION
    if Process <> 0 then begin
      try
        Size := 32768;
        SetLength(Path, Size);
        if QueryFullProcessImageNameW(Process, 0, Path, Size) <> 0 then begin
          SetLength(Path, Size);
          if CompareText(Path, Target) = 0 then begin
            Log(Format('Requesting graceful Deskitty exit (PID %d)', [Pid]));
            // 与已有 Viva 版本中托盘「退出」使用相同的应用事件循环消息。
            if PostThreadMessageW(ThreadId, $8012, 0, 0) <> 0 then begin
              if WaitForSingleObject(Process, 10000) = 0 then begin
                // 原窗口已销毁，从头查找同一安装目录的其他实例。
                Window := 0;
              end else Result := '等待 Deskitty 退出超时。请稍后重试。';
            end else Result := '无法通知 Deskitty 退出。请重试。';
          end;
        end;
      finally
        CloseHandle(Process);
      end;
    end;
    if Result <> '' then Exit;
    Window := FindWindowExW(0, Window, ClassName, 0);
  end;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Target: String;
begin
  Target := ExpandFileName(ExpandConstant('{app}\Deskitty.exe'));
  Result := CloseInstalledWindow('VivaStatusWindow', Target);
  if Result = '' then Result := CloseInstalledWindow('VivaNativeWindow', Target);
end;
