param([switch]$AutoStart,[switch]$Https,[switch]$Uninstall)
$ErrorActionPreference = 'Stop'
$dest = Join-Path $env:LOCALAPPDATA 'Programs\iPhoneFileBridge'
$start = Join-Path ([Environment]::GetFolderPath('Programs')) 'iPhone File Bridge.lnk'
$auto = Join-Path ([Environment]::GetFolderPath('Startup')) 'iPhone File Bridge.lnk'
$programFiles = @('iPhoneFileBridge.exe','Tray.ps1','Install.ps1','README.md','SHA256SUMS.txt')
$legacyLicenseFiles = @('Go-LICENSE.txt','Go-PATENTS.txt','GO-WINDOWS-PACKAGES.txt','Go-x-crypto-LICENSE.txt','Go-x-net-LICENSE.txt','Go-x-sys-LICENSE.txt','Go-x-text-LICENSE.txt')
function Assert-SafePath([string]$Path) {
  $p = [IO.Path]::GetFullPath($Path)
  while ($p) {
    $item = Get-Item -LiteralPath $p -Force -ErrorAction SilentlyContinue
    if ($item -and ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw "Reparse point refused: $p" }
    $parent = [IO.Path]::GetDirectoryName($p)
    if ($parent -eq $p) { break }; $p = $parent
  }
}
function Remove-KnownFile([string]$Path) {
  Assert-SafePath $Path
  if (Test-Path -LiteralPath $Path -PathType Leaf) { Remove-Item -LiteralPath $Path -Force }
}
function Remove-EmptyDirectory([string]$Path) {
  Assert-SafePath $Path
  if ((Test-Path -LiteralPath $Path -PathType Container) -and @(Get-ChildItem -LiteralPath $Path -Force).Count -eq 0) { [IO.Directory]::Delete($Path,$false) }
}
function Remove-Version([string]$Path) {
  Assert-SafePath $Path
  Assert-SafePath (Join-Path $Path '.ifb-managed-version')
  if (-not (Test-Path -LiteralPath (Join-Path $Path '.ifb-managed-version') -PathType Leaf)) { return }
  foreach ($n in $programFiles) { Remove-KnownFile (Join-Path $Path $n) }
  $ld = Join-Path $Path 'licenses'; Assert-SafePath $ld
  if (Test-Path -LiteralPath $ld -PathType Container) { foreach ($f in Get-ChildItem -LiteralPath $ld -File -Force) { if ($f.Name -match '^(Go-[A-Za-z0-9-]+\.txt|GO-WINDOWS-PACKAGES\.txt)$') { Remove-KnownFile $f.FullName } } }
  Remove-EmptyDirectory (Join-Path $Path 'licenses')
  Remove-KnownFile (Join-Path $Path '.ifb-managed-version')
  Remove-EmptyDirectory $Path
}
$mutex = New-Object System.Threading.Mutex($false,'Local\iPhoneFileBridgeTray')
$locked = $false
try {
  try { $locked = $mutex.WaitOne(0) } catch [System.Threading.AbandonedMutexException] { $locked = $true }
  if (-not $locked -or (Get-Process -Name iPhoneFileBridge -ErrorAction SilentlyContinue)) { throw 'Exit File Bridge before installing or uninstalling.' }
  foreach ($p in @($dest,$start,$auto)) { Assert-SafePath $p }
  $shell = New-Object -ComObject WScript.Shell
  function Get-OwnedLink([string]$Path) {
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { return $null }
    $link = $shell.CreateShortcut($Path)
    $root = [regex]::Escape($dest)
    if ($link.Arguments -notmatch ('-File "' + $root + '(?:\\versions\\[0-9a-f]{32})?\\Tray\.ps1"(?:\s|$)')) { throw "Existing shortcut is not owned by File Bridge: $Path" }
    return $link
  }
  $oldStart = Get-OwnedLink $start; $oldAuto = Get-OwnedLink $auto
  if ($Uninstall) {
    foreach ($p in @($start,$auto)) { Remove-KnownFile $p }
    $versions = Join-Path $dest 'versions'; Assert-SafePath $versions
    if (Test-Path -LiteralPath $versions -PathType Container) {
      foreach ($v in Get-ChildItem -LiteralPath $versions -Directory -Force) { if ($v.Name -match '^[0-9a-f]{32}$') { Remove-Version $v.FullName } }
      Remove-EmptyDirectory $versions
    }
    # Legacy flat installs: remove only the historical allowlist, never user folders.
    if (($oldStart -and $oldStart.Arguments -match ([regex]::Escape((Join-Path $dest 'Tray.ps1')) + '"')) -or ($oldAuto -and $oldAuto.Arguments -match ([regex]::Escape((Join-Path $dest 'Tray.ps1')) + '"'))) {
      foreach ($n in $programFiles) { Remove-KnownFile (Join-Path $dest $n) }
      foreach ($n in $legacyLicenseFiles) { Remove-KnownFile (Join-Path $dest "licenses\$n") }
    } else { Write-Host 'Any unverified legacy flat installation is retained for manual review.' }
    Remove-EmptyDirectory (Join-Path $dest 'licenses'); Remove-EmptyDirectory $dest
    Write-Host 'Program shortcuts and known files removed. Configuration, transfer files and unknown files retained.'; return
  }
  # Fail before modifying installation if the CI candidate is incomplete.
  foreach ($n in $programFiles) { $p = Join-Path $PSScriptRoot $n; Assert-SafePath $p; if (-not (Test-Path -LiteralPath $p -PathType Leaf)) { throw "Missing candidate file: $n" } }
  $expected = (Get-Content -LiteralPath (Join-Path $PSScriptRoot 'SHA256SUMS.txt') -Raw).Trim()
  if ($expected -notmatch '^([a-fA-F0-9]{64})\s+\*?iPhoneFileBridge\.exe$') { throw 'Invalid executable checksum manifest.' }
  $hash = $Matches[1]
  if ((Get-FileHash -LiteralPath (Join-Path $PSScriptRoot 'iPhoneFileBridge.exe') -Algorithm SHA256).Hash -ne $hash) { throw 'Executable checksum mismatch.' }
  $srcLic = Join-Path $PSScriptRoot 'licenses'; Assert-SafePath $srcLic
  foreach ($n in @('Go-LICENSE.txt','Go-PATENTS.txt')) { if (-not (Test-Path -LiteralPath (Join-Path $srcLic $n) -PathType Leaf)) { throw "Missing license: $n" } }
  $id = [guid]::NewGuid().ToString('N'); $version = Join-Path $dest "versions\$id"
  Assert-SafePath $version; New-Item -ItemType Directory -Path $version -Force | Out-Null
  New-Item -ItemType File -Path (Join-Path $version '.ifb-managed-version') | Out-Null
  $backup = @{}; $changed = @()
  try {
    foreach ($n in $programFiles) {
      $from = Join-Path $PSScriptRoot $n; $to = Join-Path $version $n
      Copy-Item -LiteralPath $from -Destination $to
      if ((Get-FileHash -LiteralPath $from).Hash -ne (Get-FileHash -LiteralPath $to).Hash) { throw "Copy verification failed: $n" }
    }
    if ((Get-FileHash -LiteralPath (Join-Path $version 'iPhoneFileBridge.exe')).Hash -ne $hash) { throw 'Staged executable checksum mismatch.' }
    New-Item -ItemType Directory -Path (Join-Path $version 'licenses') | Out-Null
    $licenseFiles = @(Get-ChildItem -LiteralPath $srcLic -File -Force | ForEach-Object { if ($_.Name -notmatch '^(Go-[A-Za-z0-9-]+\.txt|GO-WINDOWS-PACKAGES\.txt)$') { throw "Unexpected license file: $($_.Name)" }; $_.Name })
    foreach ($n in $licenseFiles) { $from = Join-Path $srcLic $n; Assert-SafePath $from; if (Test-Path -LiteralPath $from -PathType Leaf) { $to = Join-Path $version "licenses\$n"; Copy-Item -LiteralPath $from -Destination $to; if ((Get-FileHash -LiteralPath $from).Hash -ne (Get-FileHash -LiteralPath $to).Hash) { throw "License copy failed: $n" } } }
    $useHttps = $Https -or ($oldStart -and $oldStart.Arguments -match ' -Https(?:\s|$)') -or ($oldAuto -and $oldAuto.Arguments -match ' -Https(?:\s|$)')
    $targets = @($start); if ($AutoStart -or $oldAuto) { $targets += $auto }
    foreach ($p in $targets) {
      Assert-SafePath $p
      if (Test-Path -LiteralPath $p -PathType Leaf) { $backup[$p] = [IO.File]::ReadAllBytes($p) } else { $backup[$p] = $null }
      $changed += $p
      $link = $shell.CreateShortcut($p)
      $link.TargetPath = Join-Path $PSHOME 'powershell.exe'
      $link.Arguments = '-NoProfile -STA -WindowStyle Hidden -ExecutionPolicy Bypass -File "' + (Join-Path $version 'Tray.ps1') + '"' + $(if ($p -eq $auto) {' -Quiet'}else{''}) + $(if ($useHttps) {' -Https'}else{''})
      $link.WorkingDirectory = $version; $link.IconLocation = (Join-Path $version 'iPhoneFileBridge.exe') + ',0'; $link.Save()
    }
  } catch {
    $failure = $_; $rollbackFailed = $false
    foreach ($p in $changed) { try { Assert-SafePath $p; if ($null -eq $backup[$p]) { Remove-KnownFile $p } else { [IO.File]::WriteAllBytes($p,[byte[]]$backup[$p]) } } catch { $rollbackFailed = $true; Write-Warning "Shortcut rollback failed: $p" } }
    if (-not $rollbackFailed) { Remove-Version $version } else { Write-Warning "Staged version retained: $version" }
    throw $failure
  }
  Write-Host "Installed: $version. Previous version, configuration and transfer files retained."
  Write-Host 'Use Start menu to launch. SHA-256 checks detect corruption, not publisher authenticity.'
} finally {
  if ($locked) { $mutex.ReleaseMutex() }; $mutex.Dispose()
}
