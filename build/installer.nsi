Unicode true

!ifndef INSTALL_SCOPE
  !define INSTALL_SCOPE "machine"
!endif
!ifndef FILE_VERSION
  !define FILE_VERSION "${VERSION}.0"
!endif

!define INFO_PROJECTNAME "BaiduPCS-Desktop"
!define INFO_COMPANYNAME "BaiduPCS-Desktop contributors"
!define INFO_PRODUCTNAME "BaiduPCS-Desktop"
!define INFO_PRODUCTVERSION "${VERSION}"
!define INFO_COPYRIGHT "Apache-2.0"
!define PRODUCT_EXECUTABLE "BaiduPCS-Desktop.exe"
!define UNINST_KEY_NAME "BaiduPCS-Desktop"
!define WAILS_INSTALL_SCOPE "${INSTALL_SCOPE}"
!define ARG_WAILS_AMD64_BINARY "${SOURCE}\BaiduPCS-Desktop.exe"

!define WAILS_WIN10_REQUIRED "本程序仅支持 Windows 10 及更高版本操作系统。"
!define WAILS_ARCHITECTURE_NOT_SUPPORTED "当前 Windows 系统架构不受支持（需 64 位 x64 系统）。"
!define WAILS_INSTALL_WEBVIEW_DETAILPRINT "正在检测并安装 Microsoft Edge WebView2 运行时..."

!include "wails_tools.nsh"

VIProductVersion "${FILE_VERSION}"
VIFileVersion "${FILE_VERSION}"
VIAddVersionKey "CompanyName" "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "网盘桌面安装程序"
VIAddVersionKey "ProductVersion" "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion" "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright" "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName" "${INFO_PRODUCTNAME}"

ManifestDPIAware true

!include "MUI2.nsh"
!define MUI_ICON "appicon\logo.ico"
!define MUI_UNICON "appicon\logo.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXECUTABLE}"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"

Name "${INFO_PRODUCTNAME}"
OutFile "${OUTPUT}"
!if "${WAILS_INSTALL_SCOPE}" == "user"
  InstallDir "$LOCALAPPDATA\Programs\${INFO_PROJECTNAME}"
  InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
!else
  InstallDir "$PROGRAMFILES64\${INFO_PROJECTNAME}"
  InstallDirRegKey HKLM "${UNINST_KEY}" "InstallLocation"
!endif
ShowInstDetails show

Function .onInit
  !insertmacro wails.checkArchitecture
FunctionEnd

Section "BaiduPCS-Desktop"
  !insertmacro wails.setShellContext
  !insertmacro wails.webview2runtime

  SetOutPath "$INSTDIR"
  File /r "${SOURCE}\*"

  CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
  CreateShortcut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

  !insertmacro wails.writeUninstaller
  SetRegView 64
  !if "${WAILS_INSTALL_SCOPE}" == "user"
    WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  !else
    WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  !endif
SectionEnd

Section "Uninstall"
  !insertmacro wails.setShellContext

  Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
  Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"
  Delete "$INSTDIR\${PRODUCT_EXECUTABLE}"
  Delete "$INSTDIR\Uninstall.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\NOTICE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
  Delete "$INSTDIR\licenses\*-LICENSE"
  Delete "$INSTDIR\licenses\*-NOTICE"
  Delete "$INSTDIR\licenses\npm-THIRD-PARTY-NOTICES.txt"
  RMDir "$INSTDIR\licenses"

  !insertmacro wails.deleteUninstaller
  RMDir "$INSTDIR"
SectionEnd
