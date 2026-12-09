param (
  [Parameter(Mandatory = $true)]
  [string]$Version,

  [Parameter(Mandatory = $true)]
  [string]$Destination
)

$ErrorActionPreference = "Stop"

if ($env:PROCESSOR_ARCHITECTURE -eq "AMD64") {
  $architecture = "intel_64"
} elseif ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") {
  $architecture = "arm_64"
} else {
  throw "unsupported Windows architecture: $env:PROCESSOR_ARCHITECTURE"
}

$destinationPath = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination)
$toolsDir = Split-Path -Parent $destinationPath
$tempDir = Join-Path $toolsDir "run_that_app_install"
$zipPath = Join-Path $tempDir "run-that-app.zip"
$url = "https://github.com/kevgo/run-that-app/releases/download/v${Version}/run_that_app_windows_${architecture}.zip"

Get-ChildItem -Path $toolsDir -Filter "rta*" -File | Remove-Item -Force -ErrorAction SilentlyContinue
if (Test-Path $tempDir) {
  Remove-Item -Path $tempDir -Recurse -Force
}
New-Item -Path $tempDir -ItemType Directory | Out-Null
try {
  Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $zipPath
  Expand-Archive -Path $zipPath -DestinationPath $tempDir -Force
  Move-Item -Path (Join-Path $tempDir "rta.exe") -Destination $destinationPath -Force
  Copy-Item -Path $destinationPath -Destination (Join-Path $toolsDir "rta.exe") -Force
} finally {
  Remove-Item -Path $tempDir -Recurse -Force -ErrorAction SilentlyContinue
}
