param([switch]$Quiet,[switch]$Https)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms,System.Drawing
$mutex = New-Object System.Threading.Mutex($false, 'Local\iPhoneFileBridgeTray')
if (-not $mutex.WaitOne(0)) { exit }
$child = $null; $tray = $null; $timer = $null; $url = $null
try {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = Join-Path $PSScriptRoot 'iPhoneFileBridge.exe'
  $psi.WorkingDirectory = $PSScriptRoot
  $psi.Arguments = '-tray-child -no-browser' + $(if($Https){' -https'}else{''})
  $psi.UseShellExecute = $false; $psi.CreateNoWindow = $true
  $psi.RedirectStandardInput = $true; $psi.RedirectStandardOutput = $true
  $child = [System.Diagnostics.Process]::Start($psi)
  $local = $null; $code = $null
  for($i=0;$i -lt 256;$i++) {
    $read = $child.StandardOutput.ReadLineAsync()
    if(-not $read.Wait(5000)){throw 'Server startup timed out.'}
    $line = $read.Result
    if($null -eq $line){throw 'Server failed to start. Check port 8765 and settings.'}
    if($line -match '^Windows: (https?://127\.0\.0\.1:\d+)$'){$local=$Matches[1]}
    if($line -match '^Windows-only recovery code \(localhost\): (\d{8})$'){$code=$Matches[1];break}
  }
  if(-not $local -or -not $code){throw 'Server startup information missing.'}
  $url = $local + '#' + $code
  $tray = New-Object System.Windows.Forms.NotifyIcon
  $tray.Icon = [System.Drawing.SystemIcons]::Application
  $tray.Text = 'iPhone File Bridge'; $tray.Visible = $true
  $menu = New-Object System.Windows.Forms.ContextMenuStrip
  $open = $menu.Items.Add('Open / 開く')
  $quit = $menu.Items.Add('Exit / 終了')
  $tray.ContextMenuStrip = $menu
  $open.Add_Click({Start-Process $url}); $tray.Add_DoubleClick({Start-Process $url})
  $quit.Add_Click({if([System.Windows.Forms.MessageBox]::Show('Stop server? Active transfers may be interrupted.','File Bridge','YesNo','Question') -eq 'Yes'){[System.Windows.Forms.Application]::ExitThread()}})
  $timer = New-Object System.Windows.Forms.Timer; $timer.Interval = 1000
  $timer.Add_Tick({if($child.HasExited){[System.Windows.Forms.MessageBox]::Show('File Bridge server stopped.');[System.Windows.Forms.Application]::ExitThread()}})
  $timer.Start()
  if(-not $Quiet){Start-Process $url}
  [System.Windows.Forms.Application]::Run()
} catch { [System.Windows.Forms.MessageBox]::Show($_.Exception.Message,'File Bridge') | Out-Null }
finally {
  if($timer){$timer.Stop();$timer.Dispose()};if($tray){$tray.Visible=$false;$tray.Dispose()}
  if($child){if(-not $child.HasExited){try{$child.StandardInput.WriteLine('stop');$child.StandardInput.Close()}catch{};if(-not $child.WaitForExit(35000)){$child.Kill();$child.WaitForExit()}};$child.Dispose()}
  $mutex.ReleaseMutex();$mutex.Dispose()
}
