# tbase 安装脚本（无需 NSIS）
#
# 把 tbase.exe 装到当前用户目录，创建开始菜单快捷方式，并登记卸载入口。
# 用法：解压 zip 后，在 PowerShell 里执行
#     powershell -ExecutionPolicy Bypass -File .\install.ps1
param(
    [string]$InstallDir = "$env:LOCALAPPDATA\Programs\tbase"
)

$ErrorActionPreference = "Stop"
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$exe = Join-Path $here "tbase.exe"
if (-not (Test-Path $exe)) {
    Write-Error "找不到 tbase.exe，请先解压整个压缩包再运行本脚本。"
}

Write-Host "安装目录: $InstallDir"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item $exe (Join-Path $InstallDir "tbase.exe") -Force
foreach ($extra in @("README.md", "LICENSE", "appicon.png", "appicon.ico")) {
    $src = Join-Path $here $extra
    if (Test-Path $src) { Copy-Item $src (Join-Path $InstallDir $extra) -Force }
}
Copy-Item $MyInvocation.MyCommand.Path (Join-Path $InstallDir "install.ps1") -Force
$uninstall = Join-Path $here "uninstall.ps1"
if (Test-Path $uninstall) { Copy-Item $uninstall (Join-Path $InstallDir "uninstall.ps1") -Force }

# 开始菜单快捷方式
$startMenu = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\tbase"
New-Item -ItemType Directory -Force -Path $startMenu | Out-Null
$ws = New-Object -ComObject WScript.Shell
$lnk = $ws.CreateShortcut((Join-Path $startMenu "tbase.lnk"))
$lnk.TargetPath = Join-Path $InstallDir "tbase.exe"
$lnk.WorkingDirectory = $InstallDir
$lnk.Description = "tbase 本地 Markdown 知识库"
$lnk.IconLocation = Join-Path $InstallDir "appicon.ico"
$lnk.Save()

# 卸载入口（设置 → 应用 里可见）
$uninstallKey = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\tbase"
New-Item -Force -Path $uninstallKey | Out-Null
Set-ItemProperty $uninstallKey "DisplayName" "tbase 本地知识库"
Set-ItemProperty $uninstallKey "DisplayVersion" "0.14.7"
Set-ItemProperty $uninstallKey "Publisher" "tbase"
Set-ItemProperty $uninstallKey "InstallLocation" $InstallDir
Set-ItemProperty $uninstallKey "DisplayIcon" (Join-Path $InstallDir "tbase.exe")
$uninstallCmd = "powershell.exe -ExecutionPolicy Bypass -File `"$InstallDir\uninstall.ps1`""
Set-ItemProperty $uninstallKey "UninstallString" $uninstallCmd
Set-ItemProperty $uninstallKey "NoModify" 1 -Type DWord
Set-ItemProperty $uninstallKey "NoRepair" 1 -Type DWord

Write-Host ""
Write-Host "已安装。开始菜单里可以找到 tbase；在「设置 → 应用」里可以卸载。"
Write-Host "首次运行：选择或新建一个知识库目录，设置密码即可。"
