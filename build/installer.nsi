Unicode true
RequestExecutionLevel user
Name "BaiduPCS-Desktop"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\BaiduPCS-Desktop"
Icon "appicon\logo.ico"
UninstallIcon "appicon\logo.ico"
!include "MUI2.nsh"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"

!define REGKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\BaiduPCS-Desktop"
Section
  SetOutPath "$INSTDIR"
  File /r "${SOURCE}\*"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\BaiduPCS-Desktop.lnk" "$INSTDIR\BaiduPCS-Desktop.exe"
  WriteRegStr HKCU "${REGKEY}" "DisplayName" "BaiduPCS-Desktop"
  WriteRegStr HKCU "${REGKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${REGKEY}" "DisplayIcon" "$INSTDIR\BaiduPCS-Desktop.exe"
  WriteRegStr HKCU "${REGKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\BaiduPCS-Desktop.lnk"
  Delete "$INSTDIR\BaiduPCS-Desktop.exe"
  Delete "$INSTDIR\Uninstall.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
  Delete "$INSTDIR\licenses\*-LICENSE"
  Delete "$INSTDIR\licenses\*-NOTICE"
  Delete "$INSTDIR\licenses\npm-THIRD-PARTY-NOTICES.txt"
  RMDir "$INSTDIR\licenses"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${REGKEY}"
SectionEnd
