param(
 [string]$OutputDirectory = (Join-Path $PSScriptRoot '..\bin\esp32s3'),
 [string]$ArduinoCLI = 'arduino-cli',
 [switch]$InstallDependencies
)
$ErrorActionPreference = 'Stop'
function Invoke-Arduino {
 & $ArduinoCLI @args
 if ($LASTEXITCODE -ne 0) { throw "Arduino CLI failed: $args" }
}
if ($InstallDependencies) {
 $index = 'https://espressif.github.io/arduino-esp32/package_esp32_index.json'
 Invoke-Arduino core update-index --additional-urls $index
 Invoke-Arduino core install esp32:esp32@3.3.5 --additional-urls $index
 Invoke-Arduino lib update-index
 Invoke-Arduino lib install --no-deps 'Adafruit BusIO@1.17.4' 'Adafruit GFX Library@1.12.4' 'Adafruit ST7735 and ST7789 Library@1.11.0' 'AnimatedGIF@2.2.0'
}
$board = 'esp32:esp32:esp32s3:USBMode=default,CDCOnBoot=default,FlashSize=16M,PSRAM=disabled'
$root = Split-Path -Parent $PSScriptRoot
$OutputDirectory = [IO.Path]::GetFullPath($OutputDirectory)
$buildDirectory = Join-Path $root 'bin\esp32s3-build'
# ESP32 core 3.3.5 export hooks assume a sketch-local build folder on Windows.
# Compile into an explicit build path and copy the flash images directly.
Invoke-Arduino compile --fqbn $board --build-path $buildDirectory (Join-Path $root 'arduino\deej-s3')
New-Item -ItemType Directory -Force -Path $OutputDirectory | Out-Null
Get-ChildItem -LiteralPath $buildDirectory -Filter 'deej-s3.ino*.bin' -File | Copy-Item -Destination $OutputDirectory
Copy-Item (Join-Path $root 'docs\esp32s3.md'), (Join-Path $root 'arduino\deej-s3\AnimatedGIF-LICENSE.txt') $OutputDirectory
Get-ChildItem -LiteralPath $OutputDirectory -Filter '*.bin' -File | ForEach-Object {
 $hash = Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256
 "$($hash.Hash.ToLowerInvariant())  $($_.Name)"
} | Set-Content (Join-Path $OutputDirectory 'SHA256SUMS.txt') -Encoding ascii
