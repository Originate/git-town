param (
  [Parameter(Mandatory = $true)]
  [string]$Version,

  [Parameter(Mandatory = $true)]
  [string]$Destination
)

$ErrorActionPreference = "Stop"

$windowsArchitecture = $env:PROCESSOR_ARCHITEW6432
if (-not $windowsArchitecture) {
  $windowsArchitecture = $env:PROCESSOR_ARCHITECTURE
}

if ($windowsArchitecture -eq "AMD64") {
  $architecture = "intel_64"
} elseif ($windowsArchitecture -eq "ARM64") {
  $architecture = "arm_64"
} else {
  throw "unsupported Windows architecture: $windowsArchitecture"
}

$destinationPath = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination)
$toolsDir = [IO.Path]::GetDirectoryName($destinationPath)
$tempDir = Join-Path ([IO.Path]::GetTempPath()) ("run-that-app-" + [Guid]::NewGuid())
$zipPath = Join-Path $tempDir "run-that-app.zip"
$archiveExePath = Join-Path $tempDir "rta.exe"
$aliasPath = Join-Path $toolsDir "rta.exe"
$url = "https://github.com/kevgo/run-that-app/releases/download/v${Version}/run_that_app_windows_${architecture}.zip"

[IO.Directory]::CreateDirectory($tempDir) | Out-Null
try {
  Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $zipPath
  Expand-Archive -LiteralPath $zipPath -DestinationPath $tempDir -Force
  Copy-Item -LiteralPath $archiveExePath -Destination $aliasPath -Force
  Move-Item -LiteralPath $archiveExePath -Destination $destinationPath -Force
} finally {
  if (Test-Path -LiteralPath $tempDir) {
    Remove-Item -LiteralPath $tempDir -Recurse -Force -ErrorAction SilentlyContinue
  }
}
