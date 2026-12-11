#ifndef AppVersion
  #define AppVersion "0.2.0"
#endif

[Setup]
AppId={{8F6E2C4A-3B9D-4A21-9E71-2C6F8A1D4E09}
AppName=Vellum
AppVersion={#AppVersion}
AppPublisher=aswrise
AppPublisherURL=https://github.com/aswrise/scratchpad
AppSupportURL=https://github.com/aswrise/scratchpad/issues
DefaultDirName={localappdata}\Programs\Vellum
DefaultGroupName=Vellum
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
DisableProgramGroupPage=yes
SetupIconFile=..\..\assets\icon.ico
UninstallDisplayIcon={app}\Vellum.exe
OutputDir=..\..\dist
OutputBaseFilename=Vellum-v{#AppVersion}-windows-amd64-setup
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
ChangesEnvironment=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked
Name: "addtopath"; Description: "Add vellum CLI to user PATH"; GroupDescription: "CLI & MCP:"

[Files]
Source: "..\..\dist\Vellum.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\vellum-cli.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\README.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Vellum"; Filename: "{app}\Vellum.exe"
Name: "{autodesktop}\Vellum"; Filename: "{app}\Vellum.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\Vellum.exe"; Description: "{cm:LaunchProgram,Vellum}"; Flags: nowait postinstall skipifsilent

[Code]
const
  EnvironmentKey = 'Environment';

procedure EnvAddPath(Path: string);
var
  Paths: string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', Paths) then
    Paths := '';
  if Pos(';' + Uppercase(Path) + ';', ';' + Uppercase(Paths) + ';') > 0 then
    exit;
  if (Paths <> '') and (Paths[Length(Paths)] <> ';') then
    Paths := Paths + ';';
  Paths := Paths + Path;
  RegWriteExpandStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', Paths);
end;

procedure EnvRemovePath(Path: string);
var
  Paths: string;
  P: Integer;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', Paths) then
    exit;
  P := Pos(';' + Uppercase(Path) + ';', ';' + Uppercase(Paths) + ';');
  if P = 0 then
    exit;
  Delete(Paths, P, Length(Path) + 1);
  if (Paths <> '') and (Paths[Length(Paths)] = ';') then
    Delete(Paths, Length(Paths), 1);
  RegWriteExpandStringValue(HKEY_CURRENT_USER, EnvironmentKey, 'Path', Paths);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if (CurStep = ssPostInstall) and WizardIsTaskSelected('addtopath') then
    EnvAddPath(ExpandConstant('{app}'));
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usPostUninstall then
    EnvRemovePath(ExpandConstant('{app}'));
end;
