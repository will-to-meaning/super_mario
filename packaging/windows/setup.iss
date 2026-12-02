#ifndef AppTitle
  #define AppTitle "Super Mario"
#endif
#ifndef InstallID
  #define InstallID "will-to-meaning.super-mario"
#endif

[Setup]
AppId={#InstallID}
AppName={#AppTitle}
AppVersion={#AppVersion}
DefaultDirName={autopf}\{#AppTitle}
DefaultGroupName={#AppTitle}
DisableDirPage=no
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
WizardStyle=modern
SetupIconFile=..\..\build\super-mario.ico
UninstallDisplayName={#AppTitle}
UninstallDisplayIcon={app}\super-mario.exe
VersionInfoDescription={#AppTitle} Setup
VersionInfoProductName={#AppTitle}
VersionInfoVersion={#FileVersion}
VersionInfoProductTextVersion={#AppVersion}
OutputDir=..\..\build
OutputBaseFilename=SuperMario-Setup-{#AppVersion}-x64
Compression=lzma2
SolidCompression=yes

[Languages]
#if FileExists(AddBackslash(CompilerPath) + "Languages\ChineseSimplified.isl")
  #define HasChinese
Name: "zh"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"
#endif
Name: "en"; MessagesFile: "compiler:Default.isl"

[CustomMessages]
#ifdef HasChinese
zh.LevelEditor=关卡编辑器
#endif
en.LevelEditor=Level Editor

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "..\..\build\windows-install\super-mario.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#AppTitle}"; Filename: "{app}\super-mario.exe"; WorkingDir: "{app}"
Name: "{group}\{cm:LevelEditor}"; Filename: "{app}\super-mario.exe"; Parameters: "edit"; WorkingDir: "{app}"
Name: "{autodesktop}\{#AppTitle}"; Filename: "{app}\super-mario.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\super-mario.exe"; Description: "{cm:LaunchProgram,{#AppTitle}}"; WorkingDir: "{app}"; Flags: nowait postinstall skipifsilent
