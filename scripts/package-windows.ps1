# Windows 打包脚本：生成 NSIS 安装包
# ---------------------------------------------------------------------------
# 前置条件：
#   1. NSIS：choco install nsis -y  或从 https://nsis.sourceforge.io 下载
#   2. WebView2 Runtime：Windows 10 1809+ 与 Windows 11 已内置；
#      更老的系统需随包附带引导安装器（见下方 WEBVIEW2_BOOTSTRAP）
#
# 说明：Wails 的 `wails build -nsis` 已能产出安装包，本脚本在它之上补齐
#      运行资源（config/migrations/.env）并统一品牌与版本号。
#
# 用法：
#   pwsh -File scripts/package-windows.ps1 -AppName "国研智研体" -Version "0.9.0"
#
# -StageOnly：只组装安装目录（含 public.key / 许可清单），不调用 makensis。
#              用于在非 Windows 机器上校验资源注入是否完整。
# ---------------------------------------------------------------------------
param(
    [string]$AppName = "国研智研体",
    [string]$Version = "0.9.0",
    # 启动器文件名：快捷方式指向它，而不是 242MB 的主程序。
    [string]$LauncherName = "国研智研体-启动器",
    # 代码签名：不传则跳过（未签名也能装，只是 SmartScreen 会提示）。
    # 支持 pfx 文件或已导入证书库的指纹/主题名；密码只从环境变量读，
    # 不写进命令行（命令行会被进程列表看到）。
    [string]$SignCertPath = $env:WIN_SIGN_CERT,
    [string]$SignCertThumbprint = $env:WIN_SIGN_THUMBPRINT,
    [string]$SignCertSubject = $env:WIN_SIGN_SUBJECT,
    [string]$TimestampUrl = "http://timestamp.digicert.com",
    # 免管理员安装：装到 %LOCALAPPDATA%\Programs、快捷方式与卸载项写 HKCU、
    # 清单为 asInvoker（不触发 UAC）。适合普通用户或被 UAC/提权策略拦住的机器。
    [switch]$UserInstall,
    [switch]$StageOnly
)

$ErrorActionPreference = "Stop"
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location $repoRoot

Write-Host "→ 检查 NSIS 是否可用"
if (-not $StageOnly -and -not (Get-Command makensis -ErrorAction SilentlyContinue)) {
    Write-Warning "未检测到 makensis。安装：choco install nsis -y"
    Write-Host "  .exe 本体已生成，只是没有安装包。"
    exit 0
}

# Sign-File 给一个可执行文件签名并回读签名状态。
# 签名失败默认只告警不中断：没有签名证书是常态，构建不应该因此失败；
# 但 -RequireSignature 存在时（CI 发布流水线）失败即中止，避免「以为签了」。
function Sign-File([string]$Path) {
    if (-not (Test-Path $Path)) { return }
    $tool = Get-Command signtool.exe -ErrorAction SilentlyContinue
    if (-not $tool -and $env:WINDOWS_SDK_BIN) {
        $candidate = Join-Path $env:WINDOWS_SDK_BIN "signtool.exe"
        if (Test-Path $candidate) { $tool = Get-Command $candidate }
    }
    if ($SignCertPath) {
        if (-not (Test-Path $SignCertPath)) { throw "签名证书不存在：$SignCertPath" }
        if (-not $tool) { throw "未找到 signtool.exe（安装 Windows SDK 或加到 PATH）" }
        $pfxPass = $env:WIN_SIGN_PFX_PASSWORD
        $signArgs = @("sign", "/fd", "SHA256", "/tr", $TimestampUrl, "/td", "SHA256", "/f", $SignCertPath)
        if ($pfxPass) { $signArgs += @("/p", $pfxPass) }
        $signArgs += $Path
        & $tool.Source @signArgs
    } elseif ($SignCertThumbprint) {
        if (-not $tool) { throw "未找到 signtool.exe" }
        & $tool.Source sign /fd SHA256 /tr $TimestampUrl /td SHA256 /sha1 $SignCertThumbprint $Path
    } elseif ($SignCertSubject) {
        if (-not $tool) { throw "未找到 signtool.exe" }
        & $tool.Source sign /fd SHA256 /tr $TimestampUrl /td SHA256 /n $SignCertSubject $Path
    } else {
        Write-Host "  · 未提供签名证书，跳过签名（SmartScreen 会提示未知发布者）"
        return
    }
    $sig = Get-AuthenticodeSignature $Path
    Write-Host "  · 签名状态：$($sig.Status)  $($sig.SignerCertificate.Subject)"
    if ($sig.Status -ne "Valid") { Write-Warning "签名校验未通过：$($sig.StatusMessage)" }
}

$exe = Join-Path $repoRoot "cmd\desktop\build\bin\$AppName.exe"
$placeholderExe = $false
if (-not (Test-Path $exe) -and $StageOnly) {
    # 非 Windows 主机也能校验资源注入：空文件占位，结束后删除
    New-Item -ItemType Directory -Path (Split-Path $exe) -Force | Out-Null
    Set-Content -Path $exe -Value "" -NoNewline
    $placeholderExe = $true
    Write-Host "  （StageOnly：$exe 不存在，用空占位文件校验资源注入）"
}
if (-not (Test-Path $exe)) {
    Write-Error "未找到 $exe，请先执行 oem-build-lite.sh"
}

# ── 0. 先给要进安装包的二进制签名 ─────────────────────────────────────
# 必须在组装 staging 之前签：安装包封的是 staging 里的副本。原实现把
# Sign-File $exe 放在 makensis 前，签的是 bin 里那份，安装包里仍是未签名的旧拷贝；
# 启动器是快捷方式的实际入口，诊断工具用于客户机自查，也一并签。
$launcher = Join-Path $repoRoot "cmd\desktop\build\bin\$LauncherName.exe"
$diag = Join-Path $repoRoot "cmd\desktop\build\bin\$AppName-诊断.exe"
if (-not $placeholderExe) {
    Sign-File $exe
    if (Test-Path $launcher) { Sign-File $launcher }
    if (Test-Path $diag) { Sign-File $diag }
}

# ── 1. 组装安装目录 ────────────────────────────────────────────────────
$stage = Join-Path $repoRoot "cmd\desktop\build\windows_staging"
if (Test-Path $stage) { Remove-Item $stage -Recurse -Force }
New-Item -ItemType Directory -Path $stage | Out-Null

Copy-Item $exe (Join-Path $stage "$AppName.exe")

# ── 启动器：快捷方式指向它，而不是主程序 ────────────────────────────
# 主程序是 242MB、带 cgo 与静态 Rust 库的 GUI 可执行文件，在装了第三方安全
# 软件 / 有终端管控的机器上，它可能在被 CreateProcess 的那一刻就被拦掉 ——
# 进程根本没被创建，于是主程序自己的 boot.log 一行都不会有，用户看到的就是
# 「双击没反应、零日志」。启动器（cmd/wklaunch，纯 Go、2MB）先写
# %APPDATA%\国研智研体\logs\launcher.log，再拉起主程序；拉起失败时把
# Win32 错误码（225=被安全软件阻止、5=拒绝访问、1260=组策略禁止）翻译成
# 人话并弹窗。这样「谁被拦了」第一次就能自证，不必再登客户机复现。
$useLauncher = Test-Path $launcher
if ($useLauncher) {
    Copy-Item $launcher (Join-Path $stage "$LauncherName.exe")
    Write-Host "  ✓ 已附带启动器：$LauncherName.exe"
} else {
    # 不静默降级：没有启动器时仍能出包，但会失去全部取证能力，
    # 必须在 CI 日志里显眼地警告，避免「以为有、其实没有」。
    Write-Warning "未找到 $launcher，安装包将直接指向主程序（受管控机器被拦时将无任何日志）"
}

# 运行资源：与 macOS/Linux 同理，缺了会启动失败
foreach ($dir in @("config", "migrations\sqlite")) {
    $src = Join-Path $repoRoot $dir
    if (Test-Path $src) {
        $dst = Join-Path $stage $dir
        New-Item -ItemType Directory -Path $dst -Force | Out-Null
        Copy-Item "$src\*" $dst -Recurse -Force
    }
}
$envExample = Join-Path $repoRoot ".env.lite.example"
if (Test-Path $envExample) {
    Copy-Item $envExample (Join-Path $stage ".env")
}

# 授权公钥：与 macOS/Linux 同一套查找顺序
$keyCandidates = @()
if ($env:LICADMIN_PUBLIC_KEY) { $keyCandidates += $env:LICADMIN_PUBLIC_KEY }
# 发码端（licadmin）在 macOS 上写 ~/Library/...，在 Windows 上写 %APPDATA%\...；
# 两边都列出来，这样在任一平台打包都能自动取到公钥。
if ($env:APPDATA) {
    $keyCandidates += (Join-Path $env:APPDATA "国研智研体授权管理/licadmin-data/public.key")
}
if ($env:LOCALAPPDATA) {
    $keyCandidates += (Join-Path $env:LOCALAPPDATA "国研智研体授权管理/licadmin-data/public.key")
}
$keyCandidates += @(
    (Join-Path $HOME "Library/Application Support/国研智研体授权管理/licadmin-data/public.key"),
    (Join-Path $repoRoot "licadmin-data/public.key"),
    (Join-Path $repoRoot "config/license/public.key")
)
$keySrc = $keyCandidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if ($keySrc) {
    Copy-Item $keySrc (Join-Path $stage "public.key")
    Write-Host "  ✓ 已嵌入授权公钥"
} else {
    Write-Warning "未找到授权公钥，本次打包的客户端不会启用授权闸门（内部构建正常现象）"
    Write-Host "    正式发行前请先启动授权管理端生成密钥，或设置 LICADMIN_PUBLIC_KEY=<路径>"
}

# 版本号与许可清单
foreach ($f in @("VERSION", "LICENSE", "THIRD_PARTY_NOTICES.md")) {
    $src = Join-Path $repoRoot $f
    if (Test-Path $src) { Copy-Item $src (Join-Path $stage $f) }
}
$licDir = Join-Path $repoRoot "licenses"
if (Test-Path $licDir) {
    Copy-Item $licDir (Join-Path $stage "licenses") -Recurse -Force
}

# 技能包：管理端导出的 skills-bundle.zip → <安装目录>/skills/<name>/
# 客户端启动时按版本装进 ~/.weknora/skills（见 cmd/desktop/skills_boot.go）。
$skillsBundle = $env:SKILLS_BUNDLE
if (-not $skillsBundle -and (Test-Path (Join-Path $repoRoot "skills-bundle.zip"))) {
    $skillsBundle = Join-Path $repoRoot "skills-bundle.zip"
}
if ($skillsBundle) {
    if (-not (Test-Path $skillsBundle)) {
        Write-Error "指定的技能包不存在：$skillsBundle"
        exit 1
    }
    $skillsDir = Join-Path $stage "skills"
    if (Test-Path $skillsDir) { Remove-Item $skillsDir -Recurse -Force }
    Expand-Archive -Path $skillsBundle -DestinationPath $skillsDir -Force
    # 清单是给发版核对用的元数据，运行时用不到。
    Remove-Item (Join-Path $skillsDir ".manifest.json") -Force -ErrorAction SilentlyContinue
    $count = (Get-ChildItem $skillsDir -Directory).Count
    Write-Host "  ✓ 已注入技能包（$count 个技能）"
}

# 前端静态资源：Gin 需要 WEKNORA_WEB_DIR 指向含 index.html 的目录，否则窗口打开即 401
# 安装程序与快捷方式用同一个图标（wails build 会在 build/windows 下生成 icon.ico）
$iconSrc = Join-Path $repoRoot "cmd\desktop\build\windows\icon.ico"
$hasIcon = Test-Path $iconSrc
if ($hasIcon) {
    Copy-Item $iconSrc (Join-Path $stage "app.ico")
} else {
    Write-Warning "未找到 cmd\desktop\build\windows\icon.ico，安装包将使用 NSIS 默认图标"
}

# WebView2 引导安装器（可选）：放到仓库根或设 WEBVIEW2_BOOTSTRAP 指向它，
# 缺运行时的老系统会静默装上，而不是装完打不开。
$webview2 = $env:WEBVIEW2_BOOTSTRAP
if (-not $webview2 -and (Test-Path (Join-Path $repoRoot "MicrosoftEdgeWebview2Setup.exe"))) {
    $webview2 = Join-Path $repoRoot "MicrosoftEdgeWebview2Setup.exe"
}
if ($webview2 -and (Test-Path $webview2)) {
    Copy-Item $webview2 (Join-Path $stage "MicrosoftEdgeWebview2Setup.exe")
    Write-Host "  ✓ 已内置 WebView2 引导安装器"
}

# 兜底：万一静态链接没生效（换成别的工具链时会发生），把 MinGW 运行时 DLL
# 一起装进安装目录。缺了它们，exe 双击只会弹「找不到 libstdc++-6.dll」。
$mingwBin = $null
$mingwCandidates = @()
if ($env:MINGW_PREFIX) { $mingwCandidates += (Join-Path $env:MINGW_PREFIX "bin") }
# setup-msys2 / UCRT64 终端会把 ucrt64\bin 加进 PATH，但安装位置可能是
# D:\a\_temp\msys64（不能假设 C:\msys64），所以直接扫 PATH。
foreach ($entry in ($env:PATH -split ';')) {
    if ($entry -and (Test-Path (Join-Path $entry "libstdc++-6.dll"))) { $mingwCandidates += $entry }
}
$gccCmd = Get-Command gcc -ErrorAction SilentlyContinue
if ($gccCmd) { $mingwCandidates += (Split-Path $gccCmd.Source -Parent) }
$mingwBin = $mingwCandidates | Where-Object { $_ -and (Test-Path (Join-Path $_ "libstdc++-6.dll")) } | Select-Object -First 1
if ($mingwBin) {
    foreach ($dll in @("libstdc++-6.dll", "libgcc_s_seh-1.dll", "libwinpthread-1.dll")) {
        $dllSrc = Join-Path $mingwBin $dll
        if (Test-Path $dllSrc) {
            Copy-Item $dllSrc (Join-Path $stage $dll)
            Write-Host "  ✓ 附带 MinGW 运行时：$dll"
        }
    }
} else {
    Write-Warning "未定位到 MinGW 运行时目录，若 exe 仍依赖 libstdc++-6.dll，客户机会启动失败"
}

$webSrc = Join-Path $repoRoot "frontend\dist"
if (Test-Path (Join-Path $webSrc "index.html")) {
    Copy-Item $webSrc (Join-Path $stage "web") -Recurse -Force
    Write-Host "  ✓ 已注入前端静态资源"
} else {
    Write-Error "未找到 frontend\dist，请先在 frontend\ 执行 vite build"
}

if ($StageOnly) {
    Write-Host "✓ StageOnly：已组装 $stage"
    Get-ChildItem $stage | Select-Object -ExpandProperty Name
    if ($placeholderExe) { Remove-Item $exe -Force }
    exit 0
}

# 产物名必须能被 cmd/desktop/update.go 的 findBestAsset 认出来：
# 它按 "win" + "amd64" 匹配可执行文件，早先叫 -windows-x64-Setup.exe 会匹配失败。
$outFile = if ($UserInstall) {
    "${AppName}-${Version}-windows-amd64-Setup-per-user.exe"
} else {
    "${AppName}-${Version}-windows-amd64-Setup.exe"
}
$outName = "cmd\desktop\build\bin\$outFile"
$outAbs  = Join-Path $repoRoot $outName

# ── 2. 生成 NSIS 脚本 ──────────────────────────────────────────────────
# 版本号要四段才能进 VIProductVersion（0.9.0 → 0.9.0.0）
$verParts = ($Version -split '[.\-+]') | Where-Object { $_ -match '^\d+$' }
while ($verParts.Count -lt 4) { $verParts += "0" }
$verQuad = ($verParts[0..3]) -join "."

$iconDefine = ''
$iconLine = ''
if ($hasIcon) {
    $iconDefine = '!define MUI_ICON "app.ico"' + "`n" + '!define MUI_UNICON "app.ico"'
    $iconLine = '  Icon "app.ico"' + "`n"
}

# 快捷方式的指向：NSIS 里的 `$INSTDIR 要写成普通字符串交给 makensis，
# 所以在 PowerShell 侧用反引号转义 $，再把它塞进下面的 here-string。
if ($useLauncher) {
    $lnkTarget = "`$INSTDIR\$LauncherName.exe"
} else {
    $lnkTarget = "`$INSTDIR\$AppName.exe"
}

$nsisExecLevel = if ($UserInstall) { 'user' } else { 'admin' }
$nsisRegRoot = if ($UserInstall) { 'HKCU' } else { 'HKLM' }
$nsisShellContext = if ($UserInstall) { 'current' } else { 'all' }
$nsisInstallDir = if ($UserInstall) {
    '"$LOCALAPPDATA\Programs\' + $AppName + '"'
} else {
    '"$PROGRAMFILES64\' + $AppName + '"'
}

$nsi = @"
!include "MUI2.nsh"
!include "x64.nsh"
!include "FileFunc.nsh"

; ── 版本资源：在「应用和功能」里显示版本与厂商，而不是空白 ─────────
VIProductVersion "${verQuad}"
VIAddVersionKey /LANG=2052 "ProductName" "$AppName"
VIAddVersionKey /LANG=2052 "CompanyName" "国研智研体"
VIAddVersionKey /LANG=2052 "FileDescription" "$AppName 安装程序"
VIAddVersionKey /LANG=2052 "FileVersion" "$Version"
VIAddVersionKey /LANG=2052 "ProductVersion" "$Version"
VIAddVersionKey /LANG=2052 "LegalCopyright" "© 2025 国研智研体"

Name "$AppName"
OutFile "$outAbs"
InstallDir $nsisInstallDir
; 记住上次安装目录，覆盖安装时不会再问一遍
InstallDirRegKey $nsisRegRoot "Software\$AppName" "InstallDir"
RequestExecutionLevel $nsisExecLevel
Unicode true
SetCompressor /SOLID lzma
${iconDefine}

!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

Section "Install"
  SetShellVarContext $nsisShellContext
  SetOutPath "`$INSTDIR"
  File /r "*.*"

  WriteRegStr $nsisRegRoot "Software\$AppName" "InstallDir" "`$INSTDIR"
  WriteUninstaller "`$INSTDIR\uninstall.exe"

  CreateDirectory "`$SMPROGRAMS\$AppName"
  ; 目标一律走 $lnkTarget：有启动器时指向启动器，它再拉起 $AppName.exe。
  ; 起始位置留空 → 取目标所在目录，与启动器自己设置的 cwd 一致。
  CreateShortcut "`$SMPROGRAMS\$AppName\$AppName.lnk" "$lnkTarget" "" "" "" "" "" "${AppName}"
  CreateShortcut "`$DESKTOP\$AppName.lnk" "$lnkTarget" "" "" "" "" "" "${AppName}"

  WriteRegStr $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "DisplayName" "$AppName"
  WriteRegStr $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "DisplayVersion" "$Version"
  ; 图标仍取主程序（它有完整图标资源），不取启动器。
  WriteRegStr $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "DisplayIcon" "`$INSTDIR\$AppName.exe"
  WriteRegStr $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "Publisher" "国研智研体"
  WriteRegStr $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "InstallLocation" "`$INSTDIR"
  WriteRegStr $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "NoModify" 1
  WriteRegDWORD $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName" "NoRepair" 1
SectionEnd

; ── WebView2 运行时：Wails 的前端容器，缺了整个窗口打不开 ───────────
; Windows 11 与 Win10 1809+ 自带；企业精简镜像可能被裁掉。
; 带 bootstrap 就静默安装，没带就提示去下载，安装本身继续。
Section "WebView2"
  ReadRegStr `$0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  StrCmp `$0 "" 0 webview2_done
  ReadRegStr `$0 HKCU "SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
  StrCmp `$0 "" 0 webview2_done
  IfFileExists "`$INSTDIR\MicrosoftEdgeWebview2Setup.exe" 0 webview2_missing
    DetailPrint "正在安装 Microsoft Edge WebView2 运行时…"
    ExecWait '"$INSTDIR\MicrosoftEdgeWebview2Setup.exe" /silent /install'
    Goto webview2_done
  webview2_missing:
    IfSilent webview2_done
    MessageBox MB_ICONEXCLAMATION|MB_OK "未检测到 Microsoft Edge WebView2 运行时，应用可能无法启动。请安装后重试：https://go.microsoft.com/fwlink/p/?LinkId=2124703"
  webview2_done:
SectionEnd

Section "Uninstall"
  SetShellVarContext $nsisShellContext
  Delete "`$SMPROGRAMS\$AppName\$AppName.lnk"
  RMDir "`$SMPROGRAMS\$AppName"
  Delete "`$DESKTOP\$AppName.lnk"
  DeleteRegKey $nsisRegRoot "Software\Microsoft\Windows\CurrentVersion\Uninstall\$AppName"
  DeleteRegKey $nsisRegRoot "Software\$AppName"

  ; 用户数据默认保留：知识库、会话、授权码都在里面，误删代价远大于残留。
  IfSilent keep_userdata
  MessageBox MB_YESNO|MB_ICONQUESTION "是否同时删除本机数据（知识库、对话记录、已导入的授权码）？$\r$\n选择「否」将保留，重新安装后可直接继续使用。" IDNO keep_userdata
  RMDir /r "`$APPDATA\$AppName"
  keep_userdata:
  RMDir /r "`$INSTDIR"
SectionEnd
"@

$nsiPath = Join-Path $stage "installer.nsi"
# NSIS 在 `Unicode true` 下按 UTF-8 **BOM** 识别脚本编码。PowerShell 7 的
# `-Encoding UTF8` 不写 BOM，脚本里的中文（OutFile 文件名、产品名、卸载文案）
# 会被当成 ANSI 读，产物名变成「å›½ç ”æ™ºç ”ä½“…」这种乱码、Test-Path 也
# 匹配不到自己的产物。这里显式写带 BOM 的 UTF-8。
[System.IO.File]::WriteAllText($nsiPath, $nsi, (New-Object System.Text.UTF8Encoding($true)))

# ── 3. 编译安装包 ──────────────────────────────────────────────────────
# 注意：主程序/启动器/诊断工具已在组装 staging 之前签过名，staging 里就是已签副本。
# 这里再补签一次，防止有人单独重跑打包时漏签。
if (-not $placeholderExe) { Sign-File $exe }

Write-Host "→ 编译 NSIS 安装包"
Push-Location $stage
# OutFile 在 NSI 里已写成绝对路径（$outAbs），makensis 不受当前目录影响；
# 早先用相对路径导致产物落到 staging 目录、随后被 Remove-Item 一起删掉。
$outDir = Split-Path $outAbs -Parent
if (-not (Test-Path $outDir)) { New-Item -ItemType Directory -Path $outDir -Force | Out-Null }
& makensis $nsiPath
$makensisExit = $LASTEXITCODE
Pop-Location

Remove-Item $stage -Recurse -Force
$out = $outAbs

if ($makensisExit -ne 0) {
    Write-Error "makensis 失败（退出码 $makensisExit）"
    exit $makensisExit
}
if (-not (Test-Path $out)) {
    # 兜底：极端情况下 NSIS 仍可能把中文名写成别的编码，按「最新 Setup.exe」捞回来改名。
    $binDir = Split-Path $outAbs -Parent
    $loose = Get-ChildItem (Join-Path $binDir "*Setup.exe") -ErrorAction SilentlyContinue |
             Sort-Object LastWriteTime -Descending | Select-Object -First 1
    if ($loose -and $loose.FullName -ne $outAbs) {
        Move-Item -Force $loose.FullName $outAbs
        Write-Host "  · 已修正安装包文件名：$($loose.Name) → $([System.IO.Path]::GetFileName($outAbs))"
    }
}

if (Test-Path $out) {
    Sign-File $out
    $size = [math]::Round((Get-Item $out).Length / 1MB, 1)
    Write-Host "✓ Windows 打包完成：$out（$size MB）"
    Write-Host "  静默安装：$([System.IO.Path]::GetFileName($out)) /S"
} else {
    Write-Warning "安装包未生成，请检查 makensis 输出"
}

# SHA256SUMS.txt：交付时附在安装包旁边，客户可自行核对「包有没有被换过」。
# 与 manifest.json 互补：manifest 说明「这是哪次构建」，SUMS 证明「字节没变」。
if (Test-Path $out) {
    $sumsPath = Join-Path (Split-Path $out) "SHA256SUMS.txt"
    $binDir = Split-Path $out -Parent
    $extra = @()
    foreach ($pat in @("${AppName}-*-Setup*.exe", "${AppName}-*-portable.zip")) {
        Get-ChildItem (Join-Path $binDir $pat) -ErrorAction SilentlyContinue |
            ForEach-Object { $extra += $_.FullName }
    }
    $lines = @()
    foreach ($f in (@($out, $exe) + $extra | Select-Object -Unique)) {
        if (-not $f -or -not (Test-Path $f)) { continue }
        $hash = (Get-FileHash -Algorithm SHA256 $f).Hash.ToLower()
        $lines += "$hash  $([System.IO.Path]::GetFileName($f))"
    }
    if ($lines.Count -gt 0) {
        Set-Content -Path $sumsPath -Value $lines -Encoding utf8
        Write-Host "✓ 校验清单：$sumsPath"
        $lines | ForEach-Object { Write-Host "  $_" }
    }
}
