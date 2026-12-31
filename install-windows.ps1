param(
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "UOSA"),
    [ValidateSet("amd64", "arm64")]
    [string]$Architecture = "amd64"
)

$ErrorActionPreference = "Stop"
$ProjectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$GoCommand = Get-Command go -ErrorAction SilentlyContinue
if ($null -eq $GoCommand) {
    throw "Go compiler not found. Install Go 1.22+ and add it to PATH."
}
$Go = $GoCommand.Definition

$InstallDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallDir)
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

function Build-Component {
    param(
        [string]$SourceDirectory,
        [string]$OutputName
    )

    $OutputPath = Join-Path $InstallDir $OutputName
    $OldGOOS = $env:GOOS
    $OldGOARCH = $env:GOARCH
    try {
        $env:GOOS = "windows"
        $env:GOARCH = $Architecture
        Push-Location (Join-Path $ProjectRoot $SourceDirectory)
        try {
            & $Go build -o $OutputPath .
            if ($LASTEXITCODE -ne 0) {
                throw "Go build failed for $SourceDirectory (exit code $LASTEXITCODE)"
            }
        }
        finally {
            Pop-Location
        }
    }
    finally {
        $env:GOOS = $OldGOOS
        $env:GOARCH = $OldGOARCH
    }

    if (-not (Test-Path -LiteralPath $OutputPath)) {
        throw "Build did not produce $OutputPath"
    }
    Write-Host "Installed Windows binary: $OutputPath"
}

Build-Component "uosa-hub" "uosa-hub.exe"
Build-Component "uosa-agent" "uosa-agent.exe"

# The launchers use %~dp0, so they work even when InstallDir contains spaces.
# Edit these files to set the API key and persistent paths for your deployment.
$HubLauncher = @'
@echo off
if not defined UOSA_HUB_PORT set "UOSA_HUB_PORT=9000"
if not defined UOSA_HUB_STATE set "UOSA_HUB_STATE=%~dp0hub-state.json"
if not defined UOSA_HUB_API_KEY set "UOSA_HUB_API_KEY=replace-with-a-long-random-secret"
"%~dp0uosa-hub.exe"
'@

$AgentLauncher = @'
@echo off
if not defined UOSA_HUB_URL set "UOSA_HUB_URL=http://127.0.0.1:9000"
if not defined UOSA_HUB_API_KEY set "UOSA_HUB_API_KEY=replace-with-a-long-random-secret"
if not defined UOSA_AGENT_OUTBOX set "UOSA_AGENT_OUTBOX=%~dp0agent-outbox.json"
if not defined UOSA_AGENT_ENDPOINT set "UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443"
if not defined UOSA_NODE_ID set "UOSA_NODE_ID=windows-node"
"%~dp0uosa-agent.exe"
'@

Set-Content -LiteralPath (Join-Path $InstallDir "start-uosa-hub.cmd") -Value $HubLauncher -Encoding ascii
Set-Content -LiteralPath (Join-Path $InstallDir "start-uosa-agent.cmd") -Value $AgentLauncher -Encoding ascii

Write-Host "Installed Windows launchers in: $InstallDir"
Write-Host "Edit start-uosa-hub.cmd and start-uosa-agent.cmd before starting the services."
