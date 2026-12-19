; Update the icon location in place so an existing shortcut retains its
; arguments, AppUserModelID, working directory and other user preferences.
!macro BigToolsSetShortcutIcon shortcut
  !insertmacro IsShortcutTarget "${shortcut}" "$INSTDIR\${MAINBINARYNAME}.exe"
  Pop $3
  ${If} $3 = 1
    !insertmacro ComHlpr_CreateInProcInstance ${CLSID_ShellLink} ${IID_IShellLink} r0 ""
    ${If} $0 P<> 0
      ${IUnknown::QueryInterface} $0 '("${IID_IPersistFile}",.r1)'
      ${If} $1 P<> 0
        ${IPersistFile::Load} $1 '("${shortcut}", ${STGM_READWRITE}).r2'
        ${If} $2 = 0
          ${IShellLink::SetIconLocation} $0 '(w "$INSTDIR\bigTools_icon.ico", i 0)'
          ${IPersistFile::Save} $1 '("${shortcut}", 1)'
          System::Call 'shell32::SHChangeNotify(i 0x2000, i 0x5, w "${shortcut}", p 0)'
        ${EndIf}
        ${IUnknown::Release} $1 ""
      ${EndIf}
      ${IUnknown::Release} $0 ""
    ${EndIf}
  ${EndIf}
!macroend

!macro NSIS_HOOK_POSTINSTALL
  !insertmacro BigToolsSetShortcutIcon "$DESKTOP\${PRODUCTNAME}.lnk"
  !insertmacro BigToolsSetShortcutIcon "$SMPROGRAMS\${PRODUCTNAME}.lnk"
!macroend
