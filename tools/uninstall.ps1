# tbase 卸载脚本：删除程序、开始菜单快捷方式和注册表里的卸载项。
# 知识库数据在你选定的目录里，本脚本不会删除它。
$ErrorActionPreference = "Stop"
$InstallDir = "$env:LOCALAPPDATA\Programs\tbase"
$startMenu = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\tbase"
$uninstallKey = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\tbase"

if (Test-Path $startMenu) { Remove-Item $startMenu -Recurse -Force }
if (Test-Path $uninstallKey) { Remove-Item $uninstallKey -Recurse -Force }
if (Test-Path $InstallDir) {
    Remove-Item $InstallDir -Recurse -Force
}
Write-Host "已卸载。你的知识库目录没有被删除。"
