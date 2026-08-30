#Requires -RunAsAdministrator

$AppName = "update-my-public-ip"
$ConfigFile = "$env:USERPROFILE\${AppName}.conf"
$TaskName = "UpdateMyPublicIP"

Write-Host "--- ${AppName} Windows Installer ---" -ForegroundColor Cyan

# Find executable
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BinPath = Join-Path (Split-Path -Parent $ScriptDir) "bin\${AppName}.exe"

if (-not (Test-Path $BinPath)) {
    Write-Host "Error: Binary not found at $BinPath" -ForegroundColor Red
    Write-Host "Run build.sh first" -ForegroundColor Yellow
    exit 1
}

# Install binary to user directory
$InstallDir = "$env:LOCALAPPDATA\${AppName}"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item $BinPath "$InstallDir\${AppName}.exe" -Force
Write-Host "Binary installed to $InstallDir" -ForegroundColor Green

# Create config if not exists
if (-not (Test-Path $ConfigFile)) {
    $Example = Join-Path (Split-Path -Parent $ScriptDir) "configs\${AppName}.conf.example"
    if (Test-Path $Example) {
        Copy-Item $Example $ConfigFile
        Write-Host "Config created at $ConfigFile" -ForegroundColor Green
        Write-Host "IMPORTANT: Edit $ConfigFile with your Cloudflare credentials" -ForegroundColor Yellow
    }
} else {
    Write-Host "Config $ConfigFile already exists" -ForegroundColor Yellow
}

# Read interval
$ConfigContent = Get-Content $ConfigFile -Raw
$IntervalMatch = [regex]::Match($ConfigContent, 'Interval=(\d+)')
$Interval = if ($IntervalMatch.Success) { [int]$IntervalMatch.Groups[1].Value } else { 5 }

# Create scheduled task
$Action = New-ScheduledTaskAction -Execute "$InstallDir\${AppName}.exe"
$Trigger = New-ScheduledTaskTrigger -Once -At (Get-Date).AddMinutes(1) `
    -RepetitionInterval (New-TimeSpan -Minutes $Interval) `
    -RepetitionDuration (New-TimeSpan -Days 9999)
$Settings = New-ScheduledTaskSettingsSet -StartWhenAvailable -DontStopOnIdleEnd

Register-ScheduledTask -TaskName $TaskName -Action $Action -Trigger $Trigger `
    -Settings $Settings -Description "Cloudflare DDNS Updater" -Force

Write-Host ""
Write-Host "Installed successfully!" -ForegroundColor Green
Write-Host "Task interval: $Interval minutes"
Write-Host ""
Write-Host "Commands:"
Write-Host "  Get-ScheduledTask '$TaskName'     # Check task status"
Write-Host "  Start-ScheduledTask '$TaskName'   # Run now"
Write-Host "  notepad $ConfigFile               # Edit config"
