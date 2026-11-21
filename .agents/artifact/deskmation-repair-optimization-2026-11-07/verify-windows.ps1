$ErrorActionPreference = 'Stop'
if (Get-Process -ErrorAction SilentlyContinue | Where-Object { $_.ProcessName -like 'deskmation*' }) { throw 'Close the existing Deskmation process before this isolated native check.' }
$taskDir = Join-Path ([IO.Path]::GetTempPath()) ('deskmation-acceptance-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory $taskDir | Out-Null
$env:APPDATA = Join-Path $taskDir 'config'
$env:LOCALAPPDATA = Join-Path $taskDir 'local'
New-Item -ItemType Directory $env:APPDATA, $env:LOCALAPPDATA | Out-Null
Copy-Item -LiteralPath $env:DESKMATION_CHECK_BINARY -Destination (Join-Path $taskDir 'deskmation-check.exe')
$process = $null
try {
 $process = Start-Process -FilePath (Join-Path $taskDir 'deskmation-check.exe') -PassThru
 $limit = (Get-Date).AddSeconds(20)
 do { Start-Sleep -Milliseconds 100; $process.Refresh() } while ($process.MainWindowHandle -eq 0 -and !$process.HasExited -and (Get-Date) -lt $limit)
 if ($process.HasExited -or $process.MainWindowHandle -eq 0) { throw 'The native Wails window did not start.' }
 Start-Sleep -Milliseconds 500
 Add-Type -AssemblyName UIAutomationClient
 $window = [Windows.Automation.AutomationElement]::FromHandle($process.MainWindowHandle)
 if ($window.Current.Name -notlike '*Deskmation*') { throw 'The Wails window title is unavailable.' }
 $report = @{ os = 'Windows'; nativeWailsStartup = 'passed'; title = $window.Current.Name; bridgeTests = 'not checked'; notification = 'not checked'; fileDialogs = 'not checked' }
 $report | ConvertTo-Json -Depth 10
} finally {
 if ($process -and !$process.HasExited) { $process.CloseMainWindow() | Out-Null; if (!$process.WaitForExit(3000)) { Stop-Process -Id $process.Id -Force } }
 Get-CimInstance Win32_Process | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -like "*$taskDir*" } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
 Start-Sleep -Milliseconds 200
 Remove-Item -LiteralPath $taskDir -Recurse -Force
}
