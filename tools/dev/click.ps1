param([int]$X=0,[int]$Y=0,[string]$Keys="",[int]$Sleep=500,[string]$Button="left",[int]$Wheel=0,[string]$DragTo="",[switch]$NoClick,[int]$Clicks=1)
Add-Type @"
using System; using System.Runtime.InteropServices;
public class M { [DllImport("user32.dll")] public static extern bool SetCursorPos(int x,int y);
 [DllImport("user32.dll")] public static extern void mouse_event(uint f,uint dx,uint dy,uint d,IntPtr e);
 [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
 [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h,out RECT r);
 [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
 public struct RECT { public int Left,Top,Right,Bottom; } }
"@
$p=Get-Process tbase -ErrorAction SilentlyContinue | Where-Object { $_.MainWindowHandle -ne 0 } | Select-Object -First 1
if ($null -eq $p) { Write-Output "no window"; exit 1 }
# A click whose window is not yet foreground is eaten by Windows, so retry
# until the target really has focus before pressing.
for ($i = 0; $i -lt 20; $i++) {
[void][M]::SetForegroundWindow($p.MainWindowHandle)
Start-Sleep -Milliseconds 80
if ([M]::GetForegroundWindow() -eq $p.MainWindowHandle) { break }
}
$r=New-Object M+RECT; [void][M]::GetWindowRect($p.MainWindowHandle,[ref]$r)
# Release any left button left down by an earlier call: a held button makes
# every row the pointer crosses fire Clicked, which opens the wrong things.
[M]::mouse_event(0x0004,0,0,0,[IntPtr]::Zero)
[void][M]::SetCursorPos($r.Left+$X,$r.Top+$Y); Start-Sleep -Milliseconds 400
if (-not $NoClick) {
for ($c = 0; $c -lt $Clicks; $c++) {
if ($Button -eq "right") { [M]::mouse_event(0x0008,0,0,0,[IntPtr]::Zero); [M]::mouse_event(0x0010,0,0,0,[IntPtr]::Zero) } else { [M]::mouse_event(0x0002,0,0,0,[IntPtr]::Zero); [M]::mouse_event(0x0004,0,0,0,[IntPtr]::Zero) }
if ($DragTo -ne "") {
  $parts = $DragTo.Split(",")
  [M]::mouse_event(0x0002,0,0,0,[IntPtr]::Zero)
  for ($i=1; $i -le 12; $i++) {
    $mx = $X + [int](($parts[0]-$X)*$i/12)
    $my = $Y + [int](($parts[1]-$Y)*$i/12)
    [void][M]::SetCursorPos($r.Left+$mx, $r.Top+$my)
    Start-Sleep -Milliseconds 40
  }
  Start-Sleep -Milliseconds 250
  [M]::mouse_event(0x0004,0,0,0,[IntPtr]::Zero)
  Start-Sleep -Milliseconds 500
}
if ($Wheel -ne 0) { [M]::mouse_event(0x0800,0,0,[uint32]([int]($Wheel*120) -band 0xFFFFFFFF), [IntPtr]::Zero); Start-Sleep -Milliseconds 400 }
}
if ($c -lt $Clicks - 1) { Start-Sleep -Milliseconds 120 }
}
Start-Sleep -Milliseconds $Sleep
if ($Keys -ne "") { Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.SendKeys]::SendWait($Keys); Start-Sleep -Milliseconds 500 }
Write-Output "ok"
