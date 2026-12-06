Unicode true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "FileFunc.nsh"

!define APP_NAME "BOXD"
!define APP_PUBLISHER "BOXD"
!define APP_COPYRIGHT "Copyright (c) BOXD contributors"
!define APP_REGKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\BOXD"

VIProductVersion "${APP_VERSION}"
VIAddVersionKey "ProductName" "${APP_NAME}"
VIAddVersionKey "FileDescription" "${APP_NAME} installer"
VIAddVersionKey "FileVersion" "${APP_VERSION}"
VIAddVersionKey "ProductVersion" "${APP_VERSION}"
VIAddVersionKey "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey "LegalCopyright" "${APP_COPYRIGHT}"

Name "${APP_NAME}"
OutFile "${APP_OUT}"
InstallDir "$LOCALAPPDATA\Programs\BOXD"
InstallDirRegKey HKCU "${APP_REGKEY}" "InstallLocation"
BrandingText "${APP_NAME} ${APP_VERSION}"
Icon "${APP_ICON}"
UninstallIcon "${APP_ICON}"

!define MUI_ABORTWARNING
!define MUI_ICON "${APP_ICON}"
!define MUI_UNICON "${APP_ICON}"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"

Section "BOXD" SecMain
  SetOutPath "$INSTDIR"
  File /oname=boxd-desktop.exe "${APP_EXE}"
  File /oname=boxd-desktop.ico "${APP_ICON}"

  CreateDirectory "$SMPROGRAMS\BOXD"
  CreateShortCut "$SMPROGRAMS\BOXD\BOXD.lnk" "$INSTDIR\boxd-desktop.exe" "" "$INSTDIR\boxd-desktop.ico" 0
  CreateShortCut "$DESKTOP\BOXD.lnk" "$INSTDIR\boxd-desktop.exe" "" "$INSTDIR\boxd-desktop.ico" 0
  System::Call "shell32::SHChangeNotify(i 0x08000000, i 0, i 0, i 0)"

  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr HKCU "${APP_REGKEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${APP_REGKEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${APP_REGKEY}" "Publisher" "${APP_PUBLISHER}"
  WriteRegStr HKCU "${APP_REGKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${APP_REGKEY}" "DisplayIcon" "$INSTDIR\boxd-desktop.ico,0"
  WriteRegStr HKCU "${APP_REGKEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${APP_REGKEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${APP_REGKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${APP_REGKEY}" "NoRepair" 1

  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegDWORD HKCU "${APP_REGKEY}" "EstimatedSize" "$0"
SectionEnd

Section "Uninstall"
  Delete "$SMPROGRAMS\BOXD\BOXD.lnk"
  RMDir "$SMPROGRAMS\BOXD"
  Delete "$DESKTOP\BOXD.lnk"
  Delete "$INSTDIR\boxd-desktop.exe"
  Delete "$INSTDIR\boxd-desktop.ico"
  Delete "$INSTDIR\uninstall.exe"
  System::Call "shell32::SHChangeNotify(i 0x08000000, i 0, i 0, i 0)"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${APP_REGKEY}"
  DetailPrint "User data in $APPDATA\boxd-desktop was preserved."
SectionEnd
