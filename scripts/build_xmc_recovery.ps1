param(
 [string]$IDFPath = $env:IDF_PATH,
 [string]$Python = 'python',
 [string]$OutputDirectory = (Join-Path $PSScriptRoot '..\bin\esp32s3-xmc-207018')
)
$ErrorActionPreference = 'Stop'
if (!$IDFPath) { throw 'Activate the ESP-IDF v5.5.5 environment first.' }
$IDFPath = (Resolve-Path -LiteralPath $IDFPath).Path
$commit = (git -C $IDFPath rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0 -or $commit -ne 'b774170ff46c393eeb5e495ea37936038d3f4f4f') {
 throw 'Use a dedicated ESP-IDF v5.5.5 checkout with submodules initialized.'
}

$root = Split-Path -Parent $PSScriptRoot
$project = Join-Path $root 'hardware\esp32s3-xmc-207018'
$patch = Join-Path $project 'esp-idf-v5.5.5.patch'
git -C $IDFPath apply --reverse --check $patch 2>$null
if ($LASTEXITCODE -ne 0) {
 git -C $IDFPath apply $patch
 if ($LASTEXITCODE -ne 0) { throw 'Could not apply the JEDEC 0x207018 patch.' }
}
$env:IDF_PATH = $IDFPath
$build = Join-Path $root 'bin\esp32s3-xmc-207018-build'
New-Item -ItemType Directory -Force -Path $build | Out-Null
$defaults = Join-Path $project 'sdkconfig.defaults'
$sdkconfig = Join-Path $build 'sdkconfig'
& $Python (Join-Path $IDFPath 'tools\idf.py') -C $project -B $build -D "SDKCONFIG=$sdkconfig" -D "SDKCONFIG_DEFAULTS=$defaults" -D IDF_TARGET=esp32s3 bootloader
if ($LASTEXITCODE -ne 0) { throw 'Recovery bootloader build failed.' }

$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
New-Item -ItemType Directory -Force -Path $OutputDirectory | Out-Null
$boot = Join-Path $OutputDirectory 'deej-s3-xmc-207018.bootloader.bin'
Copy-Item (Join-Path $build 'bootloader\bootloader.bin') $boot
$hash = Get-FileHash -LiteralPath $boot -Algorithm SHA256
"$($hash.Hash.ToLowerInvariant())  $($hash.Name)" | Set-Content (Join-Path $OutputDirectory 'SHA256SUMS.txt') -Encoding ascii
Write-Host "Built $boot"
