# Run only on a disposable Windows CI runner. Never run on a personal PC.
param([Parameter(Mandatory=$true)][string]$Candidate)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_OS -ne 'Windows' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted') { throw 'Disposable GitHub-hosted Windows runner required' }
$Candidate = (Resolve-Path -LiteralPath $Candidate).Path
$start = Join-Path ([Environment]::GetFolderPath('Programs')) 'iPhone File Bridge.lnk'
$auto = Join-Path ([Environment]::GetFolderPath('Startup')) 'iPhone File Bridge.lnk'
foreach ($p in @($start,$auto)) { if (Test-Path -LiteralPath $p) { throw "Existing shortcut; refusing test: $p" } }
$root = Join-Path $env:RUNNER_TEMP ('ifb-install-test-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $root | Out-Null
$oldLocal = $env:LOCALAPPDATA
$oldApp = $env:APPDATA
$env:LOCALAPPDATA = Join-Path $root 'local'
$env:APPDATA = Join-Path $root 'roaming'
$dest = Join-Path $env:LOCALAPPDATA 'Programs\iPhoneFileBridge'
$config = Join-Path $env:APPDATA 'iPhoneFileBridge\folder.txt'
$transfer = Join-Path $root 'transfer\original.txt'
$unknown = Join-Path $dest 'unknown.txt'
$shell = New-Object -ComObject WScript.Shell
function Assert-True([bool]$Condition,[string]$Message) { if (-not $Condition) { throw $Message } }
function Put-Text([string]$Path,[string]$Value) {
  New-Item -ItemType Directory -Path (Split-Path -Parent $Path) -Force | Out-Null
  [IO.File]::WriteAllText($Path,$Value)
}
function Invoke-Installer([string[]]$Options,[bool]$ExpectSuccess) {
  $argsForChild = @('-NoProfile','-NonInteractive','-ExecutionPolicy','Bypass','-File',(Join-Path $Candidate 'Install.ps1')) + $Options
  & powershell.exe @argsForChild
  $code = $LASTEXITCODE
  Assert-True (($code -eq 0) -eq $ExpectSuccess) "Unexpected installer exit code: $code"
}
function Current-Version {
  $link = $shell.CreateShortcut($start)
  $version = $link.WorkingDirectory
  Assert-True ($version.StartsWith((Join-Path $dest 'versions') + '\',[StringComparison]::OrdinalIgnoreCase)) 'Shortcut points outside test destination'
  Assert-True (Test-Path -LiteralPath (Join-Path $version '.ifb-managed-version') -PathType Leaf) 'Managed marker missing'
  return $version
}
function Assert-Sentinels {
  Assert-True (([IO.File]::ReadAllText($config)) -ceq 'config sentinel') 'Configuration changed'
  Assert-True (([IO.File]::ReadAllText($transfer)) -ceq 'transfer sentinel') 'Transfer changed'
  Assert-True (([IO.File]::ReadAllText($unknown)) -ceq 'unknown sentinel') 'Unknown file changed'
}
try {
  Put-Text $config 'config sentinel'
  Put-Text $transfer 'transfer sentinel'
  Put-Text $unknown 'unknown sentinel'
  Invoke-Installer @('-AutoStart','-Https') $true
  $first = Current-Version
  $exe = Join-Path $Candidate 'iPhoneFileBridge.exe'
  $expected = (Get-FileHash -LiteralPath $exe -Algorithm SHA256).Hash
  Assert-True ((Get-FileHash -LiteralPath (Join-Path $first 'iPhoneFileBridge.exe')).Hash -eq $expected) 'First installed hash differs'
  Assert-True (Test-Path -LiteralPath $auto -PathType Leaf) 'Startup shortcut missing'
  Assert-True ($shell.CreateShortcut($start).Arguments -match ' -Https(?:\s|$)') 'HTTPS option missing'
  Assert-Sentinels
  Invoke-Installer @() $true
  $second = Current-Version
  Assert-True ($first -ne $second) 'Update reused existing version'
  Assert-True (Test-Path -LiteralPath (Join-Path $first 'iPhoneFileBridge.exe') -PathType Leaf) 'Previous version not retained'
  Assert-True ((Get-FileHash -LiteralPath (Join-Path $second 'iPhoneFileBridge.exe')).Hash -eq $expected) 'Updated installed hash differs'
  Assert-True ($shell.CreateShortcut($auto).WorkingDirectory -eq $second) 'Startup shortcut did not follow update'
  Assert-True ($shell.CreateShortcut($start).Arguments -match ' -Https(?:\s|$)') 'HTTPS option not retained'
  $manifest = Join-Path $Candidate 'SHA256SUMS.txt'
  $originalManifest = [IO.File]::ReadAllBytes($manifest)
  try {
    [IO.File]::WriteAllText($manifest, (('0' * 64) + '  iPhoneFileBridge.exe'))
    $startHash = (Get-FileHash -LiteralPath $start).Hash
    $autoHash = (Get-FileHash -LiteralPath $auto).Hash
    $count = @(Get-ChildItem -LiteralPath (Join-Path $dest 'versions') -Directory).Count
    Invoke-Installer @() $false
    Assert-True ((Get-FileHash -LiteralPath $start).Hash -eq $startHash) 'Failed update changed Start shortcut'
    Assert-True ((Get-FileHash -LiteralPath $auto).Hash -eq $autoHash) 'Failed update changed Startup shortcut'
    Assert-True (@(Get-ChildItem -LiteralPath (Join-Path $dest 'versions') -Directory).Count -eq $count) 'Failed update created version'
    Assert-Sentinels
  } finally { [IO.File]::WriteAllBytes($manifest,$originalManifest) }
  $extra = Join-Path $first 'user-note.txt'
  Put-Text $extra 'keep me'
  Invoke-Installer @('-Uninstall') $true
  Assert-True (-not (Test-Path -LiteralPath $start)) 'Start shortcut retained'
  Assert-True (-not (Test-Path -LiteralPath $auto)) 'Startup shortcut retained'
  Assert-True (-not (Test-Path -LiteralPath (Join-Path $first 'iPhoneFileBridge.exe'))) 'Old managed executable retained'
  Assert-True (-not (Test-Path -LiteralPath (Join-Path $second 'iPhoneFileBridge.exe'))) 'New managed executable retained'
  Assert-True (([IO.File]::ReadAllText($extra)) -ceq 'keep me') 'Unknown version file removed'
  Assert-Sentinels
  Write-Host 'PASS: installation, side-by-side update, checksum rejection, conservative uninstall, sentinel retention'
} finally {
  # Only remove links created in this test, and only if they still point into its isolated root.
  foreach ($p in @($start,$auto)) {
    if (Test-Path -LiteralPath $p -PathType Leaf) {
      $link = $shell.CreateShortcut($p)
      if ($link.WorkingDirectory.StartsWith($root + '\',[StringComparison]::OrdinalIgnoreCase)) { Remove-Item -LiteralPath $p -Force }
    }
  }
  $env:LOCALAPPDATA = $oldLocal
  $env:APPDATA = $oldApp
  Remove-Item -LiteralPath $root -Recurse -Force
}
