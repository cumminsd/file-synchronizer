!define APP_NAME "File Synchronizer"
!ifndef APP_VERSION
  !define APP_VERSION "0.1.0"
!endif

Name "${APP_NAME} ${APP_VERSION}"
OutFile "..\..\dist\synchronizer-setup-${APP_VERSION}-amd64.exe"
Icon "icon.ico"
UninstallIcon "icon.ico"
InstallDir "$PROGRAMFILES64\File Synchronizer"
RequestExecutionLevel admin

Section "Install"
  SetOutPath "$INSTDIR"
  File "..\bin\synchronizer.exe"
  File "icon.ico"

  CreateDirectory "$SMPROGRAMS\File Synchronizer"
  CreateShortcut "$SMPROGRAMS\File Synchronizer\File Synchronizer.lnk" "$INSTDIR\synchronizer.exe" "" "$INSTDIR\icon.ico"
  CreateShortcut "$DESKTOP\File Synchronizer.lnk" "$INSTDIR\synchronizer.exe" "" "$INSTDIR\icon.ico"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\File Synchronizer\File Synchronizer.lnk"
  RMDir "$SMPROGRAMS\File Synchronizer"
  Delete "$DESKTOP\File Synchronizer.lnk"
  Delete "$INSTDIR\synchronizer.exe"
  Delete "$INSTDIR\icon.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd
