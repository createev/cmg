$ErrorActionPreference = 'Stop'

$Repo = if ($env:REPO) { $env:REPO } else { 'YOUR_ORG/codemagic' }
$InstallDir = if ($env:INSTALL_DIR) { $env:INSTALL_DIR } else { Join-Path $HOME '.local/bin' }

$os = 'windows'
$arch = if ($env:PROCESSOR_ARCHITECTURE -match 'ARM64') { 'arm64' } else { 'amd64' }

if ($env:VERSION) {
  $version = $env:VERSION
} else {
  $release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
  $version = $release.tag_name
}

if (-not $version) {
  throw 'Failed to resolve release version'
}

$archive = "codemagic_$($version.TrimStart('v'))_${os}_${arch}.zip"
$url = "https://github.com/$Repo/releases/download/$version/$archive"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("codemagic-install-" + [System.Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $tmp | Out-Null

try {
  $archivePath = Join-Path $tmp $archive
  Invoke-WebRequest -Uri $url -OutFile $archivePath
  Expand-Archive -Path $archivePath -DestinationPath $tmp -Force

  Copy-Item (Join-Path $tmp 'codemagic.exe') (Join-Path $InstallDir 'codemagic.exe') -Force
  if (Test-Path (Join-Path $tmp 'cmg.exe')) {
    Copy-Item (Join-Path $tmp 'cmg.exe') (Join-Path $InstallDir 'cmg.exe') -Force
  }

  Write-Host "Installed: $InstallDir\codemagic.exe"
  Write-Host "Optional alias: $InstallDir\cmg.exe"
  Write-Host "Make sure $InstallDir is in PATH"
}
finally {
  Remove-Item -Path $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
