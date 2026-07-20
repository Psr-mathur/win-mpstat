#define MyAppName "win-mpstat"
#define MyAppVersion "1.0.0"
#define MyAppPublisher "Your Company / Name"
#define MyAppExeName "win-mpstat.exe"

[Setup]
AppId={{D8A29104-583B-4C91-A9E2-7104B8C18921}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={localappdata}\Programs\{#MyAppName}
DefaultGroupName={#MyAppName}
UninstallDisplayIcon={app}\{#MyAppExeName}
OutputDir=.
OutputBaseFilename=mpstat-installer
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
ChangesEnvironment=yes

[Files]
Source: "{#MyAppExeName}"; DestDir: "{app}"; Flags: ignoreversion

[UninstallDelete]
; Ensures generated shim is cleaned up on uninstall
Type: files; Name: "{app}\mpstat.cmd"

[Code]
const
  EnvironmentKey = 'Environment';

// Creates the mpstat.cmd alias shim that forwards commands to win-mpstat.exe
procedure CreateCmdShim();
var
  CmdFilePath: string;
  CmdContent: string;
begin
  CmdFilePath := ExpandConstant('{app}\mpstat.cmd');
  CmdContent := '@echo off' + #13#10 + '"%~dp0win-mpstat.exe" %*' + #13#10;
  SaveStringToFile(CmdFilePath, CmdContent, False);
end;

// Adds installation folder to User PATH
procedure AddToPath();
var
  OldPath, NewPath: string;
begin
  if RegQueryStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', OldPath) then
  begin
    if Pos(';' + ExpandConstant('{app}') + ';', ';' + OldPath + ';') = 0 then
    begin
      NewPath := OldPath;
      if (Length(NewPath) > 0) and (NewPath[Length(NewPath)] <> ';') then
        NewPath := NewPath + ';';
      NewPath := NewPath + ExpandConstant('{app}');
      RegWriteStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', NewPath);
    end;
  end
  else
  begin
    RegWriteStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', ExpandConstant('{app}'));
  end;
end;

// Removes installation folder from User PATH upon uninstall
procedure RemoveFromPath();
var
  OldPath, AppDir: string;
  PosApp: Integer;
begin
  if RegQueryStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', OldPath) then
  begin
    AppDir := ExpandConstant('{app}');
    PosApp := Pos(AppDir, OldPath);
    if PosApp > 0 then
    begin
      if (PosApp + Length(AppDir) <= Length(OldPath)) and (OldPath[PosApp + Length(AppDir)] = ';') then
        Delete(OldPath, PosApp, Length(AppDir) + 1)
      else if (PosApp > 1) and (OldPath[PosApp - 1] = ';') then
        Delete(OldPath, PosApp - 1, Length(AppDir) + 1)
      else
        Delete(OldPath, PosApp, Length(AppDir));
      
      RegWriteStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', OldPath);
    end;
  end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
  begin
    CreateCmdShim();
    AddToPath();
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
  begin
    RemoveFromPath();
  end;
end;